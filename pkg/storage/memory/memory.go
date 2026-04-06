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

// Package memory provides in-memory implementations of all LOGOS storage
// interfaces. It is intended for development, testing, and single-node
// deployments where durability is not required.
package memory

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
)

// ---------- OntologyStore ----------

// OntologyStore is a concurrency-safe, in-memory ontology store.
type OntologyStore struct {
	mu   sync.RWMutex
	data map[string]*model.Ontology // keyed by ID
}

// NewOntologyStore returns an empty in-memory ontology store.
func NewOntologyStore() *OntologyStore {
	return &OntologyStore{data: make(map[string]*model.Ontology)}
}

func (s *OntologyStore) Create(_ context.Context, ont *model.Ontology) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[ont.ID]; exists {
		return storage.ErrAlreadyExists
	}
	// Store a copy to avoid external mutation.
	cp := *ont
	s.data[ont.ID] = &cp
	return nil
}

func (s *OntologyStore) Get(_ context.Context, id string) (*model.Ontology, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ont, ok := s.data[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	cp := *ont
	return &cp, nil
}

func (s *OntologyStore) Update(_ context.Context, ont *model.Ontology) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[ont.ID]; !exists {
		return storage.ErrNotFound
	}
	cp := *ont
	s.data[ont.ID] = &cp
	return nil
}

func (s *OntologyStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.data[id]; !exists {
		return storage.ErrNotFound
	}
	delete(s.data, id)
	return nil
}

func (s *OntologyStore) List(_ context.Context, filter storage.OntologyFilter) ([]*model.Ontology, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []*model.Ontology
	for _, ont := range s.data {
		if filter.Namespace != "" && ont.Namespace != filter.Namespace {
			continue
		}
		if filter.CreatedBy != "" && ont.CreatedBy != filter.CreatedBy {
			continue
		}
		if len(filter.Tags) > 0 && !ontologyMatchesTags(ont, filter.Tags) {
			continue
		}
		cp := *ont
		results = append(results, &cp)
	}

	// Apply offset / limit.
	if filter.Offset > 0 {
		if filter.Offset >= len(results) {
			return nil, nil
		}
		results = results[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(results) {
		results = results[:filter.Limit]
	}
	return results, nil
}

func (s *OntologyStore) Search(_ context.Context, nameOrTag string) ([]*model.Ontology, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	q := strings.ToLower(nameOrTag)
	var results []*model.Ontology
	for _, ont := range s.data {
		if strings.Contains(strings.ToLower(ont.Name), q) {
			cp := *ont
			results = append(results, &cp)
			continue
		}
		if ontologyMatchesTagSubstring(ont, q) {
			cp := *ont
			results = append(results, &cp)
		}
	}
	return results, nil
}

// ontologyMatchesTags returns true if the ontology has at least one entity type
// whose tags include any of the requested tags.
func ontologyMatchesTags(ont *model.Ontology, tags []string) bool {
	tagSet := make(map[string]bool, len(tags))
	for _, t := range tags {
		tagSet[strings.ToLower(t)] = true
	}
	for _, et := range ont.EntityTypes {
		for _, t := range et.Tags {
			if tagSet[strings.ToLower(t)] {
				return true
			}
		}
	}
	return false
}

func ontologyMatchesTagSubstring(ont *model.Ontology, q string) bool {
	for _, et := range ont.EntityTypes {
		for _, t := range et.Tags {
			if strings.Contains(strings.ToLower(t), q) {
				return true
			}
		}
	}
	return false
}

// ---------- EntityStore ----------

// EntityStore is a concurrency-safe, in-memory entity-type store backed by the
// ontology store's data.
type EntityStore struct {
	ontologies *OntologyStore
}

// NewEntityStore returns an entity store that reads from the given ontology store.
func NewEntityStore(os *OntologyStore) *EntityStore {
	return &EntityStore{ontologies: os}
}

func (s *EntityStore) Get(_ context.Context, ontologyID, entityTypeID string) (*model.EntityType, error) {
	s.ontologies.mu.RLock()
	defer s.ontologies.mu.RUnlock()

	ont, ok := s.ontologies.data[ontologyID]
	if !ok {
		return nil, storage.ErrNotFound
	}
	for i := range ont.EntityTypes {
		if ont.EntityTypes[i].ID == entityTypeID {
			cp := ont.EntityTypes[i]
			return &cp, nil
		}
	}
	return nil, storage.ErrNotFound
}

func (s *EntityStore) ListByOntology(_ context.Context, ontologyID string) ([]model.EntityType, error) {
	s.ontologies.mu.RLock()
	defer s.ontologies.mu.RUnlock()

	ont, ok := s.ontologies.data[ontologyID]
	if !ok {
		return nil, storage.ErrNotFound
	}
	result := make([]model.EntityType, len(ont.EntityTypes))
	copy(result, ont.EntityTypes)
	return result, nil
}

func (s *EntityStore) Search(_ context.Context, nameOrTag string) ([]model.EntityType, error) {
	s.ontologies.mu.RLock()
	defer s.ontologies.mu.RUnlock()

	q := strings.ToLower(nameOrTag)
	var results []model.EntityType
	for _, ont := range s.ontologies.data {
		for _, et := range ont.EntityTypes {
			if strings.Contains(strings.ToLower(et.Name), q) {
				results = append(results, et)
				continue
			}
			for _, tag := range et.Tags {
				if strings.Contains(strings.ToLower(tag), q) {
					results = append(results, et)
					break
				}
			}
		}
	}
	return results, nil
}

// ---------- TripleStore ----------

// TripleStore is a concurrency-safe, in-memory triple store.
type TripleStore struct {
	mu      sync.RWMutex
	triples []*storage.Triple
}

// NewTripleStore returns an empty in-memory triple store.
func NewTripleStore() *TripleStore {
	return &TripleStore{}
}

func (s *TripleStore) Add(_ context.Context, t *storage.Triple) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now().UTC()
	}
	cp := *t
	s.triples = append(s.triples, &cp)
	return nil
}

