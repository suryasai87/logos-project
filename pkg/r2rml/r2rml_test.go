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

package r2rml

import (
	"encoding/json"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSimpleTableMapping(t *testing.T) {
	input := Mapping{
		TriplesMaps: []TriplesMap{
			{
				ID: "patient-map",
				LogicalTable: LogicalTable{
					TableName: "hls_catalog.gold.patients",
				},
				SubjectMap: SubjectMap{
					Template: "http://example.org/patient/{patient_id}",
					Class:    "http://example.org/Patient",
					TermType: IRI,
				},
				PredicateObjectMaps: []PredicateObjectMap{
					{
						PredicateMaps: []PredicateMap{{Constant: "http://example.org/name"}},
						ObjectMaps:    []ObjectMap{{Column: "patient_name"}},
					},
					{
						PredicateMaps: []PredicateMap{{Constant: "http://example.org/dob"}},
						ObjectMaps:    []ObjectMap{{Column: "date_of_birth", DataType: "xsd:date"}},
					},
				},
			},
		},
	}

	data, err := json.Marshal(input)
	require.NoError(t, err)

	mapping, err := ParseMapping(data)
	require.NoError(t, err)
	require.Len(t, mapping.TriplesMaps, 1)

	tm := mapping.TriplesMaps[0]
	assert.Equal(t, "patient-map", tm.ID)
	assert.Equal(t, "hls_catalog.gold.patients", tm.LogicalTable.TableName)
	assert.Empty(t, tm.LogicalTable.SQLQuery)
	assert.Equal(t, "http://example.org/patient/{patient_id}", tm.SubjectMap.Template)
	assert.Equal(t, "http://example.org/Patient", tm.SubjectMap.Class)
	assert.Equal(t, IRI, tm.SubjectMap.TermType)
	require.Len(t, tm.PredicateObjectMaps, 2)

	// First predicate-object: name column
	pom0 := tm.PredicateObjectMaps[0]
	assert.Equal(t, "http://example.org/name", pom0.PredicateMaps[0].Constant)
	assert.Equal(t, "patient_name", pom0.ObjectMaps[0].Column)

	// Second predicate-object: date of birth with xsd:date type
	pom1 := tm.PredicateObjectMaps[1]
	assert.Equal(t, "http://example.org/dob", pom1.PredicateMaps[0].Constant)
	assert.Equal(t, "date_of_birth", pom1.ObjectMaps[0].Column)
	assert.Equal(t, "xsd:date", pom1.ObjectMaps[0].DataType)
}

func TestParseMappingWithJoinCondition(t *testing.T) {
	input := Mapping{
		TriplesMaps: []TriplesMap{
			{
				ID: "encounter-map",
				LogicalTable: LogicalTable{
					TableName: "hls_catalog.gold.encounters",
				},
				SubjectMap: SubjectMap{
					Template: "http://example.org/encounter/{encounter_id}",
					Class:    "http://example.org/Encounter",
					TermType: IRI,
				},
				PredicateObjectMaps: []PredicateObjectMap{
					{
						PredicateMaps: []PredicateMap{{Constant: "http://example.org/hasPatient"}},
						ObjectMaps: []ObjectMap{
							{
								ParentTriplesMap: "patient-map",
								JoinCondition: &JoinCondition{
									Child:  "patient_id",
									Parent: "patient_id",
								},
							},
						},
					},
				},
			},
			{
				ID: "patient-map",
				LogicalTable: LogicalTable{
					TableName: "hls_catalog.gold.patients",
				},
				SubjectMap: SubjectMap{
					Template: "http://example.org/patient/{patient_id}",
					TermType: IRI,
				},
				PredicateObjectMaps: []PredicateObjectMap{
					{
						PredicateMaps: []PredicateMap{{Constant: "http://example.org/name"}},
						ObjectMaps:    []ObjectMap{{Column: "patient_name"}},
					},
				},
			},
		},
	}

	data, err := json.Marshal(input)
	require.NoError(t, err)

	mapping, err := ParseMapping(data)
	require.NoError(t, err)
	require.Len(t, mapping.TriplesMaps, 2)

	// Verify the join condition on the encounter map.
	encounterMap := mapping.TriplesMaps[0]
	assert.Equal(t, "encounter-map", encounterMap.ID)
	require.Len(t, encounterMap.PredicateObjectMaps, 1)

	joinOM := encounterMap.PredicateObjectMaps[0].ObjectMaps[0]
	assert.Equal(t, "patient-map", joinOM.ParentTriplesMap)
	require.NotNil(t, joinOM.JoinCondition)
	assert.Equal(t, "patient_id", joinOM.JoinCondition.Child)
	assert.Equal(t, "patient_id", joinOM.JoinCondition.Parent)
}

func TestGenerateFromDataBindings(t *testing.T) {
	onto := &model.Ontology{
		ID:        "hls-ontology",
		Name:      "HLS Ontology",
		Namespace: "http://logos.example.org/hls",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:       "Patient",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{ID: "patient_id", Name: "Patient ID", DataType: model.DataTypeString},
					{ID: "name", Name: "Name", DataType: model.DataTypeString},
					{ID: "dob", Name: "Date of Birth", DataType: model.DataTypeDate},
					{ID: "active", Name: "Active", DataType: model.DataTypeBool},
				},
			},
		},
	}

	bindings := []*model.DataBinding{
		{
			ID:           "patient-binding",
			EntityTypeID: "Patient",
			CatalogName:  "hls_catalog",
			SchemaName:   "gold",
			TableName:    "patients",
			ColumnMappings: []model.ColumnMapping{
				{PropertyID: "patient_id", ColumnName: "pat_id"},
				{PropertyID: "name", ColumnName: "patient_name"},
				{PropertyID: "dob", ColumnName: "date_of_birth"},
				{PropertyID: "active", ColumnName: "is_active"},
			},
			RefreshPolicy: model.RefreshPolicy{Mode: "full"},
		},
	}

	mapping := GenerateFromBindings(bindings, onto)
	require.Len(t, mapping.TriplesMaps, 1)

	tm := mapping.TriplesMaps[0]
	assert.Equal(t, "patient-binding", tm.ID)
	assert.Equal(t, "hls_catalog.gold.patients", tm.LogicalTable.TableName)

	// Subject should use namespace/lowercase-class/{id_column}
	assert.Equal(t, "http://logos.example.org/hls/patient/{pat_id}", tm.SubjectMap.Template)
	assert.Equal(t, "http://logos.example.org/hls/Patient", tm.SubjectMap.Class)
	assert.Equal(t, IRI, tm.SubjectMap.TermType)

	// Should have 4 predicate-object maps (one per column mapping).
	require.Len(t, tm.PredicateObjectMaps, 4)

	// Verify the first POM: patient_id -> pat_id column, xsd:string type.
	pom0 := tm.PredicateObjectMaps[0]
	assert.Equal(t, "http://logos.example.org/hls/patient_id", pom0.PredicateMaps[0].Constant)
	assert.Equal(t, "pat_id", pom0.ObjectMaps[0].Column)
	assert.Equal(t, "xsd:string", pom0.ObjectMaps[0].DataType)

	// Verify the dob POM has xsd:date type.
	pom2 := tm.PredicateObjectMaps[2]
	assert.Equal(t, "http://logos.example.org/hls/dob", pom2.PredicateMaps[0].Constant)
	assert.Equal(t, "date_of_birth", pom2.ObjectMaps[0].Column)
	assert.Equal(t, "xsd:date", pom2.ObjectMaps[0].DataType)

	// Verify the active POM has xsd:boolean type.
	pom3 := tm.PredicateObjectMaps[3]
	assert.Equal(t, "http://logos.example.org/hls/active", pom3.PredicateMaps[0].Constant)
	assert.Equal(t, "is_active", pom3.ObjectMaps[0].Column)
	assert.Equal(t, "xsd:boolean", pom3.ObjectMaps[0].DataType)
}

