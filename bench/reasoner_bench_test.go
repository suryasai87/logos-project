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

package bench

import (
	"fmt"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/ontology/reasoner"
)

// generateHierarchy creates an ontology with n entity types arranged in a linear
// supertype chain: Class_0 <- Class_1 <- Class_2 <- ... <- Class_{n-1}.
func generateHierarchy(n int) *model.Ontology {
	entities := make([]model.EntityType, n)
	for i := 0; i < n; i++ {
		et := model.EntityType{
			ID:       fmt.Sprintf("class-%d", i),
			Name:     fmt.Sprintf("Class_%d", i),
			PHILevel: model.PHINone,
			Properties: []model.Property{
				{ID: fmt.Sprintf("prop-%d", i), Name: fmt.Sprintf("prop_%d", i), DataType: model.DataTypeString},
			},
		}
		if i > 0 {
			et.SuperTypes = []string{fmt.Sprintf("Class_%d", i-1)}
		}
		entities[i] = et
	}
	return &model.Ontology{
		ID:          fmt.Sprintf("bench-hierarchy-%d", n),
		Name:        fmt.Sprintf("Benchmark Hierarchy %d", n),
		Namespace:   "urn:bench",
		Version:     model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: entities,
	}
}

// generateTriples creates n rdf:type triples across entity types from the given
// ontology. Used to feed the Infer benchmark.
func generateTriples(onto *model.Ontology, n int) []reasoner.Triple {
	triples := make([]reasoner.Triple, 0, n)
	numTypes := len(onto.EntityTypes)
	for i := 0; i < n; i++ {
		et := onto.EntityTypes[i%numTypes]
		triples = append(triples, reasoner.Triple{
			Subject:   fmt.Sprintf("instance-%d", i),
			Predicate: "rdf:type",
			Object:    et.Name,
		})
	}
	return triples
}

func BenchmarkClassify100(b *testing.B) {
	onto := generateHierarchy(100)
	r := reasoner.NewOWL2QLReasoner()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Clear cache by creating a fresh reasoner each iteration.
		r = reasoner.NewOWL2QLReasoner()
		_, err := r.Classify(onto)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkClassify1000(b *testing.B) {
	onto := generateHierarchy(1000)
	r := reasoner.NewOWL2QLReasoner()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		r = reasoner.NewOWL2QLReasoner()
		_, err := r.Classify(onto)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInfer(b *testing.B) {
	onto := generateHierarchy(100)
	triples := generateTriples(onto, 1000)
	r := reasoner.NewOWL2QLReasoner()

	// Pre-classify so the benchmark focuses on inference.
	_, err := r.Classify(onto)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := r.Infer(onto, triples)
		if err != nil {
			b.Fatal(err)
		}
	}
}
