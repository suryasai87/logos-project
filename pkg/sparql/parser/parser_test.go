// Copyright 2024 The LOGOS Authors
//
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

package parser

import (
	"testing"
)

func TestSimpleSelect(t *testing.T) {
	query := `SELECT ?s ?p ?o WHERE { ?s ?p ?o }`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Type != SelectQuery {
		t.Errorf("expected SelectQuery, got %v", q.Type)
	}
	if len(q.Variables) != 3 {
		t.Errorf("expected 3 variables, got %d", len(q.Variables))
	}
	if q.Variables[0].Name != "s" {
		t.Errorf("expected variable 's', got %q", q.Variables[0].Name)
	}
	if q.Where == nil {
		t.Fatal("expected WHERE clause")
	}
	if len(q.Where.Patterns) != 1 {
		t.Errorf("expected 1 triple pattern, got %d", len(q.Where.Patterns))
	}
	tp, ok := q.Where.Patterns[0].(TriplePattern)
	if !ok {
		t.Fatal("expected TriplePattern")
	}
	if tp.Subject.Type != NodeVariable || tp.Subject.Value != "s" {
		t.Errorf("unexpected subject: %+v", tp.Subject)
	}
}

func TestSelectWithFilter(t *testing.T) {
	query := `SELECT ?name WHERE { ?x <http://example.org/name> ?name . FILTER (?name != "") }`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Where.Filters) != 1 {
		t.Fatalf("expected 1 filter, got %d", len(q.Where.Filters))
	}
	cmp, ok := q.Where.Filters[0].(CompareExpr)
	if !ok {
		t.Fatalf("expected CompareExpr, got %T", q.Where.Filters[0])
	}
	if cmp.Op != "!=" {
		t.Errorf("expected != operator, got %s", cmp.Op)
	}
}

func TestSelectWithOptional(t *testing.T) {
	query := `SELECT ?s ?label WHERE {
		?s a <http://example.org/Thing> .
		OPTIONAL { ?s <http://example.org/label> ?label }
	}`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Where.Optionals) != 1 {
		t.Fatalf("expected 1 optional, got %d", len(q.Where.Optionals))
	}
	opt := q.Where.Optionals[0]
	if len(opt.Patterns) != 1 {
		t.Errorf("expected 1 pattern in OPTIONAL, got %d", len(opt.Patterns))
	}
}

func TestUnionQuery(t *testing.T) {
	query := `SELECT ?s WHERE {
		{ ?s a <http://example.org/Cat> }
		UNION
		{ ?s a <http://example.org/Dog> }
	}`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Where.Unions) != 2 {
		t.Fatalf("expected 2 union branches, got %d", len(q.Where.Unions))
	}
}

func TestGroupByHaving(t *testing.T) {
	query := `SELECT ?type WHERE {
		?s a ?type
	} GROUP BY ?type HAVING (COUNT(?s) > 10)`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.GroupBy) != 1 {
		t.Fatalf("expected 1 GROUP BY expression, got %d", len(q.GroupBy))
	}
	gv, ok := q.GroupBy[0].(VarExpr)
	if !ok {
		t.Fatalf("expected VarExpr in GROUP BY, got %T", q.GroupBy[0])
	}
	if gv.Name != "type" {
		t.Errorf("expected GROUP BY ?type, got ?%s", gv.Name)
	}
	if len(q.Having) != 1 {
		t.Fatalf("expected 1 HAVING expression, got %d", len(q.Having))
	}
}

func TestOrderByLimitOffset(t *testing.T) {
	query := `SELECT ?name WHERE { ?s <http://example.org/name> ?name } ORDER BY ?name LIMIT 10 OFFSET 20`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.OrderBy) != 1 {
		t.Fatalf("expected 1 ORDER BY condition, got %d", len(q.OrderBy))
	}
	if !q.OrderBy[0].Ascending {
		t.Error("expected ascending order")
	}
	ov, ok := q.OrderBy[0].Expr.(VarExpr)
	if !ok {
		t.Fatalf("expected VarExpr in ORDER BY, got %T", q.OrderBy[0].Expr)
	}
	if ov.Name != "name" {
		t.Errorf("expected ORDER BY ?name, got ?%s", ov.Name)
	}
	if q.Limit != 10 {
		t.Errorf("expected LIMIT 10, got %d", q.Limit)
	}
	if q.Offset != 20 {
		t.Errorf("expected OFFSET 20, got %d", q.Offset)
	}
}

