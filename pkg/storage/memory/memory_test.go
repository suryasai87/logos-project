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

package memory

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- helpers ----------

func testOntology(id, name, ns string) *model.Ontology {
	return &model.Ontology{
		ID:        id,
		Name:      name,
		Namespace: ns,
		Version:   model.SemanticVersion{Major: 1},
		CreatedBy: "tester",
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		EntityTypes: []model.EntityType{
			{
				ID:       "et-1",
				Name:     "Patient",
				PHILevel: model.PHINone,
				Tags:     []string{"healthcare", "pii"},
				Properties: []model.Property{
					{ID: "p-1", Name: "name", DataType: model.DataTypeString},
				},
			},
		},
	}
}

// ---------- OntologyStore ----------

func TestOntologyStore_CreateAndGet(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()
	ont := testOntology("o1", "Test", "ns.test")

	require.NoError(t, s.Create(ctx, ont))

	got, err := s.Get(ctx, "o1")
	require.NoError(t, err)
	assert.Equal(t, "Test", got.Name)
}

func TestOntologyStore_CreateDuplicate(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()
	ont := testOntology("o1", "Test", "ns.test")

	require.NoError(t, s.Create(ctx, ont))
	assert.ErrorIs(t, s.Create(ctx, ont), storage.ErrAlreadyExists)
}

