// Copyright 2024 The LOGOS Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package reasoner

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// OWL2QLReasoner implements the Reasoner interface using OWL 2 QL profile
// semantics. It supports transitive closure of subclass hierarchies,
// equivalentClass detection, disjointWith checking, property domain/range
// inference, and inverse property reasoning.
type OWL2QLReasoner struct {
	// cache stores previously computed classifications keyed by ontology ID.
	cache sync.Map
}

// NewOWL2QLReasoner creates a new OWL 2 QL reasoner.
func NewOWL2QLReasoner() *OWL2QLReasoner {
	return &OWL2QLReasoner{}
}

// compile-time check
var _ Reasoner = (*OWL2QLReasoner)(nil)

// ---------- helpers ----------

// entityIndex builds a name -> EntityType lookup map.
func entityIndex(onto *model.Ontology) map[string]*model.EntityType {
	idx := make(map[string]*model.EntityType, len(onto.EntityTypes))
	for i := range onto.EntityTypes {
		idx[onto.EntityTypes[i].Name] = &onto.EntityTypes[i]
	}
	return idx
}

// relIndex builds a name -> RelationshipType lookup map.
func relIndex(onto *model.Ontology) map[string]*model.RelationshipType {
	idx := make(map[string]*model.RelationshipType, len(onto.RelTypes))
	for i := range onto.RelTypes {
		idx[onto.RelTypes[i].Name] = &onto.RelTypes[i]
	}
	return idx
}

// parseTagPrefix extracts the value after "prefix:" from a tag slice.
// For example, parseTagPrefix(tags, "disjointWith") returns all values
// where a tag is "disjointWith:SomeClass".
func parseTagPrefix(tags []string, prefix string) []string {
	var results []string
	pfx := prefix + ":"
	for _, t := range tags {
		if strings.HasPrefix(t, pfx) {
			val := strings.TrimPrefix(t, pfx)
			if val != "" {
				results = append(results, val)
			}
		}
	}
	return results
}

// ---------- Classify ----------

// Classify builds the full transitive supertype hierarchy using BFS,
// detects cycles, finds equivalentClass sets, and collects disjointWith pairs.
func (r *OWL2QLReasoner) Classify(onto *model.Ontology) (*Classification, error) {
	// Check cache first.
	if cached, ok := r.cache.Load(onto.ID); ok {
		return cached.(*Classification), nil
	}

	idx := entityIndex(onto)
	hierarchy := make(map[string][]string, len(idx))

	// BFS to compute transitive closure for each entity type.
	for name := range idx {
		supers, err := transitiveSupersBFS(name, idx)
		if err != nil {
			return nil, err
		}
		hierarchy[name] = supers
	}

	// Detect equivalentClass sets: two classes are equivalent when each is
	// a transitive superclass of the other, or declared via tags.
	equivSets := findEquivalentSets(hierarchy, idx)

	// Collect disjoint pairs from tags.
	disjointPairs := collectDisjointPairs(idx)

	cls := &Classification{
		Hierarchy:      hierarchy,
		EquivalentSets: equivSets,
		DisjointPairs:  disjointPairs,
	}

	r.cache.Store(onto.ID, cls)
	return cls, nil
}

// transitiveSupersBFS walks the supertype graph via BFS and returns the
// sorted list of all transitive supertypes. Returns an error if a cycle
// is detected.
func transitiveSupersBFS(start string, idx map[string]*model.EntityType) ([]string, error) {
	visited := make(map[string]bool)
	queue := []string{start}
	visited[start] = true

	var supers []string

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		et, ok := idx[cur]
		if !ok {
			continue
		}

		for _, parent := range et.SuperTypes {
			if parent == start {
				return nil, fmt.Errorf("cycle detected: %s is in its own supertype chain", start)
			}
			if !visited[parent] {
				visited[parent] = true
				supers = append(supers, parent)
				queue = append(queue, parent)
			}
		}

		// Also check equivalentClass tags — treat as bidirectional supertype.
		for _, equiv := range parseTagPrefix(et.Tags, "equivalentClass") {
			if equiv == start {
				continue // will be captured by equivalence detection
			}
			if !visited[equiv] {
				visited[equiv] = true
				supers = append(supers, equiv)
				queue = append(queue, equiv)
			}
		}
	}

	sort.Strings(supers)
	return supers, nil
}