func TestPrefixedIRIs(t *testing.T) {
	query := `PREFIX foaf: <http://xmlns.com/foaf/0.1/>
SELECT ?name WHERE { ?person foaf:name ?name }`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Prefixes) != 1 {
		t.Fatalf("expected 1 prefix, got %d", len(q.Prefixes))
	}
	if q.Prefixes[0].Name != "foaf" {
		t.Errorf("expected prefix 'foaf', got %q", q.Prefixes[0].Name)
	}
	if q.Prefixes[0].IRI != "http://xmlns.com/foaf/0.1/" {
		t.Errorf("unexpected prefix IRI: %q", q.Prefixes[0].IRI)
	}
	// Check that the prefixed name was expanded
	tp := q.Where.Patterns[0].(TriplePattern)
	if tp.Predicate.Value != "http://xmlns.com/foaf/0.1/name" {
		t.Errorf("expected expanded IRI, got %q", tp.Predicate.Value)
	}
}

func TestMultipleTriplePatterns(t *testing.T) {
	query := `SELECT ?name ?age WHERE {
		?person <http://example.org/name> ?name .
		?person <http://example.org/age> ?age .
	}`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Where.Patterns) != 2 {
		t.Errorf("expected 2 triple patterns, got %d", len(q.Where.Patterns))
	}
}

func TestSemicolonSyntax(t *testing.T) {
	query := `PREFIX logos: <http://logos-project.org/ontology#>
SELECT ?patient ?name WHERE {
	?patient a logos:Patient ;
	         logos:fullName ?name .
}`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Where.Patterns) != 2 {
		t.Errorf("expected 2 triple patterns from semicolon syntax, got %d", len(q.Where.Patterns))
	}
	tp1 := q.Where.Patterns[0].(TriplePattern)
	tp2 := q.Where.Patterns[1].(TriplePattern)
	if tp1.Subject.Value != tp2.Subject.Value {
		t.Errorf("expected same subject for both triples, got %q and %q", tp1.Subject.Value, tp2.Subject.Value)
	}
}

func TestSampleQuery(t *testing.T) {
	query := `PREFIX logos: <http://logos-project.org/ontology#>
SELECT ?patient ?name WHERE {
  ?patient a logos:Patient ;
           logos:fullName ?name .
  FILTER (?name != "")
} ORDER BY ?name LIMIT 100`

	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Check query type
	if q.Type != SelectQuery {
		t.Errorf("expected SelectQuery, got %v", q.Type)
	}

	// Check prefixes
	if len(q.Prefixes) != 1 {
		t.Fatalf("expected 1 prefix, got %d", len(q.Prefixes))
	}
	if q.Prefixes[0].Name != "logos" {
		t.Errorf("expected prefix 'logos', got %q", q.Prefixes[0].Name)
	}
	if q.Prefixes[0].IRI != "http://logos-project.org/ontology#" {
		t.Errorf("unexpected prefix IRI: %q", q.Prefixes[0].IRI)
	}

	// Check variables
	if len(q.Variables) != 2 {
		t.Fatalf("expected 2 variables, got %d", len(q.Variables))
	}
	if q.Variables[0].Name != "patient" || q.Variables[1].Name != "name" {
		t.Errorf("expected ?patient ?name, got ?%s ?%s", q.Variables[0].Name, q.Variables[1].Name)
	}

	// Check triple patterns (semicolon expands to 2 triples)
	if len(q.Where.Patterns) != 2 {
		t.Fatalf("expected 2 triple patterns, got %d", len(q.Where.Patterns))
	}

	tp1 := q.Where.Patterns[0].(TriplePattern)
	if tp1.Subject.Value != "patient" || tp1.Subject.Type != NodeVariable {
		t.Errorf("unexpected subject: %+v", tp1.Subject)
	}
	if tp1.Predicate.Value != "http://www.w3.org/1999/02/22-rdf-syntax-ns#type" {
		t.Errorf("expected rdf:type predicate, got %q", tp1.Predicate.Value)
	}
	if tp1.Object.Value != "http://logos-project.org/ontology#Patient" {
		t.Errorf("expected logos:Patient object, got %q", tp1.Object.Value)
	}

	tp2 := q.Where.Patterns[1].(TriplePattern)
	if tp2.Subject.Value != "patient" {
		t.Errorf("expected same subject ?patient, got %q", tp2.Subject.Value)
	}
	if tp2.Predicate.Value != "http://logos-project.org/ontology#fullName" {
		t.Errorf("expected logos:fullName predicate, got %q", tp2.Predicate.Value)
	}

	// Check filter
	if len(q.Where.Filters) != 1 {
		t.Fatalf("expected 1 filter, got %d", len(q.Where.Filters))
	}
	cmp, ok := q.Where.Filters[0].(CompareExpr)
	if !ok {
		t.Fatalf("expected CompareExpr, got %T", q.Where.Filters[0])
	}
	if cmp.Op != "!=" {
		t.Errorf("expected != operator, got %s", cmp.Op)
	}

	// Check ORDER BY
	if len(q.OrderBy) != 1 {
		t.Fatalf("expected 1 ORDER BY, got %d", len(q.OrderBy))
	}
	if !q.OrderBy[0].Ascending {
		t.Error("expected ascending order")
	}

	// Check LIMIT
	if q.Limit != 100 {
		t.Errorf("expected LIMIT 100, got %d", q.Limit)
	}
}

