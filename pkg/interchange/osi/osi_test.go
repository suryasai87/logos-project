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

package osi

import (
	"encoding/json"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testOntology(id, name, ns string) *model.Ontology {
	return &model.Ontology{
		ID:        id,
		Name:      name,
		Namespace: ns,
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:       "entity-1",
				Name:     "Entity1",
				PHILevel: model.PHINone,
				Properties: []model.Property{
					{ID: "prop-1", Name: "prop1", DataType: model.DataTypeString},
				},
			},
		},
	}
}

func TestOSIDocumentRoundtrip(t *testing.T) {
	onto1 := testOntology("onto-1", "Ontology1", "http://example.org/onto1")
	onto2 := testOntology("onto-2", "Ontology2", "http://example.org/onto2")

	// Export
	doc, err := Export([]*model.Ontology{onto1, onto2}, nil)
	require.NoError(t, err)
	require.NotNil(t, doc)

	assert.Equal(t, Version, doc.Version)
	assert.Len(t, doc.Ontologies, 2)
	assert.Equal(t, "onto-1", doc.Ontologies[0].ID)
	assert.Equal(t, "onto-2", doc.Ontologies[1].ID)
	assert.False(t, doc.CreatedAt.IsZero())

	// Marshal to JSON
	data, err := json.Marshal(doc)
	require.NoError(t, err)
	require.NotEmpty(t, data)

	// Unmarshal back
	var doc2 OSIDocument
	err = json.Unmarshal(data, &doc2)
	require.NoError(t, err)

	assert.Equal(t, doc.Version, doc2.Version)
	assert.Len(t, doc2.Ontologies, 2)

	// Import ontologies
	ontos, err := Import(&doc2)
	require.NoError(t, err)
	require.Len(t, ontos, 2)

	assert.Equal(t, "onto-1", ontos[0].ID)
	assert.Equal(t, "Ontology1", ontos[0].Name)
	assert.Len(t, ontos[0].EntityTypes, 1)
	assert.Equal(t, "onto-2", ontos[1].ID)
}

func TestOSIWithMappings(t *testing.T) {
	onto := testOntology("onto-1", "Ontology1", "http://example.org/onto1")

	mapping := map[string]interface{}{
		"source": "table_patients",
		"target": "Patient",
		"columns": map[string]string{
			"patient_name": "name",
			"patient_dob":  "dob",
		},
	}

	doc, err := Export([]*model.Ontology{onto}, []interface{}{mapping})
	require.NoError(t, err)
	assert.Len(t, doc.Mappings, 1)
	assert.Equal(t, "mapping-0", doc.Mappings[0].ID)
	assert.NotEmpty(t, doc.Mappings[0].RawMapping)

	// Verify raw mapping can be unmarshaled
	var m map[string]interface{}
	err = json.Unmarshal(doc.Mappings[0].RawMapping, &m)
	require.NoError(t, err)
	assert.Equal(t, "table_patients", m["source"])
}

func TestExportEmptyOntologies(t *testing.T) {
	_, err := Export(nil, nil)
	assert.Error(t, err)

	_, err = Export([]*model.Ontology{}, nil)
	assert.Error(t, err)
}

func TestImportNilDocument(t *testing.T) {
	_, err := Import(nil)
	assert.Error(t, err)
}

func TestMarshalUnmarshalJSON(t *testing.T) {
	doc := &OSIDocument{
		Version: Version,
		Ontologies: []OntologyRef{
			{
				ID:       "test",
				Name:     "Test",
				Ontology: testOntology("test", "Test", "http://example.org/test"),
			},
		},
		Metadata: map[string]string{"key": "value"},
	}

	data, err := doc.MarshalJSON()
	require.NoError(t, err)

	var doc2 OSIDocument
	err = doc2.UnmarshalJSON(data)
	require.NoError(t, err)

	assert.Equal(t, Version, doc2.Version)
	assert.Len(t, doc2.Ontologies, 1)
	assert.Equal(t, "value", doc2.Metadata["key"])
}
