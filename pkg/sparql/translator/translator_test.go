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

package translator

import (
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/sparql/parser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------- test fixtures ----------

func patientBinding() *model.DataBinding {
	return &model.DataBinding{
		ID:           "bind-patient",
		EntityTypeID: "Patient",
		CatalogName:  "hls_catalog",
		SchemaName:   "clinical",
		TableName:    "patients",
		ColumnMappings: []model.ColumnMapping{
			{PropertyID: "id", ColumnName: "patient_id"},
			{PropertyID: "name", ColumnName: "patient_name"},
			{PropertyID: "birthDate", ColumnName: "birth_date"},
			{PropertyID: "gender", ColumnName: "gender"},
		},
		RefreshPolicy: model.RefreshPolicy{Mode: "full"},
	}
}

func encounterBinding() *model.DataBinding {
	return &model.DataBinding{
		ID:           "bind-encounter",
		EntityTypeID: "Encounter",
		CatalogName:  "hls_catalog",
		SchemaName:   "clinical",
		TableName:    "encounters",
		ColumnMappings: []model.ColumnMapping{
			{PropertyID: "id", ColumnName: "encounter_id"},
			{PropertyID: "Patient_id", ColumnName: "patient_id"},
			{PropertyID: "date", ColumnName: "encounter_date"},
			{PropertyID: "status", ColumnName: "status"},
		},
		RefreshPolicy: model.RefreshPolicy{Mode: "full"},
	}
}

func diagnosisBinding() *model.DataBinding {
	return &model.DataBinding{
		ID:           "bind-diagnosis",
		EntityTypeID: "Diagnosis",
		CatalogName:  "hls_catalog",
		SchemaName:   "clinical",
		TableName:    "diagnoses",
		ColumnMappings: []model.ColumnMapping{
			{PropertyID: "id", ColumnName: "diagnosis_id"},
			{PropertyID: "Encounter_id", ColumnName: "encounter_id"},
			{PropertyID: "code", ColumnName: "icd_code"},
			{PropertyID: "description", ColumnName: "description"},
		},
		RefreshPolicy: model.RefreshPolicy{Mode: "full"},
	}
}

// Helper to create triple: ?var a prefix:Type
func typeTriple(varName, pname string) parser.TriplePattern {
	return parser.TriplePattern{
		Subject:   parser.Node{Type: parser.NodeVariable, Value: varName},
		Predicate: parser.Node{Type: parser.NodeIRI, Value: "a"},
		Object:    parser.Node{Type: parser.NodeIRI, Value: pname},
	}
}

// Helper to create triple: ?subj prefix:prop ?obj
func propTriple(subjVar, pname, objVar string) parser.TriplePattern {
	return parser.TriplePattern{
		Subject:   parser.Node{Type: parser.NodeVariable, Value: subjVar},
		Predicate: parser.Node{Type: parser.NodeIRI, Value: pname},
		Object:    parser.Node{Type: parser.NodeVariable, Value: objVar},
	}
}

var fhirPrefix = parser.Prefix{Name: "fhir", IRI: "http://hl7.org/fhir/"}

// ---------- tests ----------

func TestSimpleSelect(t *testing.T) {
	// SELECT ?name ?gender WHERE { ?p a fhir:Patient . ?p fhir:name ?name . ?p fhir:gender ?gender }
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
			{Name: "gender"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
				propTriple("p", "fhir:gender", "gender"),
			},
		},
	}

	tr := NewSQLTranslator()
	result, err := tr.Translate(query, []*model.DataBinding{patientBinding()}, SparkSQL)
	require.NoError(t, err)
	assert.Equal(t, SparkSQL, result.Dialect)

	expected := "SELECT t1.`patient_name` AS `name`, t1.`gender` AS `gender`\n" +
		"FROM `hls_catalog`.`clinical`.`patients` t1"
	assert.Equal(t, expected, result.SQL)
}

func TestSimpleSelectPostgreSQL(t *testing.T) {
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
			},
		},
	}

	tr := NewSQLTranslator()
	result, err := tr.Translate(query, []*model.DataBinding{patientBinding()}, PostgreSQL)
	require.NoError(t, err)

	expected := "SELECT t1.\"patient_name\" AS \"name\"\n" +
		"FROM \"clinical\".\"patients\" t1"
	assert.Equal(t, expected, result.SQL)
}

func TestJoinViaRelationship(t *testing.T) {
	// Patient JOIN Encounter via patient_id FK
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
			{Name: "date"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
				typeTriple("e", "fhir:Encounter"),
				propTriple("e", "fhir:date", "date"),
			},
		},
	}

	tr := NewSQLTranslator()
	result, err := tr.Translate(query, []*model.DataBinding{patientBinding(), encounterBinding()}, SparkSQL)
	require.NoError(t, err)

	expected := "SELECT t1.`patient_name` AS `name`, t2.`encounter_date` AS `date`\n" +
		"FROM `hls_catalog`.`clinical`.`patients` t1\n" +
		"INNER JOIN `hls_catalog`.`clinical`.`encounters` t2 ON t2.`patient_id` = t1.`patient_id`"
	assert.Equal(t, expected, result.SQL)
}

func TestFilterWhereClause(t *testing.T) {
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
				propTriple("p", "fhir:gender", "gender"),
			},
			Filters: []parser.Expression{
				parser.CompareExpr{
					Op:    "=",
					Left:  parser.VarExpr{Name: "gender"},
					Right: parser.LiteralExpr{Value: "female"},
				},
			},
		},
	}

	tr := NewSQLTranslator()
	result, err := tr.Translate(query, []*model.DataBinding{patientBinding()}, SparkSQL)
	require.NoError(t, err)

	expected := "SELECT t1.`patient_name` AS `name`\n" +
		"FROM `hls_catalog`.`clinical`.`patients` t1\n" +
		"WHERE (t1.`gender` = 'female')"
	assert.Equal(t, expected, result.SQL)
}