func TestDescOrder(t *testing.T) {
	query := `SELECT ?name WHERE { ?s <http://example.org/name> ?name } ORDER BY DESC(?name)`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.OrderBy) != 1 {
		t.Fatalf("expected 1 ORDER BY, got %d", len(q.OrderBy))
	}
	if q.OrderBy[0].Ascending {
		t.Error("expected descending order")
	}
}

func TestAskQuery(t *testing.T) {
	query := `ASK WHERE { ?s ?p ?o }`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q.Type != AskQuery {
		t.Errorf("expected AskQuery, got %v", q.Type)
	}
}

func TestWildcardSelect(t *testing.T) {
	query := `SELECT * WHERE { ?s ?p ?o }`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Variables) != 1 || !q.Variables[0].IsWildcard {
		t.Error("expected wildcard variable")
	}
}

// Error cases

func TestErrorMissingWhereBrace(t *testing.T) {
	query := `SELECT ?s WHERE ?s ?p ?o }`
	_, err := Parse(query)
	if err == nil {
		t.Fatal("expected error for missing opening brace")
	}
}

func TestErrorMissingClosingBrace(t *testing.T) {
	query := `SELECT ?s WHERE { ?s ?p ?o`
	_, err := Parse(query)
	if err == nil {
		t.Fatal("expected error for missing closing brace")
	}
}

func TestErrorNoQueryForm(t *testing.T) {
	query := `?s ?p ?o`
	_, err := Parse(query)
	if err == nil {
		t.Fatal("expected error for missing query form")
	}
}

func TestErrorEmptySelect(t *testing.T) {
	query := `SELECT WHERE { ?s ?p ?o }`
	_, err := Parse(query)
	if err == nil {
		t.Fatal("expected error for empty SELECT variable list")
	}
}

func TestFilterNotExists(t *testing.T) {
	query := `SELECT ?s WHERE {
		?s a <http://example.org/Thing> .
		FILTER NOT EXISTS { ?s <http://example.org/deleted> ?any }
	}`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Where.Filters) != 1 {
		t.Fatalf("expected 1 filter, got %d", len(q.Where.Filters))
	}
	exists, ok := q.Where.Filters[0].(ExistsExpr)
	if !ok {
		t.Fatalf("expected ExistsExpr, got %T", q.Where.Filters[0])
	}
	if !exists.Not {
		t.Error("expected NOT EXISTS")
	}
}

func TestMultiplePrefixes(t *testing.T) {
	query := `PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>
PREFIX foaf: <http://xmlns.com/foaf/0.1/>
SELECT ?name WHERE { ?person rdf:type foaf:Person . ?person foaf:name ?name }`
	q, err := Parse(query)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.Prefixes) != 2 {
		t.Errorf("expected 2 prefixes, got %d", len(q.Prefixes))
	}
}
