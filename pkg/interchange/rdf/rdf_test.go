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

package rdf

import (
	"encoding/json"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNTriplesRoundtrip(t *testing.T) {
	triples := []Triple{
		{
			Subject:   "http://example.org/Patient",
			Predicate: "http://www.w3.org/1999/02/22-rdf-syntax-ns#type",
			Object:    "http://www.w3.org/2002/07/owl#Class",
		},
		{
			Subject:   "http://example.org/name",
			Predicate: "http://www.w3.org/2000/01/rdf-schema#domain",
			Object:    "http://example.org/Patient",
		},
		{
			Subject:   "http://example.org/Patient",
			Predicate: "http://www.w3.org/2000/01/rdf-schema#comment",
			Object:    "A patient entity",
		},
	}

	// Serialize
	data := ToNTriples(triples)
	require.NotEmpty(t, data)

	nt := string(data)
	assert.Contains(t, nt, "<http://example.org/Patient>")
	assert.Contains(t, nt, "<http://www.w3.org/2002/07/owl#Class>")

	// Parse back
	parsed, err := FromNTriples(data)
	require.NoError(t, err)
	require.Len(t, parsed, 3)

	assert.Equal(t, "http://example.org/Patient", parsed[0].Subject)
	assert.Equal(t, "http://www.w3.org/1999/02/22-rdf-syntax-ns#type", parsed[0].Predicate)
	assert.Equal(t, "http://www.w3.org/2002/07/owl#Class", parsed[0].Object)

	// Literal roundtrip
	assert.Equal(t, "A patient entity", parsed[2].Object)
}

func TestNTriplesEmptyAndComments(t *testing.T) {
	input := []byte("# This is a comment\n\n# Another comment\n")
	triples, err := FromNTriples(input)
	require.NoError(t, err)
	assert.Empty(t, triples)
}

func TestNQuads(t *testing.T) {
	triples := []Triple{
		{
			Subject:   "http://example.org/Patient",
			Predicate: "http://www.w3.org/1999/02/22-rdf-syntax-ns#type",
			Object:    "http://www.w3.org/2002/07/owl#Class",
			Graph:     "http://example.org/graph1",
		},
	}

	data := ToNTriples(triples)
	assert.Contains(t, string(data), "<http://example.org/graph1>")
}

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
				Properties: []model.Property{
					{ID: "name", Name: "name", DataType: model.DataTypeString},
					{ID: "dob", Name: "dob", DataType: model.DataTypeDate},
				},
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

func TestJSONLDRoundtrip(t *testing.T) {
	onto := testOntology()

	// Export to JSON-LD
	data, err := ToJSONLD(onto)
	require.NoError(t, err)
	require.NotEmpty(t, data)

	// Verify JSON structure
	var doc map[string]interface{}
	err = json.Unmarshal(data, &doc)
	require.NoError(t, err)

	assert.Equal(t, "http://example.org/test", doc["@id"])
	assert.Equal(t, "owl:Ontology", doc["@type"])
	assert.NotNil(t, doc["@context"])
	assert.NotNil(t, doc["@graph"])

	graph, ok := doc["@graph"].([]interface{})
	require.True(t, ok)
	// 1 class + 2 datatype props + 1 object prop = 4 nodes
	assert.Len(t, graph, 4)

	// Import back
	imported, err := FromJSONLD(data)
	require.NoError(t, err)
	require.NotNil(t, imported)

	assert.Equal(t, "http://example.org/test", imported.Namespace)
	assert.Len(t, imported.EntityTypes, 1)
	assert.Equal(t, "Patient", imported.EntityTypes[0].Name)
	assert.Len(t, imported.EntityTypes[0].Properties, 2)
	assert.Len(t, imported.RelTypes, 1)
	assert.Equal(t, "treats", imported.RelTypes[0].Name)
}

func TestJSONLDNilOntology(t *testing.T) {
	_, err := ToJSONLD(nil)
	assert.Error(t, err)
}

func TestFromJSONLDInvalid(t *testing.T) {
	_, err := FromJSONLD([]byte("not json"))
	assert.Error(t, err)
}

func TestTripleFormatObject(t *testing.T) {
	// IRI
	assert.Equal(t, "<http://example.org/foo>", formatObject("http://example.org/foo"))
	// Literal string
	assert.Equal(t, `"hello world"`, formatObject("hello world"))
}
