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

package owl

import (
	"strings"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testOntology() *model.Ontology {
	return &model.Ontology{
		ID:        "test-onto",
		Name:      "TestOntology",
		Namespace: "http://example.org/test",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:          "patient",
				Name:        "Patient",
				Description: "A patient entity",
				SuperTypes:  []string{"Person"},
				Properties: []model.Property{
					{ID: "name", Name: "name", DataType: model.DataTypeString},
					{ID: "age", Name: "age", DataType: model.DataTypeInt},
					{ID: "active", Name: "active", DataType: model.DataTypeBool},
				},
				PHILevel: model.PHINone,
			},
			{
				ID:       "person",
				Name:     "Person",
				PHILevel: model.PHINone,
			},
		},
		RelTypes: []model.RelationshipType{
			{
				ID:          "treats",
				Name:        "treats",
				SourceType:  "Doctor",
				TargetType:  "Patient",
				Cardinality: model.OneToMany,
				Traversable: true,
			},
		},
	}
}

func TestExportImportRoundtrip(t *testing.T) {
	onto := testOntology()

	// Export to OWL XML
	data, err := Export(onto)
	require.NoError(t, err)
	require.NotEmpty(t, data)

	// Verify XML structure contains OWL elements
	xmlStr := string(data)
	assert.Contains(t, xmlStr, "<Class IRI=")
	assert.Contains(t, xmlStr, "http://example.org/test#Patient")
	assert.Contains(t, xmlStr, "http://example.org/test#Person")
	assert.Contains(t, xmlStr, "<DatatypeProperty IRI=")
	assert.Contains(t, xmlStr, "<ObjectProperty IRI=")
	assert.Contains(t, xmlStr, "<SubClassOf>")

	// Import back
	imported, err := Import(data)
	require.NoError(t, err)
	require.NotNil(t, imported)

	assert.Equal(t, onto.Namespace, imported.Namespace)
	assert.Len(t, imported.EntityTypes, 2)
	assert.Len(t, imported.RelTypes, 1)

	// Check Patient was reconstructed with properties
	var patient *model.EntityType
	for i := range imported.EntityTypes {
		if imported.EntityTypes[i].Name == "Patient" {
			patient = &imported.EntityTypes[i]
			break
		}
	}
	require.NotNil(t, patient, "Patient entity type should exist")
	assert.Len(t, patient.Properties, 3)
	assert.Equal(t, []string{"Person"}, patient.SuperTypes)

	// Check property data types survived roundtrip
	propTypes := make(map[string]model.DataType)
	for _, p := range patient.Properties {
		propTypes[p.Name] = p.DataType
	}
	assert.Equal(t, model.DataTypeString, propTypes["name"])
	assert.Equal(t, model.DataTypeInt, propTypes["age"])
	assert.Equal(t, model.DataTypeBool, propTypes["active"])

	// Check relationship
	assert.Equal(t, "treats", imported.RelTypes[0].Name)
	assert.Equal(t, "Doctor", imported.RelTypes[0].SourceType)
	assert.Equal(t, "Patient", imported.RelTypes[0].TargetType)
}

func TestExportTurtle(t *testing.T) {
	onto := testOntology()

	data, err := ExportTurtle(onto)
	require.NoError(t, err)

	ttl := string(data)
	assert.Contains(t, ttl, "@prefix owl:")
	assert.Contains(t, ttl, ":Patient a owl:Class")
	assert.Contains(t, ttl, "rdfs:subClassOf :Person")
	assert.Contains(t, ttl, ":name a owl:DatatypeProperty")
	assert.Contains(t, ttl, ":treats a owl:ObjectProperty")
	assert.Contains(t, ttl, "rdfs:domain :Doctor")
	assert.Contains(t, ttl, "rdfs:range :Patient")
}

func TestExportNilOntology(t *testing.T) {
	_, err := Export(nil)
	assert.Error(t, err)

	_, err = ExportTurtle(nil)
	assert.Error(t, err)
}

func TestDataTypeRoundtrip(t *testing.T) {
	types := []model.DataType{
		model.DataTypeString, model.DataTypeInt, model.DataTypeFloat,
		model.DataTypeBool, model.DataTypeDate, model.DataTypeDateTime,
		model.DataTypeBinary, model.DataTypeURI,
	}
	for _, dt := range types {
		xsd := dataTypeToXSD(dt)
		got := xsdToDataType(xsd)
		assert.Equal(t, dt, got, "roundtrip failed for %s", dt)
	}
}

func TestIRILocalName(t *testing.T) {
	assert.Equal(t, "Patient", iriLocalName("http://example.org/test#Patient"))
	assert.Equal(t, "thing", iriLocalName("http://example.org/thing"))
	assert.Equal(t, "bare", iriLocalName("bare"))
}

func TestOWLClassStructure(t *testing.T) {
	onto := &model.Ontology{
		ID:        "simple",
		Name:      "Simple",
		Namespace: "http://example.org/simple",
		Version:   model.SemanticVersion{Major: 1},
		EntityTypes: []model.EntityType{
			{
				ID:       "animal",
				Name:     "Animal",
				PHILevel: model.PHINone,
				Properties: []model.Property{
					{ID: "species", Name: "species", DataType: model.DataTypeString},
				},
			},
		},
	}

	data, err := Export(onto)
	require.NoError(t, err)

	xmlStr := string(data)
	// Should have proper XML header
	assert.True(t, strings.HasPrefix(xmlStr, "<?xml"))
	// Should have ontology IRI
	assert.Contains(t, xmlStr, `ontologyIRI="http://example.org/simple"`)
	// Should have the class and property
	assert.Contains(t, xmlStr, "http://example.org/simple#Animal")
	assert.Contains(t, xmlStr, "http://example.org/simple#species")
}
