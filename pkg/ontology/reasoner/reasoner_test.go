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
	"sync"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// ---------- helpers ----------

func makeOntology(id string, entities []model.EntityType, rels []model.RelationshipType) *model.Ontology {
	return &model.Ontology{
		ID:          id,
		Name:        id,
		Namespace:   "test",
		Version:     model.SemanticVersion{Major: 1},
		EntityTypes: entities,
		RelTypes:    rels,
	}
}

func et(name string, supers []string, tags []string) model.EntityType {
	return model.EntityType{
		ID:         name,
		Name:       name,
		SuperTypes: supers,
		Tags:       tags,
		PHILevel:   model.PHINone,
	}
}

// ---------- tests ----------

func TestSimpleThreeLevelHierarchy(t *testing.T) {
	// Animal -> Mammal -> Dog
	onto := makeOntology("three-level", []model.EntityType{
		et("Animal", nil, nil),
		et("Mammal", []string{"Animal"}, nil),
		et("Dog", []string{"Mammal"}, nil),
	}, nil)

	r := NewOWL2QLReasoner()

	// Classify
	cls, err := r.Classify(onto)
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	// Dog should have Mammal and Animal as supertypes.
	dogSupers := cls.Hierarchy["Dog"]
	if len(dogSupers) != 2 {
		t.Fatalf("expected 2 supertypes for Dog, got %d: %v", len(dogSupers), dogSupers)
	}
	if dogSupers[0] != "Animal" || dogSupers[1] != "Mammal" {
		t.Errorf("expected [Animal Mammal], got %v", dogSupers)
	}

	// IsSubClassOf
	if !r.IsSubClassOf(onto, "Dog", "Animal") {
		t.Error("Dog should be subclass of Animal")
	}
	if !r.IsSubClassOf(onto, "Dog", "Mammal") {
		t.Error("Dog should be subclass of Mammal")
	}
	if r.IsSubClassOf(onto, "Animal", "Dog") {
		t.Error("Animal should NOT be subclass of Dog")
	}

	// GetSuperClasses
	supers := r.GetSuperClasses(onto, "Dog")
	if len(supers) != 2 {
		t.Errorf("expected 2 superclasses, got %d", len(supers))
	}
}

func TestDiamondInheritance(t *testing.T) {
	//       Thing
	//      /     \
	//   FlyingObj  Animal
	//      \     /
	//        Bat
	onto := makeOntology("diamond", []model.EntityType{
		et("Thing", nil, nil),
		et("FlyingObj", []string{"Thing"}, nil),
		et("Animal", []string{"Thing"}, nil),
		et("Bat", []string{"FlyingObj", "Animal"}, nil),
	}, nil)

	r := NewOWL2QLReasoner()
	cls, err := r.Classify(onto)
	if err != nil {
		t.Fatalf("Classify failed: %v", err)
	}

	batSupers := cls.Hierarchy["Bat"]
	// Should have Animal, FlyingObj, Thing (deduplicated).
	if len(batSupers) != 3 {
		t.Fatalf("expected 3 supertypes for Bat, got %d: %v", len(batSupers), batSupers)
	}

	// Thing should appear exactly once (BFS deduplication).
	thingCount := 0
	for _, s := range batSupers {
		if s == "Thing" {
			thingCount++
		}
	}
	if thingCount != 1 {
		t.Errorf("Thing should appear once, appeared %d times", thingCount)
	}

	if !r.IsSubClassOf(onto, "Bat", "Thing") {
		t.Error("Bat should be subclass of Thing")
	}
}

func TestDisjointClassViolation(t *testing.T) {
	// Plant and Animal are disjoint.
	// Triffid is declared as subclass of both — should be flagged.
	onto := makeOntology("disjoint", []model.EntityType{
		et("Plant", nil, []string{"disjointWith:Animal"}),
		et("Animal", nil, []string{"disjointWith:Plant"}),
		et("Triffid", []string{"Plant", "Animal"}, nil),
	}, nil)

	r := NewOWL2QLReasoner()
	issues, err := r.CheckConsistency(onto)
	if err != nil {
		t.Fatalf("CheckConsistency failed: %v", err)
	}

	found := false
	for _, issue := range issues {
		if issue.Type == "DisjointViolation" && issue.EntityID == "Triffid" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected DisjointViolation for Triffid, got issues: %+v", issues)
	}
}

