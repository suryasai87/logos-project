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

package bench

import (
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/sparql/parser"
	"github.com/logos-project/logos/pkg/sparql/translator"
)

// sampleSPARQLQueries returns SPARQL queries of increasing complexity for
// benchmark use.
var sampleSPARQLQueries = []struct {
	name  string
	query string
}{
	{
		name:  "simple_select",
		query: "SELECT ?s ?p ?o WHERE { ?s ?p ?o }",
	},
	{
		name:  "filtered_select",
		query: "SELECT ?patient ?name WHERE { ?patient <urn:name> ?name . FILTER(?name = \"John\") }",
	},
	{
		name: "multi_pattern",
		query: `SELECT ?patient ?encounter ?date WHERE {
			?patient <urn:hasEncounter> ?encounter .
			?encounter <urn:date> ?date .
			?patient <urn:type> "Patient"
		}`,
	},
	{
		name: "with_limit_offset",
		query: `SELECT ?s ?p ?o WHERE {
			?s ?p ?o .
			?s <urn:type> "Medication"
		} LIMIT 100 OFFSET 20`,
	},
	{
		name: "complex_join",
		query: `PREFIX onto: <urn:ontology:>
SELECT ?patient ?encounter ?medication ?dosage WHERE {
			?patient onto:hasEncounter ?encounter .
			?encounter onto:hasMedication ?medication .
			?medication onto:dosage ?dosage .
			?patient onto:type "Patient"
		} LIMIT 50`,
	},
}

// sampleBindings returns data bindings used for SPARQL-to-SQL translation.
func sampleBindings() []*model.DataBinding {
	return []*model.DataBinding{
		{
			ID:           "bind-patient",
			EntityTypeID: "patient",
			CatalogName:  "healthcare",
			SchemaName:   "clinical",
			TableName:    "patients",
			ColumnMappings: []model.ColumnMapping{
				{PropertyID: "name", ColumnName: "patient_name"},
				{PropertyID: "mrn", ColumnName: "medical_record_number"},
			},
			RefreshPolicy: model.RefreshPolicy{Mode: "full"},
		},
		{
			ID:           "bind-encounter",
			EntityTypeID: "encounter",
			CatalogName:  "healthcare",
			SchemaName:   "clinical",
			TableName:    "encounters",
			ColumnMappings: []model.ColumnMapping{
				{PropertyID: "enc_id", ColumnName: "encounter_id"},
				{PropertyID: "date", ColumnName: "encounter_date"},
			},
			RefreshPolicy: model.RefreshPolicy{Mode: "incremental"},
		},
	}
}

func BenchmarkParseSPARQL(b *testing.B) {
	for _, tc := range sampleSPARQLQueries {
		b.Run(tc.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, err := parser.Parse(tc.query)
				if err != nil {
					b.Skipf("parser does not support query %q: %v", tc.name, err)
				}
			}
		})
	}
}

func BenchmarkTranslateSPARQL(b *testing.B) {
	bindings := sampleBindings()
	trans := translator.NewSQLTranslator()

	for _, tc := range sampleSPARQLQueries {
		b.Run(tc.name, func(b *testing.B) {
			// Pre-parse once to see if the parser supports this query.
			ast, parseErr := parser.Parse(tc.query)
			if parseErr != nil {
				b.Skipf("parser does not support query %q: %v", tc.name, parseErr)
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ast, _ = parser.Parse(tc.query)
				_, err := trans.Translate(ast, bindings, translator.SparkSQL)
				if err != nil {
					b.Skipf("translator does not support query %q: %v", tc.name, err)
				}
			}
		})
	}
}