func TestOptionalLeftJoin(t *testing.T) {
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
			{Name: "date"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
			},
			Optionals: []*parser.GroupGraphPattern{
				{
					Patterns: []parser.Pattern{
						typeTriple("e", "fhir:Encounter"),
						propTriple("e", "fhir:date", "date"),
					},
				},
			},
		},
	}

	tr := NewSQLTranslator()
	result, err := tr.Translate(query, []*model.DataBinding{patientBinding(), encounterBinding()}, SparkSQL)
	require.NoError(t, err)

	expected := "SELECT t1.`patient_name` AS `name`, t2.`encounter_date` AS `date`\n" +
		"FROM `hls_catalog`.`clinical`.`patients` t1\n" +
		"LEFT OUTER JOIN `hls_catalog`.`clinical`.`encounters` t2 ON t2.`patient_id` = t1.`patient_id`"
	assert.Equal(t, expected, result.SQL)
}

func TestOrderByAndLimit(t *testing.T) {
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
			{Name: "birthDate"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
				propTriple("p", "fhir:birthDate", "birthDate"),
			},
		},
		OrderBy: []parser.OrderCondition{
			{Expr: parser.VarExpr{Name: "birthDate"}, Ascending: false},
		},
		Limit:  10,
		Offset: 5,
	}

	tr := NewSQLTranslator()
	result, err := tr.Translate(query, []*model.DataBinding{patientBinding()}, SparkSQL)
	require.NoError(t, err)

	expected := "SELECT t1.`patient_name` AS `name`, t1.`birth_date` AS `birthDate`\n" +
		"FROM `hls_catalog`.`clinical`.`patients` t1\n" +
		"ORDER BY t1.`birth_date` DESC\n" +
		"LIMIT 10\n" +
		"OFFSET 5"
	assert.Equal(t, expected, result.SQL)
}

func TestHealthcareThreeWayJoin(t *testing.T) {
	// Patient -> Encounter -> Diagnosis (healthcare example)
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
			{Name: "date"},
			{Name: "code"},
			{Name: "desc"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
				typeTriple("e", "fhir:Encounter"),
				propTriple("e", "fhir:date", "date"),
				typeTriple("d", "fhir:Diagnosis"),
				propTriple("d", "fhir:code", "code"),
				propTriple("d", "fhir:description", "desc"),
			},
		},
		OrderBy: []parser.OrderCondition{
			{Expr: parser.VarExpr{Name: "name"}, Ascending: true},
			{Expr: parser.VarExpr{Name: "date"}, Ascending: false},
		},
		Limit: 100,
	}

	tr := NewSQLTranslator()
	bindings := []*model.DataBinding{patientBinding(), encounterBinding(), diagnosisBinding()}

	// Test SparkSQL dialect
	result, err := tr.Translate(query, bindings, SparkSQL)
	require.NoError(t, err)

	expected := "SELECT t1.`patient_name` AS `name`, t2.`encounter_date` AS `date`, " +
		"t3.`icd_code` AS `code`, t3.`description` AS `desc`\n" +
		"FROM `hls_catalog`.`clinical`.`patients` t1\n" +
		"INNER JOIN `hls_catalog`.`clinical`.`encounters` t2 ON t2.`patient_id` = t1.`patient_id`\n" +
		"INNER JOIN `hls_catalog`.`clinical`.`diagnoses` t3 ON t3.`encounter_id` = t2.`encounter_id`\n" +
		"ORDER BY t1.`patient_name` ASC, t2.`encounter_date` DESC\n" +
		"LIMIT 100"
	assert.Equal(t, expected, result.SQL)

	// Test PostgreSQL dialect for the same query
	resultPG, err := tr.Translate(query, bindings, PostgreSQL)
	require.NoError(t, err)

	expectedPG := "SELECT t1.\"patient_name\" AS \"name\", t2.\"encounter_date\" AS \"date\", " +
		"t3.\"icd_code\" AS \"code\", t3.\"description\" AS \"desc\"\n" +
		"FROM \"clinical\".\"patients\" t1\n" +
		"INNER JOIN \"clinical\".\"encounters\" t2 ON t2.\"patient_id\" = t1.\"patient_id\"\n" +
		"INNER JOIN \"clinical\".\"diagnoses\" t3 ON t3.\"encounter_id\" = t2.\"encounter_id\"\n" +
		"ORDER BY t1.\"patient_name\" ASC, t2.\"encounter_date\" DESC\n" +
		"LIMIT 100"
	assert.Equal(t, expectedPG, resultPG.SQL)
}

func TestUnboundVariableError(t *testing.T) {
	// SELECT ?unknown - variable never bound in WHERE clause
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "unknown"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:Patient"),
				propTriple("p", "fhir:name", "name"),
			},
		},
	}

	tr := NewSQLTranslator()
	_, err := tr.Translate(query, []*model.DataBinding{patientBinding()}, SparkSQL)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not bound")
}

func TestMissingBindingError(t *testing.T) {
	query := &parser.Query{
		Type:     parser.SelectQuery,
		Prefixes: []parser.Prefix{fhirPrefix},
		Variables: []parser.Variable{
			{Name: "name"},
		},
		Where: &parser.GroupGraphPattern{
			Patterns: []parser.Pattern{
				typeTriple("p", "fhir:NoSuchEntity"),
			},
		},
	}

	tr := NewSQLTranslator()
	_, err := tr.Translate(query, []*model.DataBinding{patientBinding()}, SparkSQL)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no data binding found")
}
