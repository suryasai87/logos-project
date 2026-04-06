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

// Package delta provides a storage backend that persists ontology data in
// Databricks Delta Lake tables via the SQL Statement Execution API.
//
// This is a stub implementation. All methods return ErrNotImplemented but
// include SQL query templates showing the intended Delta table schema.
package delta

import (
	"context"
	"fmt"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
)

// Config holds connection parameters for the Databricks SQL endpoint.
type Config struct {
	// WorkspaceHost is the Databricks workspace URL (e.g. "https://myws.cloud.databricks.com").
	WorkspaceHost string
	// SQLWarehouseID is the ID of the SQL warehouse to execute queries against.
	SQLWarehouseID string
	// Catalog is the Unity Catalog catalog name (e.g. "logos_catalog").
	Catalog string
	// Schema is the database schema within the catalog (e.g. "ontology").
	Schema string
	// Token is the Databricks personal access token or OAuth token.
	Token string
}

// Store implements storage.OntologyStore backed by Delta Lake tables.
type Store struct {
	cfg Config
}

// New returns a new Delta Lake store with the given configuration.
func New(cfg Config) *Store {
	return &Store{cfg: cfg}
}

// qualifiedTable returns a fully-qualified table name.
func (s *Store) qualifiedTable(table string) string {
	return fmt.Sprintf("%s.%s.%s", s.cfg.Catalog, s.cfg.Schema, table)
}

// ---------- OntologyStore ----------

// Create inserts a new ontology record.
//
// Intended SQL:
//
//	INSERT INTO {catalog}.{schema}.ontologies
//	  (id, name, namespace, version_major, version_minor, version_patch,
//	   description, created_at, updated_at, created_by, metadata)
//	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
//
// Entity types and relationship types are stored in separate child tables:
//
//	INSERT INTO {catalog}.{schema}.entity_types
//	  (id, ontology_id, name, description, namespace, phi_level, tags, super_types)
//	VALUES (?, ?, ?, ?, ?, ?, ?, ?)
//
//	INSERT INTO {catalog}.{schema}.relationship_types
//	  (id, ontology_id, name, description, source_type, target_type,
//	   cardinality, inverse, traversable)
//	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
func (s *Store) Create(_ context.Context, _ *model.Ontology) error {
	return fmt.Errorf("delta.Store.Create: %w", storage.ErrNotImplemented)
}

// Get retrieves an ontology by ID.
//
// Intended SQL:
//
//	SELECT id, name, namespace, version_major, version_minor, version_patch,
//	       description, created_at, updated_at, created_by, metadata
//	FROM {catalog}.{schema}.ontologies
//	WHERE id = ?
//
//	SELECT id, ontology_id, name, description, namespace, phi_level, tags, super_types
//	FROM {catalog}.{schema}.entity_types
//	WHERE ontology_id = ?
func (s *Store) Get(_ context.Context, _ string) (*model.Ontology, error) {
	return nil, fmt.Errorf("delta.Store.Get: %w", storage.ErrNotImplemented)
}

// Update replaces an existing ontology record.
//
// Intended SQL:
//
//	MERGE INTO {catalog}.{schema}.ontologies AS target
//	USING (SELECT ? AS id) AS source
//	ON target.id = source.id
//	WHEN MATCHED THEN UPDATE SET
//	  name = ?, namespace = ?, version_major = ?, version_minor = ?, version_patch = ?,
//	  description = ?, updated_at = ?, metadata = ?
func (s *Store) Update(_ context.Context, _ *model.Ontology) error {
	return fmt.Errorf("delta.Store.Update: %w", storage.ErrNotImplemented)
}

// Delete removes an ontology and its child records.
//
// Intended SQL:
//
//	DELETE FROM {catalog}.{schema}.entity_types WHERE ontology_id = ?;
//	DELETE FROM {catalog}.{schema}.relationship_types WHERE ontology_id = ?;
//	DELETE FROM {catalog}.{schema}.rules WHERE ontology_id = ?;
//	DELETE FROM {catalog}.{schema}.ontologies WHERE id = ?;
func (s *Store) Delete(_ context.Context, _ string) error {
	return fmt.Errorf("delta.Store.Delete: %w", storage.ErrNotImplemented)
}

// List returns ontologies matching the filter criteria.
//
// Intended SQL:
//
//	SELECT o.id, o.name, o.namespace, o.version_major, o.version_minor, o.version_patch,
//	       o.description, o.created_at, o.updated_at, o.created_by, o.metadata
//	FROM {catalog}.{schema}.ontologies o
//	WHERE (? IS NULL OR o.namespace = ?)
//	  AND (? IS NULL OR o.created_by = ?)
//	ORDER BY o.created_at DESC
//	LIMIT ? OFFSET ?
func (s *Store) List(_ context.Context, _ storage.OntologyFilter) ([]*model.Ontology, error) {
	return nil, fmt.Errorf("delta.Store.List: %w", storage.ErrNotImplemented)
}

// Search finds ontologies whose name or entity-type tags match the query.
//
// Intended SQL:
//
//	SELECT DISTINCT o.*
//	FROM {catalog}.{schema}.ontologies o
//	LEFT JOIN {catalog}.{schema}.entity_types et ON et.ontology_id = o.id
//	WHERE LOWER(o.name) LIKE LOWER(CONCAT('%', ?, '%'))
//	   OR EXISTS (
//	     SELECT 1 FROM EXPLODE(et.tags) AS t
//	     WHERE LOWER(t.col) LIKE LOWER(CONCAT('%', ?, '%'))
//	   )
func (s *Store) Search(_ context.Context, _ string) ([]*model.Ontology, error) {
	return nil, fmt.Errorf("delta.Store.Search: %w", storage.ErrNotImplemented)
}

// ---------- compile-time interface check ----------

var _ storage.OntologyStore = (*Store)(nil)