func (s *TripleStore) Query(_ context.Context, p storage.TriplePattern) ([]*storage.Triple, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []*storage.Triple
	for _, t := range s.triples {
		if matchTriple(t, p) {
			cp := *t
			results = append(results, &cp)
		}
	}
	return results, nil
}

func (s *TripleStore) Delete(_ context.Context, p storage.TriplePattern) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	kept := make([]*storage.Triple, 0, len(s.triples))
	removed := 0
	for _, t := range s.triples {
		if matchTriple(t, p) {
			removed++
		} else {
			kept = append(kept, t)
		}
	}
	s.triples = kept
	return removed, nil
}

func (s *TripleStore) Count(_ context.Context, p storage.TriplePattern) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	n := 0
	for _, t := range s.triples {
		if matchTriple(t, p) {
			n++
		}
	}
	return n, nil
}

// matchTriple returns true when the triple satisfies the pattern (empty fields
// are wildcards).
func matchTriple(t *storage.Triple, p storage.TriplePattern) bool {
	if p.Subject != "" && t.Subject != p.Subject {
		return false
	}
	if p.Predicate != "" && t.Predicate != p.Predicate {
		return false
	}
	if p.Object != "" && t.Object != p.Object {
		return false
	}
	return true
}

// ---------- AuditStore ----------

// AuditStore is a concurrency-safe, in-memory audit log.
type AuditStore struct {
	mu      sync.RWMutex
	entries []storage.AuditEntry
}

// NewAuditStore returns an empty in-memory audit store.
func NewAuditStore() *AuditStore {
	return &AuditStore{}
}

func (s *AuditStore) Append(_ context.Context, entry storage.AuditEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}
	s.entries = append(s.entries, entry)
	return nil
}

func (s *AuditStore) Query(_ context.Context, f storage.AuditFilter) ([]storage.AuditEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []storage.AuditEntry
	for _, e := range s.entries {
		if f.UserID != "" && e.UserID != f.UserID {
			continue
		}
		if f.Action != "" && e.Action != f.Action {
			continue
		}
		if f.ResourceType != "" && e.ResourceType != f.ResourceType {
			continue
		}
		if f.ResourceID != "" && e.ResourceID != f.ResourceID {
			continue
		}
		if !f.Since.IsZero() && e.Timestamp.Before(f.Since) {
			continue
		}
		if !f.Until.IsZero() && e.Timestamp.After(f.Until) {
			continue
		}
		results = append(results, e)
	}

	// Apply offset / limit.
	if f.Offset > 0 {
		if f.Offset >= len(results) {
			return nil, nil
		}
		results = results[f.Offset:]
	}
	if f.Limit > 0 && f.Limit < len(results) {
		results = results[:f.Limit]
	}
	return results, nil
}

// ---------- compile-time interface checks ----------

var (
	_ storage.OntologyStore = (*OntologyStore)(nil)
	_ storage.EntityStore   = (*EntityStore)(nil)
	_ storage.TripleStore   = (*TripleStore)(nil)
	_ storage.AuditStore    = (*AuditStore)(nil)
)