// findEquivalentSets discovers groups of mutually equivalent classes.
// Two classes A and B are equivalent if A appears in hierarchy[B] and
// B appears in hierarchy[A], or if they declare equivalentClass tags.
func findEquivalentSets(hierarchy map[string][]string, idx map[string]*model.EntityType) [][]string {
	// Build adjacency from equivalentClass tags.
	uf := newUnionFind()
	for name, et := range idx {
		for _, equiv := range parseTagPrefix(et.Tags, "equivalentClass") {
			if _, ok := idx[equiv]; ok {
				uf.union(name, equiv)
			}
		}
	}

	// Also check mutual superclass relationships.
	superSet := make(map[string]map[string]bool, len(hierarchy))
	for name, supers := range hierarchy {
		s := make(map[string]bool, len(supers))
		for _, sp := range supers {
			s[sp] = true
		}
		superSet[name] = s
	}
	for a := range superSet {
		for b := range superSet {
			if a >= b {
				continue
			}
			if superSet[a][b] && superSet[b][a] {
				uf.union(a, b)
			}
		}
	}

	// Collect sets with more than one member.
	groups := uf.sets()
	var result [][]string
	for _, g := range groups {
		if len(g) > 1 {
			sort.Strings(g)
			result = append(result, g)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i][0] < result[j][0]
	})
	return result
}

// collectDisjointPairs gathers all disjointWith declarations from entity tags.
func collectDisjointPairs(idx map[string]*model.EntityType) [][2]string {
	seen := make(map[[2]string]bool)
	var pairs [][2]string
	for name, et := range idx {
		for _, dj := range parseTagPrefix(et.Tags, "disjointWith") {
			pair := [2]string{name, dj}
			if pair[0] > pair[1] {
				pair[0], pair[1] = pair[1], pair[0]
			}
			if !seen[pair] {
				seen[pair] = true
				pairs = append(pairs, pair)
			}
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i][0] != pairs[j][0] {
			return pairs[i][0] < pairs[j][0]
		}
		return pairs[i][1] < pairs[j][1]
	})
	return pairs
}

// ---------- Infer ----------

// Infer derives new triples from the given facts and ontology. It performs:
//   - Subclass inheritance: if X rdf:type A and A subClassOf B, emit X rdf:type B.
//   - Property domain/range: if X rel Y and rel has domain D, emit X rdf:type D;
//     if rel has range R, emit Y rdf:type R.
//   - Inverse properties: if X rel Y and rel has inverse inv, emit Y inv X.
//
// Independent entity types are processed in parallel using goroutines.
func (r *OWL2QLReasoner) Infer(onto *model.Ontology, facts []Triple) ([]Triple, error) {
	cls, err := r.Classify(onto)
	if err != nil {
		return nil, fmt.Errorf("inference requires classification: %w", err)
	}

	idx := entityIndex(onto)
	rels := relIndex(onto)

	// Index facts by subject for type lookups.
	typesBySubject := make(map[string]map[string]bool)
	for _, f := range facts {
		if f.Predicate == "rdf:type" {
			if typesBySubject[f.Subject] == nil {
				typesBySubject[f.Subject] = make(map[string]bool)
			}
			typesBySubject[f.Subject][f.Object] = true
		}
	}

	// Deduplicate inferred triples.
	existing := make(map[Triple]bool, len(facts))
	for _, f := range facts {
		existing[f] = true
	}

	var mu sync.Mutex
	var inferred []Triple

	addTriple := func(t Triple) {
		mu.Lock()
		defer mu.Unlock()
		if !existing[t] {
			existing[t] = true
			inferred = append(inferred, t)
		}
	}

	var wg sync.WaitGroup

	// 1. Subclass inheritance — parallel per subject.
	subjects := make([]string, 0, len(typesBySubject))
	for s := range typesBySubject {
		subjects = append(subjects, s)
	}

	wg.Add(len(subjects))
	for _, subj := range subjects {
		go func(s string) {
			defer wg.Done()
			for typeName := range typesBySubject[s] {
				if supers, ok := cls.Hierarchy[typeName]; ok {
					for _, sup := range supers {
						addTriple(Triple{Subject: s, Predicate: "rdf:type", Object: sup})
					}
				}
			}
		}(subj)
	}
	wg.Wait()

	// 2. Property domain/range inference.
	for _, f := range facts {
		if f.Predicate == "rdf:type" {
			continue
		}
		rel, ok := rels[f.Predicate]
		if !ok {
			continue
		}

		// Domain: the subject must be of the source type.
		if rel.SourceType != "" {
			if _, exists := idx[rel.SourceType]; exists {
				addTriple(Triple{Subject: f.Subject, Predicate: "rdf:type", Object: rel.SourceType})
			}
		}
		// Range: the object must be of the target type.
		if rel.TargetType != "" {
			if _, exists := idx[rel.TargetType]; exists {
				addTriple(Triple{Subject: f.Object, Predicate: "rdf:type", Object: rel.TargetType})
			}
		}

		// 3. Inverse property inference.
		if rel.Inverse != "" {
			addTriple(Triple{Subject: f.Object, Predicate: rel.Inverse, Object: f.Subject})
		}
	}

	sort.Slice(inferred, func(i, j int) bool {
		if inferred[i].Subject != inferred[j].Subject {
			return inferred[i].Subject < inferred[j].Subject
		}
		if inferred[i].Predicate != inferred[j].Predicate {
			return inferred[i].Predicate < inferred[j].Predicate
		}
		return inferred[i].Object < inferred[j].Object
	})
	return inferred, nil
}

