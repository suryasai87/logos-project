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

// Package translator converts parsed SPARQL queries into dialect-specific SQL
// using ontology data bindings to resolve entity types and property mappings.
package translator

import (
	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/sparql/parser"
)

// Dialect identifies the target SQL dialect for code generation.
type Dialect string

const (
	// SparkSQL targets Apache Spark SQL with backtick-quoted identifiers
	// and catalog.schema.table naming.
	SparkSQL Dialect = "SparkSQL"

	// PostgreSQL targets PostgreSQL with double-quote-quoted identifiers
	// and schema.table naming.
	PostgreSQL Dialect = "PostgreSQL"

	// ANSISQL targets standard ANSI SQL with double-quote-quoted identifiers.
	ANSISQL Dialect = "ANSISQL"
)

// SQLResult holds the translated SQL statement and associated metadata.
type SQLResult struct {
	// SQL is the generated SQL statement ready for execution.
	SQL string `json:"sql"`

	// Parameters are positional bind-parameter values (for parameterized queries).
	Parameters []interface{} `json:"parameters,omitempty"`

	// Dialect records which SQL dialect was used for generation.
	Dialect Dialect `json:"dialect"`

	// Explain is a human-readable explanation of the translation decisions.
	Explain string `json:"explain,omitempty"`
}

// Translator converts a parsed SPARQL query into a SQL statement.
type Translator interface {
	// Translate converts a SPARQL query to SQL using the provided data bindings
	// to resolve entity types and property-to-column mappings. The dialect
	// controls identifier quoting and table reference formatting.
	Translate(query *parser.Query, bindings []*model.DataBinding, dialect Dialect) (*SQLResult, error)
}
