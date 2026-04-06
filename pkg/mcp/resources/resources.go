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

package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/logos-project/logos/pkg/storage"
)

// Resource is the interface every MCP resource provider must implement.
type Resource interface {
	// Definition returns the resource metadata.
	Definition() ResourceDef
	// Match returns true if the given URI matches this resource.
	Match(uri string) bool
	// Read returns the resource content as JSON text for the given URI.
	Read(ctx context.Context, uri string) (string, error)
}

// ResourceDef holds static metadata for an MCP resource.
type ResourceDef struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
}

// Deps holds shared dependencies injected into resource providers.
type Deps struct {
	Ontologies storage.OntologyStore
	Entities   storage.EntityStore
}

// Registry returns all available LOGOS MCP resources.
func Registry(deps Deps) []Resource {
	return []Resource{
		&OntologyResource{deps: deps},
		&EntityResource{deps: deps},
	}
}

// ---------- ontology://{id} ----------

// OntologyResource provides access to ontology definitions.
type OntologyResource struct{ deps Deps }

func (r *OntologyResource) Definition() ResourceDef {
	return ResourceDef{
		URI:         "ontology://{id}",
		Name:        "Ontology",
		Description: "A full ontology definition including entity types, relationships, and rules.",
		MimeType:    "application/json",
	}
}

func (r *OntologyResource) Match(uri string) bool {
	return strings.HasPrefix(uri, "ontology://")
}

func (r *OntologyResource) Read(ctx context.Context, uri string) (string, error) {
	id := strings.TrimPrefix(uri, "ontology://")
	if id == "" {
		return "", fmt.Errorf("ontology resource: id is required in URI")
	}
	ont, err := r.deps.Ontologies.Get(ctx, id)
	if err != nil {
		return "", fmt.Errorf("ontology resource: %w", err)
	}
	data, err := json.MarshalIndent(ont, "", "  ")
	if err != nil {
		return "", fmt.Errorf("ontology resource: marshal: %w", err)
	}
	return string(data), nil
}

// ---------- entity://{id} ----------

// EntityResource provides access to entity type definitions.
type EntityResource struct{ deps Deps }

func (r *EntityResource) Definition() ResourceDef {
	return ResourceDef{
		URI:         "entity://{id}",
		Name:        "Entity Type",
		Description: "An entity type definition with properties, constraints, and metadata.",
		MimeType:    "application/json",
	}
}

func (r *EntityResource) Match(uri string) bool {
	return strings.HasPrefix(uri, "entity://")
}

func (r *EntityResource) Read(ctx context.Context, uri string) (string, error) {
	id := strings.TrimPrefix(uri, "entity://")
	if id == "" {
		return "", fmt.Errorf("entity resource: id is required in URI")
	}
	// Search for the entity type across all ontologies.
	entities, err := r.deps.Entities.Search(ctx, id)
	if err != nil {
		return "", fmt.Errorf("entity resource: %w", err)
	}
	// Find exact match by ID.
	for _, et := range entities {
		if et.ID == id {
			data, err := json.MarshalIndent(et, "", "  ")
			if err != nil {
				return "", fmt.Errorf("entity resource: marshal: %w", err)
			}
			return string(data), nil
		}
	}
	return "", fmt.Errorf("entity resource: entity type %q not found", id)
}
