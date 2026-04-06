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

package storage

import (
	"context"
	"errors"
	"time"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// Common sentinel errors returned by store implementations.
var (
	ErrNotFound       = errors.New("resource not found")
	ErrAlreadyExists  = errors.New("resource already exists")
	ErrInvalidFilter  = errors.New("invalid filter")
	ErrNotImplemented = errors.New("not implemented")
)

// ---------- Filter / query helpers ----------

// OntologyFilter holds optional predicates for listing ontologies.
type OntologyFilter struct {
	Namespace string
	CreatedBy string
	Tags      []string // match any tag on entity types within the ontology
	Limit     int
	Offset    int
}

// TriplePattern represents a subject-predicate-object pattern for querying the
// triple store. Empty strings act as wildcards.
type TriplePattern struct {
	Subject   string
	Predicate string
	Object    string
}

// Triple is a concrete subject-predicate-object fact stored in the triple store.
type Triple struct {
	Subject    string            `json:"subject"`
	Predicate  string            `json:"predicate"`
	Object     string            `json:"object"`
	OntologyID string            `json:"ontology_id"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	CreatedAt  time.Time         `json:"created_at"`
}

// AuditEntry records a single auditable action against the system.
type AuditEntry struct {
	ID           string    `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	UserID       string    `json:"user_id"`
	Action       string    `json:"action"`       // e.g. "create", "update", "delete"
	ResourceType string    `json:"resource_type"` // e.g. "ontology", "entity", "triple"
	ResourceID   string    `json:"resource_id"`
	Details      string    `json:"details,omitempty"`
	PrevHash     string    `json:"prev_hash"` // hash of the previous entry for tamper detection
}

// AuditFilter holds optional predicates for querying audit entries.
type AuditFilter struct {
	UserID       string
	Action       string
	ResourceType string
	ResourceID   string
	Since        time.Time
	Until        time.Time
	Limit        int
	Offset       int
}

// ---------- Store interfaces ----------

// OntologyStore persists ontology definitions.
type OntologyStore interface {
	Create(ctx context.Context, ont *model.Ontology) error
	Get(ctx context.Context, id string) (*model.Ontology, error)
	Update(ctx context.Context, ont *model.Ontology) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, filter OntologyFilter) ([]*model.Ontology, error)
	Search(ctx context.Context, nameOrTag string) ([]*model.Ontology, error)
}

// EntityStore provides read access to entity types within ontologies.
type EntityStore interface {
	Get(ctx context.Context, ontologyID, entityTypeID string) (*model.EntityType, error)
	ListByOntology(ctx context.Context, ontologyID string) ([]model.EntityType, error)
	Search(ctx context.Context, nameOrTag string) ([]model.EntityType, error)
}

// TripleStore manages subject-predicate-object facts.
type TripleStore interface {
	Add(ctx context.Context, triple *Triple) error
	Query(ctx context.Context, pattern TriplePattern) ([]*Triple, error)
	Delete(ctx context.Context, pattern TriplePattern) (int, error)
	Count(ctx context.Context, pattern TriplePattern) (int, error)
}

// AuditStore provides an append-only log of system mutations.
type AuditStore interface {
	Append(ctx context.Context, entry AuditEntry) error
	Query(ctx context.Context, filter AuditFilter) ([]AuditEntry, error)
}