func TestExpandTemplate(t *testing.T) {
	tests := []struct {
		name     string
		template string
		values   map[string]string
		want     string
	}{
		{
			name:     "single column",
			template: "http://example.org/patient/{patient_id}",
			values:   map[string]string{"patient_id": "P-12345"},
			want:     "http://example.org/patient/P-12345",
		},
		{
			name:     "multiple columns",
			template: "http://example.org/{type}/{id}",
			values:   map[string]string{"type": "encounter", "id": "E-001"},
			want:     "http://example.org/encounter/E-001",
		},
		{
			name:     "no placeholders",
			template: "http://example.org/static",
			values:   map[string]string{"unused": "value"},
			want:     "http://example.org/static",
		},
		{
			name:     "empty values",
			template: "http://example.org/{a}/{b}",
			values:   map[string]string{},
			want:     "http://example.org/{a}/{b}",
		},
		{
			name:     "repeated placeholder",
			template: "http://example.org/{id}/details/{id}",
			values:   map[string]string{"id": "42"},
			want:     "http://example.org/42/details/42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ExpandTemplate(tt.template, tt.values)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseMapping_Validation(t *testing.T) {
	t.Run("empty data", func(t *testing.T) {
		_, err := ParseMapping([]byte{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "empty mapping data")
	})

	t.Run("invalid JSON", func(t *testing.T) {
		_, err := ParseMapping([]byte(`{invalid`))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to parse mapping")
	})

	t.Run("empty triples maps", func(t *testing.T) {
		_, err := ParseMapping([]byte(`{"triples_maps":[]}`))
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "at least one triples map")
	})

	t.Run("duplicate triples map IDs", func(t *testing.T) {
		input := Mapping{
			TriplesMaps: []TriplesMap{
				{
					ID:         "dup",
					LogicalTable: LogicalTable{TableName: "t1"},
					SubjectMap: SubjectMap{Template: "http://x/{id}"},
					PredicateObjectMaps: []PredicateObjectMap{
						{
							PredicateMaps: []PredicateMap{{Constant: "http://x/p"}},
							ObjectMaps:    []ObjectMap{{Column: "c"}},
						},
					},
				},
				{
					ID:         "dup",
					LogicalTable: LogicalTable{TableName: "t2"},
					SubjectMap: SubjectMap{Template: "http://x/{id}"},
					PredicateObjectMaps: []PredicateObjectMap{
						{
							PredicateMaps: []PredicateMap{{Constant: "http://x/p"}},
							ObjectMaps:    []ObjectMap{{Column: "c"}},
						},
					},
				},
			},
		}
		data, _ := json.Marshal(input)
		_, err := ParseMapping(data)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "duplicate triples map id")
	})
}

func TestGenerateFromBindings_Empty(t *testing.T) {
	onto := &model.Ontology{
		ID:        "test",
		Name:      "Test",
		Namespace: "http://test.org",
		Version:   model.SemanticVersion{Major: 1},
	}
	mapping := GenerateFromBindings(nil, onto)
	assert.Empty(t, mapping.TriplesMaps)
}

func TestGenerateFromBindings_NamespaceTrailingSlash(t *testing.T) {
	onto := &model.Ontology{
		ID:        "test",
		Name:      "Test",
		Namespace: "http://test.org/ns/",
		Version:   model.SemanticVersion{Major: 1},
		EntityTypes: []model.EntityType{
			{
				ID:       "Thing",
				Name:     "Thing",
				PHILevel: model.PHINone,
				Properties: []model.Property{
					{ID: "tid", Name: "ID", DataType: model.DataTypeString},
				},
			},
		},
	}

	bindings := []*model.DataBinding{
		{
			ID:           "thing-binding",
			EntityTypeID: "Thing",
			CatalogName:  "cat",
			SchemaName:   "sch",
			TableName:    "things",
			ColumnMappings: []model.ColumnMapping{
				{PropertyID: "tid", ColumnName: "thing_id"},
			},
			RefreshPolicy: model.RefreshPolicy{Mode: "full"},
		},
	}

	mapping := GenerateFromBindings(bindings, onto)
	require.Len(t, mapping.TriplesMaps, 1)
	// Namespace already ends with "/", should not double up.
	assert.Equal(t, "http://test.org/ns/thing/{thing_id}", mapping.TriplesMaps[0].SubjectMap.Template)
	assert.Equal(t, "http://test.org/ns/Thing", mapping.TriplesMaps[0].SubjectMap.Class)
}
