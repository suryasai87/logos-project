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

// Package osi implements the Open Semantic Interchange (OSI) format for
// bundling multiple LOGOS ontologies and mappings into a single document.
package osi

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// Version is the current OSI format version.
const Version = "1.0.0"

// OSIDocument is the top-level Open Semantic Interchange envelope.
type OSIDocument struct {
	Version    string            `json:"version"`
	CreatedAt  time.Time         `json:"created_at"`
	Ontologies []OntologyRef     `json:"ontologies"`
	Mappings   []MappingRef      `json:"mappings,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

// OntologyRef holds a serialized ontology within the OSI document.
type OntologyRef struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Namespace string          `json:"namespace"`
	Version   string          `json:"version"`
	Ontology  *model.Ontology `json:"ontology"`
}

// MappingRef holds a reference to an R2RML-style mapping.
type MappingRef struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	SourceType  string            `json:"source_type"`
	TargetOntology string         `json:"target_ontology"`
	Triples     int               `json:"triples"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	RawMapping  json.RawMessage   `json:"raw_mapping,omitempty"`
}

// Export creates an OSIDocument from a set of ontologies and optional mappings.
// The mappings parameter accepts any values that can be JSON-marshaled; pass nil
// if no mappings are needed.
func Export(ontos []*model.Ontology, mappings []interface{}) (*OSIDocument, error) {
	if len(ontos) == 0 {
		return nil, fmt.Errorf("osi: at least one ontology is required")
	}

	doc := &OSIDocument{
		Version:   Version,
		CreatedAt: time.Now().UTC(),
		Metadata:  map[string]string{"generator": "logos-osi"},
	}

	for _, onto := range ontos {
		if onto == nil {
			continue
		}
		ref := OntologyRef{
			ID:        onto.ID,
			Name:      onto.Name,
			Namespace: onto.Namespace,
			Version:   onto.Version.String(),
			Ontology:  onto,
		}
		doc.Ontologies = append(doc.Ontologies, ref)
	}

	for i, m := range mappings {
		if m == nil {
			continue
		}
		raw, err := json.Marshal(m)
		if err != nil {
			return nil, fmt.Errorf("osi: marshal mapping[%d]: %w", i, err)
		}
		ref := MappingRef{
			ID:         fmt.Sprintf("mapping-%d", i),
			Name:       fmt.Sprintf("Mapping %d", i),
			RawMapping: raw,
		}
		doc.Mappings = append(doc.Mappings, ref)
	}

	return doc, nil
}

// Import extracts ontologies from an OSIDocument.
func Import(doc *OSIDocument) ([]*model.Ontology, error) {
	if doc == nil {
		return nil, fmt.Errorf("osi: document is nil")
	}

	var ontos []*model.Ontology
	for i, ref := range doc.Ontologies {
		if ref.Ontology == nil {
			return nil, fmt.Errorf("osi: ontology[%d] (%s) has nil ontology data", i, ref.ID)
		}
		ontos = append(ontos, ref.Ontology)
	}
	return ontos, nil
}

// MarshalJSON serializes the OSIDocument to JSON.
func (d *OSIDocument) MarshalJSON() ([]byte, error) {
	// Use an alias to avoid infinite recursion.
	type Alias OSIDocument
	return json.MarshalIndent((*Alias)(d), "", "  ")
}

// UnmarshalJSON deserializes an OSIDocument from JSON.
func (d *OSIDocument) UnmarshalJSON(data []byte) error {
	type Alias OSIDocument
	var alias Alias
	if err := json.Unmarshal(data, &alias); err != nil {
		return fmt.Errorf("osi: unmarshal: %w", err)
	}
	*d = OSIDocument(alias)
	return nil
}
