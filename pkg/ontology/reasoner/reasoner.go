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
	"github.com/logos-project/logos/pkg/ontology/model"
)

// Severity indicates how critical a consistency issue is.
type Severity int

const (
	SeverityWarning  Severity = iota // Non-blocking issue
	SeverityError                    // Blocking inconsistency
	SeverityCritical                 // Structural problem (cycles, missing refs)
)

// String returns a human-readable severity label.
func (s Severity) String() string {
	switch s {
	case SeverityWarning:
		return "WARNING"
	case SeverityError:
		return "ERROR"
	case SeverityCritical:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

// Classification holds the result of classifying an ontology's type hierarchy.
type Classification struct {
	// Hierarchy maps each entity type name to its transitive supertype list.
	Hierarchy map[string][]string

	// EquivalentSets groups entity types that are mutually equivalent
	// (i.e., A is a supertype of B and B is a supertype of A via tags).
	EquivalentSets [][]string

	// DisjointPairs lists pairs of entity types declared disjoint.
	DisjointPairs [][2]string
}

// Triple represents an RDF-like subject-predicate-object statement.
type Triple struct {
	Subject   string
	Predicate string
	Object    string
}

// Issue describes a consistency problem found in the ontology.
type Issue struct {
	Type     string   // e.g. "CycleDetected", "DisjointViolation", "MissingReference"
	Message  string
	EntityID string
	Severity Severity
}

// Reasoner defines the interface for OWL 2 QL reasoning over an ontology.
type Reasoner interface {
	// Classify computes the full transitive class hierarchy, equivalent sets,
	// and disjoint pairs for the given ontology.
	Classify(onto *model.Ontology) (*Classification, error)

	// Infer derives new triples from the given facts using the ontology's
	// subclass hierarchy, property domain/range, and inverse properties.
	Infer(onto *model.Ontology, facts []Triple) ([]Triple, error)

	// IsSubClassOf returns true if entity type a is a (transitive) subclass of b.
	IsSubClassOf(onto *model.Ontology, a, b string) bool

	// GetSuperClasses returns all transitive superclasses of the given entity type.
	GetSuperClasses(onto *model.Ontology, cls string) []string

	// CheckConsistency validates the ontology for structural and semantic issues.
	CheckConsistency(onto *model.Ontology) ([]Issue, error)
}