func TestOntologyStore_GetNotFound(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()

	_, err := s.Get(ctx, "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

func TestOntologyStore_Update(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()
	ont := testOntology("o1", "Test", "ns.test")
	require.NoError(t, s.Create(ctx, ont))

	ont.Name = "Updated"
	require.NoError(t, s.Update(ctx, ont))

	got, err := s.Get(ctx, "o1")
	require.NoError(t, err)
	assert.Equal(t, "Updated", got.Name)
}

func TestOntologyStore_UpdateNotFound(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()

	ont := testOntology("o1", "Test", "ns.test")
	assert.ErrorIs(t, s.Update(ctx, ont), storage.ErrNotFound)
}

func TestOntologyStore_Delete(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()
	require.NoError(t, s.Create(ctx, testOntology("o1", "Test", "ns.test")))

	require.NoError(t, s.Delete(ctx, "o1"))

	_, err := s.Get(ctx, "o1")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

func TestOntologyStore_DeleteNotFound(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()

	assert.ErrorIs(t, s.Delete(ctx, "nope"), storage.ErrNotFound)
}

func TestOntologyStore_ListWithFilters(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()

	require.NoError(t, s.Create(ctx, testOntology("o1", "Alpha", "ns.a")))
	require.NoError(t, s.Create(ctx, testOntology("o2", "Beta", "ns.b")))
	require.NoError(t, s.Create(ctx, testOntology("o3", "Gamma", "ns.a")))

	// Filter by namespace.
	results, err := s.List(ctx, storage.OntologyFilter{Namespace: "ns.a"})
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Filter with limit.
	results, err = s.List(ctx, storage.OntologyFilter{Limit: 1})
	require.NoError(t, err)
	assert.Len(t, results, 1)

	// No filter.
	results, err = s.List(ctx, storage.OntologyFilter{})
	require.NoError(t, err)
	assert.Len(t, results, 3)
}

func TestOntologyStore_ListByTags(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()
	require.NoError(t, s.Create(ctx, testOntology("o1", "WithTag", "ns")))

	results, err := s.List(ctx, storage.OntologyFilter{Tags: []string{"healthcare"}})
	require.NoError(t, err)
	assert.Len(t, results, 1)

	results, err = s.List(ctx, storage.OntologyFilter{Tags: []string{"nonexistent"}})
	require.NoError(t, err)
	assert.Empty(t, results)
}

func TestOntologyStore_Search(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()
	require.NoError(t, s.Create(ctx, testOntology("o1", "Patient Registry", "ns")))
	require.NoError(t, s.Create(ctx, testOntology("o2", "Device Catalog", "ns")))

	// Search by name substring.
	results, err := s.Search(ctx, "patient")
	require.NoError(t, err)
	assert.Len(t, results, 1)

	// Search by tag substring.
	results, err = s.Search(ctx, "health")
	require.NoError(t, err)
	assert.Len(t, results, 2) // both ontologies have "healthcare" tag on entity types
}

// ---------- EntityStore ----------

func TestEntityStore_Get(t *testing.T) {
	ctx := context.Background()
	os := NewOntologyStore()
	require.NoError(t, os.Create(ctx, testOntology("o1", "Test", "ns")))
	es := NewEntityStore(os)

	et, err := es.Get(ctx, "o1", "et-1")
	require.NoError(t, err)
	assert.Equal(t, "Patient", et.Name)
}

func TestEntityStore_GetNotFound(t *testing.T) {
	ctx := context.Background()
	os := NewOntologyStore()
	require.NoError(t, os.Create(ctx, testOntology("o1", "Test", "ns")))
	es := NewEntityStore(os)

	_, err := es.Get(ctx, "o1", "missing")
	assert.ErrorIs(t, err, storage.ErrNotFound)

	_, err = es.Get(ctx, "missing", "et-1")
	assert.ErrorIs(t, err, storage.ErrNotFound)
}

func TestEntityStore_ListByOntology(t *testing.T) {
	ctx := context.Background()
	os := NewOntologyStore()
	require.NoError(t, os.Create(ctx, testOntology("o1", "Test", "ns")))
	es := NewEntityStore(os)

	types, err := es.ListByOntology(ctx, "o1")
	require.NoError(t, err)
	assert.Len(t, types, 1)
}

func TestEntityStore_Search(t *testing.T) {
	ctx := context.Background()
	os := NewOntologyStore()
	require.NoError(t, os.Create(ctx, testOntology("o1", "Test", "ns")))
	es := NewEntityStore(os)

	results, err := es.Search(ctx, "patient")
	require.NoError(t, err)
	assert.Len(t, results, 1)

	results, err = es.Search(ctx, "pii")
	require.NoError(t, err)
	assert.Len(t, results, 1)
}

// ---------- TripleStore ----------

func TestTripleStore_AddAndQuery(t *testing.T) {
	ctx := context.Background()
	ts := NewTripleStore()

	require.NoError(t, ts.Add(ctx, &storage.Triple{
		Subject: "patient:1", Predicate: "hasCondition", Object: "condition:diabetes",
	}))
	require.NoError(t, ts.Add(ctx, &storage.Triple{
		Subject: "patient:1", Predicate: "hasMedication", Object: "med:metformin",
	}))
	require.NoError(t, ts.Add(ctx, &storage.Triple{
		Subject: "patient:2", Predicate: "hasCondition", Object: "condition:hypertension",
	}))

	// Query by subject.
	results, err := ts.Query(ctx, storage.TriplePattern{Subject: "patient:1"})
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Query by predicate.
	results, err = ts.Query(ctx, storage.TriplePattern{Predicate: "hasCondition"})
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Wildcard query (all).
	results, err = ts.Query(ctx, storage.TriplePattern{})
	require.NoError(t, err)
	assert.Len(t, results, 3)
}

func TestTripleStore_Delete(t *testing.T) {
	ctx := context.Background()
	ts := NewTripleStore()

	require.NoError(t, ts.Add(ctx, &storage.Triple{
		Subject: "a", Predicate: "rel", Object: "b",
	}))
	require.NoError(t, ts.Add(ctx, &storage.Triple{
		Subject: "a", Predicate: "rel", Object: "c",
	}))

	removed, err := ts.Delete(ctx, storage.TriplePattern{Subject: "a", Object: "b"})
	require.NoError(t, err)
	assert.Equal(t, 1, removed)

	count, err := ts.Count(ctx, storage.TriplePattern{})
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestTripleStore_Count(t *testing.T) {
	ctx := context.Background()
	ts := NewTripleStore()

	for i := 0; i < 5; i++ {
		require.NoError(t, ts.Add(ctx, &storage.Triple{
			Subject: "s", Predicate: "p", Object: fmt.Sprintf("o%d", i),
		}))
	}

	count, err := ts.Count(ctx, storage.TriplePattern{Subject: "s"})
	require.NoError(t, err)
	assert.Equal(t, 5, count)
}

// ---------- AuditStore ----------

func TestAuditStore_AppendAndQuery(t *testing.T) {
	ctx := context.Background()
	as := NewAuditStore()

	require.NoError(t, as.Append(ctx, storage.AuditEntry{
		ID: "a1", UserID: "u1", Action: "create", ResourceType: "ontology", ResourceID: "o1",
	}))
	require.NoError(t, as.Append(ctx, storage.AuditEntry{
		ID: "a2", UserID: "u2", Action: "delete", ResourceType: "ontology", ResourceID: "o2",
	}))

	// Query all.
	results, err := as.Query(ctx, storage.AuditFilter{})
	require.NoError(t, err)
	assert.Len(t, results, 2)

	// Filter by user.
	results, err = as.Query(ctx, storage.AuditFilter{UserID: "u1"})
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "create", results[0].Action)

	// Filter by action.
	results, err = as.Query(ctx, storage.AuditFilter{Action: "delete"})
	require.NoError(t, err)
	assert.Len(t, results, 1)
}

func TestAuditStore_QueryTimeRange(t *testing.T) {
	ctx := context.Background()
	as := NewAuditStore()

	now := time.Now().UTC()
	require.NoError(t, as.Append(ctx, storage.AuditEntry{
		ID: "a1", Timestamp: now.Add(-2 * time.Hour), UserID: "u1", Action: "create",
		ResourceType: "ontology", ResourceID: "o1",
	}))
	require.NoError(t, as.Append(ctx, storage.AuditEntry{
		ID: "a2", Timestamp: now, UserID: "u1", Action: "update",
		ResourceType: "ontology", ResourceID: "o1",
	}))

	results, err := as.Query(ctx, storage.AuditFilter{Since: now.Add(-1 * time.Hour)})
	require.NoError(t, err)
	assert.Len(t, results, 1)
	assert.Equal(t, "a2", results[0].ID)
}

func TestAuditStore_QueryLimitOffset(t *testing.T) {
	ctx := context.Background()
	as := NewAuditStore()

	for i := 0; i < 10; i++ {
		require.NoError(t, as.Append(ctx, storage.AuditEntry{
			ID: fmt.Sprintf("a%d", i), UserID: "u1", Action: "create",
			ResourceType: "ontology", ResourceID: fmt.Sprintf("o%d", i),
		}))
	}

	results, err := as.Query(ctx, storage.AuditFilter{Limit: 3, Offset: 2})
	require.NoError(t, err)
	assert.Len(t, results, 3)
}

// ---------- Concurrent access ----------

func TestOntologyStore_ConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	s := NewOntologyStore()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			id := fmt.Sprintf("o%d", n)
			ont := testOntology(id, fmt.Sprintf("Ont-%d", n), "ns.concurrent")
			_ = s.Create(ctx, ont)
			_, _ = s.Get(ctx, id)
			_, _ = s.List(ctx, storage.OntologyFilter{})
			_, _ = s.Search(ctx, "patient")
		}(i)
	}
	wg.Wait()

	results, err := s.List(ctx, storage.OntologyFilter{})
	require.NoError(t, err)
	assert.Len(t, results, 50)
}

func TestTripleStore_ConcurrentAccess(t *testing.T) {
	ctx := context.Background()
	ts := NewTripleStore()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			_ = ts.Add(ctx, &storage.Triple{
				Subject: fmt.Sprintf("s%d", n), Predicate: "p", Object: "o",
			})
		}(i)
	}
	wg.Wait()

	count, err := ts.Count(ctx, storage.TriplePattern{})
	require.NoError(t, err)
	assert.Equal(t, 100, count)
}