func TestInversePropertyInference(t *testing.T) {
	onto := makeOntology("inverse", []model.EntityType{
		et("Person", nil, nil),
		et("Organization", nil, nil),
	}, []model.RelationshipType{
		{
			ID:          "employs",
			Name:        "employs",
			SourceType:  "Organization",
			TargetType:  "Person",
			Cardinality: model.OneToMany,
			Inverse:     "employedBy",
		},
	})

	r := NewOWL2QLReasoner()
	facts := []Triple{
		{Subject: "Acme", Predicate: "employs", Object: "Alice"},
	}

	inferred, err := r.Infer(onto, facts)
	if err != nil {
		t.Fatalf("Infer failed: %v", err)
	}

	// Should infer: Alice employedBy Acme
	foundInverse := false
	// Should also infer domain/range: Acme rdf:type Organization, Alice rdf:type Person
	foundDomain := false
	foundRange := false

	for _, tri := range inferred {
		if tri.Subject == "Alice" && tri.Predicate == "employedBy" && tri.Object == "Acme" {
			foundInverse = true
		}
		if tri.Subject == "Acme" && tri.Predicate == "rdf:type" && tri.Object == "Organization" {
			foundDomain = true
		}
		if tri.Subject == "Alice" && tri.Predicate == "rdf:type" && tri.Object == "Person" {
			foundRange = true
		}
	}

	if !foundInverse {
		t.Errorf("expected inverse triple (Alice employedBy Acme), inferred: %+v", inferred)
	}
	if !foundDomain {
		t.Errorf("expected domain triple (Acme rdf:type Organization), inferred: %+v", inferred)
	}
	if !foundRange {
		t.Errorf("expected range triple (Alice rdf:type Person), inferred: %+v", inferred)
	}
}

func TestCycleDetection(t *testing.T) {
	// A -> B -> C -> A  (cycle)
	onto := makeOntology("cycle", []model.EntityType{
		et("A", []string{"C"}, nil),
		et("B", []string{"A"}, nil),
		et("C", []string{"B"}, nil),
	}, nil)

	r := NewOWL2QLReasoner()
	_, err := r.Classify(onto)
	if err == nil {
		t.Fatal("expected cycle detection error, got nil")
	}

	// Also verify CheckConsistency reports it.
	// Need a fresh reasoner since the previous one may have cached an error path.
	r2 := NewOWL2QLReasoner()
	issues, err := r2.CheckConsistency(onto)
	if err != nil {
		t.Fatalf("CheckConsistency returned error: %v", err)
	}

	found := false
	for _, issue := range issues {
		if issue.Type == "CycleDetected" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected CycleDetected issue, got: %+v", issues)
	}
}

func TestConcurrentClassifySafety(t *testing.T) {
	onto := makeOntology("concurrent", []model.EntityType{
		et("Base", nil, nil),
		et("Mid", []string{"Base"}, nil),
		et("Leaf", []string{"Mid"}, nil),
	}, nil)

	r := NewOWL2QLReasoner()
	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cls, err := r.Classify(onto)
			if err != nil {
				errs <- err
				return
			}
			if len(cls.Hierarchy["Leaf"]) != 2 {
				errs <- fmt.Errorf("expected 2 supertypes for Leaf, got %d", len(cls.Hierarchy["Leaf"]))
			}
		}()
	}

	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent error: %v", err)
	}
}

func TestSubclassInheritanceInference(t *testing.T) {
	// Patient subClassOf Person — if X rdf:type Patient, infer X rdf:type Person.
	onto := makeOntology("subclass-infer", []model.EntityType{
		et("Person", nil, nil),
		et("Patient", []string{"Person"}, nil),
	}, nil)

	r := NewOWL2QLReasoner()
	facts := []Triple{
		{Subject: "X1", Predicate: "rdf:type", Object: "Patient"},
	}

	inferred, err := r.Infer(onto, facts)
	if err != nil {
		t.Fatalf("Infer failed: %v", err)
	}

	found := false
	for _, tri := range inferred {
		if tri.Subject == "X1" && tri.Predicate == "rdf:type" && tri.Object == "Person" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected X1 rdf:type Person, inferred: %+v", inferred)
	}
}

func TestMissingReferenceDetection(t *testing.T) {
	onto := makeOntology("missing-ref", []model.EntityType{
		et("Orphan", []string{"NonExistent"}, nil),
	}, nil)

	r := NewOWL2QLReasoner()
	issues, err := r.CheckConsistency(onto)
	if err != nil {
		t.Fatalf("CheckConsistency failed: %v", err)
	}

	found := false
	for _, issue := range issues {
		if issue.Type == "MissingReference" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected MissingReference issue, got: %+v", issues)
	}
}