// ---------- IsSubClassOf ----------

// IsSubClassOf returns true if a is a transitive subclass of b.
func (r *OWL2QLReasoner) IsSubClassOf(onto *model.Ontology, a, b string) bool {
	cls, err := r.Classify(onto)
	if err != nil {
		return false
	}
	for _, sup := range cls.Hierarchy[a] {
		if sup == b {
			return true
		}
	}
	return false
}

// ---------- GetSuperClasses ----------

// GetSuperClasses returns all transitive superclasses of cls.
func (r *OWL2QLReasoner) GetSuperClasses(onto *model.Ontology, cls string) []string {
	classification, err := r.Classify(onto)
	if err != nil {
		return nil
	}
	return classification.Hierarchy[cls]
}

// ---------- CheckConsistency ----------

// CheckConsistency checks for disjoint violations, cycles, and missing
// referenced types.
func (r *OWL2QLReasoner) CheckConsistency(onto *model.Ontology) ([]Issue, error) {
	var issues []Issue

	idx := entityIndex(onto)

	// 1. Check for cycles by attempting classification.
	_, classifyErr := r.Classify(onto)
	if classifyErr != nil {
		issues = append(issues, Issue{
			Type:     "CycleDetected",
			Message:  classifyErr.Error(),
			Severity: SeverityCritical,
		})
		// Cannot proceed with further checks if there are cycles.
		return issues, nil
	}

	// 2. Check for missing referenced supertypes.
	for _, et := range onto.EntityTypes {
		for _, sup := range et.SuperTypes {
			if _, ok := idx[sup]; !ok {
				issues = append(issues, Issue{
					Type:     "MissingReference",
					Message:  fmt.Sprintf("entity type %q references supertype %q which does not exist", et.Name, sup),
					EntityID: et.ID,
					Severity: SeverityError,
				})
			}
		}
	}

	// 3. Check for missing referenced types in relationships.
	for _, rel := range onto.RelTypes {
		if _, ok := idx[rel.SourceType]; !ok {
			issues = append(issues, Issue{
				Type:     "MissingReference",
				Message:  fmt.Sprintf("relationship %q references source type %q which does not exist", rel.Name, rel.SourceType),
				EntityID: rel.ID,
				Severity: SeverityError,
			})
		}
		if _, ok := idx[rel.TargetType]; !ok {
			issues = append(issues, Issue{
				Type:     "MissingReference",
				Message:  fmt.Sprintf("relationship %q references target type %q which does not exist", rel.Name, rel.TargetType),
				EntityID: rel.ID,
				Severity: SeverityError,
			})
		}
	}

	// 4. Check disjoint violations: if A disjointWith B, no class should
	// be a subclass of both A and B.
	cls, _ := r.Classify(onto)
	for _, pair := range cls.DisjointPairs {
		a, b := pair[0], pair[1]
		for name, supers := range cls.Hierarchy {
			hasA := name == a
			hasB := name == b
			for _, s := range supers {
				if s == a {
					hasA = true
				}
				if s == b {
					hasB = true
				}
			}
			if hasA && hasB {
				issues = append(issues, Issue{
					Type:     "DisjointViolation",
					Message:  fmt.Sprintf("entity type %q is a subclass of both disjoint types %q and %q", name, a, b),
					EntityID: name,
					Severity: SeverityError,
				})
			}
		}
	}

	return issues, nil
}

// ---------- Union-Find for equivalence detection ----------

type unionFind struct {
	parent map[string]string
}

func newUnionFind() *unionFind {
	return &unionFind{parent: make(map[string]string)}
}

func (uf *unionFind) find(x string) string {
	if _, ok := uf.parent[x]; !ok {
		uf.parent[x] = x
	}
	if uf.parent[x] != x {
		uf.parent[x] = uf.find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *unionFind) union(a, b string) {
	ra, rb := uf.find(a), uf.find(b)
	if ra != rb {
		uf.parent[ra] = rb
	}
}

func (uf *unionFind) sets() [][]string {
	groups := make(map[string][]string)
	for k := range uf.parent {
		root := uf.find(k)
		groups[root] = append(groups[root], k)
	}
	result := make([][]string, 0, len(groups))
	for _, g := range groups {
		result = append(result, g)
	}
	return result
}
