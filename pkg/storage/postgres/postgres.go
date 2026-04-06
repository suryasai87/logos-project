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

// Package postgres provides a storage backend that persists ontology data in
// PostgreSQL (or Databricks Lakebase, which exposes a PostgreSQL-compatible
// wire protocol).
//
// This is a stub implementation. All methods return ErrNotImplemented but
// include SQL query templates showing the intended table schema.
package postgres

import (
	"context"
	"fmt"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
)

// Config holds connection parameters for the PostgreSQL / Lakebase endpoint.
type Config struct {
	// Host is the database hostname (e.g. "lakebase-project.cloud.databricks.com").
	Host string
	// Port is the TCP port (default 5432 for PostgreSQL, 443 for Lakebase).
	Port int
	// Database is the database name.
	Database string
	// Schema is the schema within the database (default "public").
	Schema string
	// User is the database username or service principal ID.
	User string
	// Password is the password or OAuth token.
	Password string
	// SSLMode controls the TLS setting (e.g. "require", "verify-full").
	SSLMode string
}

// Store implements storage.OntologyStore backed by PostgreSQL / Lakebase.
type Store struct {
	cfg Config
}

// New returns a new PostgreSQL store with the given configuration.
func New(cfg Config) *Store {
	return &Store{cfg: cfg}
}

// ---------- OntologyStore ----------

// Create inserts a new ontology record.
//
// Intended DDL:
//
//	CREATE TABLE IF NOT EXISTS ontologies (
//	  id           TEXT PRIMARY KEY,
//	  name         TEXT NOT NULL,
//	  namespace    TEXT NOT NULL,
//	  version_major INT NOT NULL DEFAULT 0,
//	  version_minor INT NOT NULL DEFAULT 0,
//	  version_patch INT NOT NULL DEFAULT 0,
//	  description  TEXT,
//	  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
//	  updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
//	  created_by   TEXT NOT NULL,
//	  metadata     JSONB
//	);
//
// Intended SQL:
//
//	INSERT INTO ontologies (id, name, namespace, version_major, version_minor,
//	  version_patch, description, created_at, updated_at, created_by, metadata)
//	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
func (s *Store) Create(_ context.Context, _ *model.Ontology) error {
	return fmt.Errorf("postgres.Store.Create: %w", storage.ErrNotImplemented)
}

// Get retrieves an ontology by ID.
//
// Intended SQL:
//
//	SELECT id, name, namespace, version_major, version_minor, version_patch,
//	       description, created_at, updated_at, created_by, metadata
//	FROM ontologies WHERE id = $1
func (s *Store) Get(_ context.Context, _ string) (*model.Ontology, error) {
	return nil, fmt.Errorf("postgres.Store.Get: %w", storage.ErrNotImplemented)
}

// Update replaces an existing ontology record.
//
// Intended SQL:
//
//	UPDATE ontologies SET
//	  name = $2, namespace = $3, version_major = $4, version_minor = $5,
//	  version_patch = $6, description = $7, updated_at = $8, metadata = $9
//	WHERE id = $1
func (s *Store) Update(_ context.Context, _ *model.Ontology) error {
	return fmt.Errorf("postgres.Store.Update: %w", storage.ErrNotImplemented)
}

// Delete removes an ontology and its child records.
//
// Intended SQL (within a transaction):
//
//	DELETE FROM properties WHERE entity_type_id IN
//	  (SELECT id FROM entity_types WHERE ontology_id = $1);
//	DELETE FROM entity_types WHERE ontology_id = $1;
//	DELETE FROM relationship_types WHERE ontology_id = $1;
//	DELETE FROM rules WHERE ontology_id = $1;
//	DELETE FROM ontologies WHERE id = $1;
func (s *Store) Delete(_ context.Context, _ string) error {
	return fmt.Errorf("postgres.Store.Delete: %w", storage.ErrNotImplemented)
}

// List returns ontologies matching the filter criteria.
//
// Intended SQL:
//
//	SELECT id, name, namespace, version_major, version_minor, version_patch,
//	       description, created_at, updated_at, created_by, metadata
//	FROM ontologies
//	WHERE ($1::TEXT IS NULL OR namespace = $1)
//	  AND ($2::TEXT IS NULL OR created_by = $2)
//	ORDER BY created_at DESC
//	LIMIT $3 OFFSET $4
func (s *Store) List(_ context.Context, _ storage.OntologyFilter) ([]*model.Ontology, error) {
	return nil, fmt.Errorf("postgres.Store.List: %w", storage.ErrNotImplemented)
}

// Search finds ontologies whose name or entity-type tags match the query.
//
// Intended DDL for entity_types:
//
//	CREATE TABLE IF NOT EXISTS entity_types (
//	  id           TEXT PRIMARY KEY,
//	  ontology_id  TEXT NOT NULL REFERENCES ontologies(id),
//	  name         TEXT NOT NULL,
//	  description  TEXT,
//	  namespace    TEXT,
//	  phi_level    TEXT NOT NULL DEFAULT 'None',
//	  tags         TEXT[] DEFAULT '{}',
//	  super_types  TEXT[] DEFAULT '{}'
//	);
//
// Intended SQL:
//
//	SELECT DISTINCT o.*
//	FROM ontologies o
//	LEFT JOIN entity_types et ON et.ontology_id = o.id
//	WHERE o.name ILIKE '%' || $1 || '%'
//	   OR $1 = ANY(et.tags)
func (s *Store) Search(_ context.Context, _ string) ([]*model.Ontology, error) {
	return nil, fmt.Errorf("postgres.Store.Search: %w", storage.ErrNotImplemented)
}

// ---------- compile-time interface check ----------

var _ storage.OntologyStore = (*Store)(nil)
