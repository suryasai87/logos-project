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
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
	"github.com/logos-project/logos/pkg/storage/memory"
)

// seedOntologyStore populates a store with n ontologies and returns it.
func seedOntologyStore(n int) *memory.OntologyStore {
	store := memory.NewOntologyStore()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		ont := &model.Ontology{
			ID:        fmt.Sprintf("ont-%d", i),
			Name:      fmt.Sprintf("Ontology %d", i),
			Namespace: "urn:bench",
			Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
			EntityTypes: []model.EntityType{
				{
					ID:       fmt.Sprintf("entity-%d", i),
					Name:     fmt.Sprintf("Entity_%d", i),
					PHILevel: model.PHINone,
					Properties: []model.Property{
						{ID: "p1", Name: "prop1", DataType: model.DataTypeString},
					},
				},
			},
		}
		_ = store.Create(ctx, ont)
	}
	return store
}

func BenchmarkMemoryStoreCRUD(b *testing.B) {
	ctx := context.Background()

	b.Run("Create", func(b *testing.B) {
		store := memory.NewOntologyStore()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			ont := &model.Ontology{
				ID:        fmt.Sprintf("ont-%d", i),
				Name:      fmt.Sprintf("Ontology %d", i),
				Namespace: "urn:bench",
				Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
			}
			if err := store.Create(ctx, ont); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Get", func(b *testing.B) {
		store := seedOntologyStore(1000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			id := fmt.Sprintf("ont-%d", i%1000)
			_, err := store.Get(ctx, id)
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("List", func(b *testing.B) {
		store := seedOntologyStore(100)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_, err := store.List(ctx, storage.OntologyFilter{})
			if err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Update", func(b *testing.B) {
		store := seedOntologyStore(1000)
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			id := fmt.Sprintf("ont-%d", i%1000)
			ont := &model.Ontology{
				ID:        id,
				Name:      fmt.Sprintf("Updated Ontology %d", i),
				Namespace: "urn:bench:updated",
				Version:   model.SemanticVersion{Major: 2, Minor: 0, Patch: 0},
			}
			if err := store.Update(ctx, ont); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Delete", func(b *testing.B) {
		// Create fresh store for each sub-benchmark since deletes are destructive.
		b.StopTimer()
		store := seedOntologyStore(b.N)
		b.StartTimer()
		for i := 0; i < b.N; i++ {
			id := fmt.Sprintf("ont-%d", i)
			if err := store.Delete(ctx, id); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkConcurrentReads(b *testing.B) {
	store := seedOntologyStore(1000)
	ctx := context.Background()

	b.RunParallel(func(pb *testing.PB) {
		var mu sync.Mutex
		_ = mu // suppress unused warning; mu is for illustration only
		i := 0
		for pb.Next() {
			id := fmt.Sprintf("ont-%d", i%1000)
			_, err := store.Get(ctx, id)
			if err != nil {
				b.Fatal(err)
			}
			i++
		}
	})
}
