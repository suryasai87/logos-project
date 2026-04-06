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

// Package r2rml provides types and utilities for R2RML (RDB to RDF Mapping Language)
// mappings. It supports parsing R2RML mapping documents from JSON/YAML and
// auto-generating mappings from LOGOS DataBindings and Ontology definitions.
package r2rml

import (
	"fmt"
	"strings"
)

// TermType specifies how an RDF term is generated from a database value.
type TermType string

const (
	// IRI indicates the term is an Internationalized Resource Identifier.
	IRI TermType = "rr:IRI"
	// Literal indicates the term is an RDF literal value.
	Literal TermType = "rr:Literal"
	// BlankNode indicates the term is an anonymous blank node.
	BlankNode TermType = "rr:BlankNode"
)

// validTermTypes is the set of recognized term type values.
var validTermTypes = map[TermType]bool{
	IRI:       true,
	Literal:   true,
	BlankNode: true,
}

// Mapping is the top-level container for an R2RML mapping document.
// It holds one or more TriplesMap definitions that describe how relational
// data is mapped to RDF triples.
type Mapping struct {
	TriplesMaps []TriplesMap `json:"triples_maps" yaml:"triples_maps"`
}

// Validate checks that the mapping and all of its triples maps are well-formed.
func (m *Mapping) Validate() error {
	if len(m.TriplesMaps) == 0 {
		return fmt.Errorf("mapping must contain at least one triples map")
	}
	seen := make(map[string]bool)
	for i := range m.TriplesMaps {
		if err := m.TriplesMaps[i].Validate(); err != nil {
			return fmt.Errorf("triples_map[%d]: %w", i, err)
		}
		if seen[m.TriplesMaps[i].ID] {
			return fmt.Errorf("duplicate triples map id %q", m.TriplesMaps[i].ID)
		}
		seen[m.TriplesMaps[i].ID] = true
	}
	return nil
}

// TriplesMap defines a mapping from a logical table (physical table or SQL query)
// to a set of RDF triples. Each row in the logical table produces one subject
// and zero or more predicate-object pairs.
type TriplesMap struct {
	ID                  string               `json:"id" yaml:"id"`
	LogicalTable        LogicalTable         `json:"logical_table" yaml:"logical_table"`
	SubjectMap          SubjectMap           `json:"subject_map" yaml:"subject_map"`
	PredicateObjectMaps []PredicateObjectMap `json:"predicate_object_maps" yaml:"predicate_object_maps"`
}

// Validate checks that the triples map is well-formed.
func (tm *TriplesMap) Validate() error {
	if tm.ID == "" {
		return fmt.Errorf("triples map id is required")
	}
	if err := tm.LogicalTable.Validate(); err != nil {
		return fmt.Errorf("triples map %q logical_table: %w", tm.ID, err)
	}
	if err := tm.SubjectMap.Validate(); err != nil {
		return fmt.Errorf("triples map %q subject_map: %w", tm.ID, err)
	}
	for i := range tm.PredicateObjectMaps {
		if err := tm.PredicateObjectMaps[i].Validate(); err != nil {
			return fmt.Errorf("triples map %q predicate_object_map[%d]: %w", tm.ID, i, err)
		}
	}
	return nil
}

// LogicalTable identifies the source of relational data. Exactly one of
// TableName or SQLQuery must be set.
type LogicalTable struct {
	TableName string `json:"table_name,omitempty" yaml:"table_name,omitempty"`
	SQLQuery  string `json:"sql_query,omitempty" yaml:"sql_query,omitempty"`
}

// Validate checks that exactly one of TableName or SQLQuery is set.
func (lt *LogicalTable) Validate() error {
	hasTable := lt.TableName != ""
	hasQuery := lt.SQLQuery != ""
	if !hasTable && !hasQuery {
		return fmt.Errorf("logical table must specify either table_name or sql_query")
	}
	if hasTable && hasQuery {
		return fmt.Errorf("logical table must specify only one of table_name or sql_query, not both")
	}
	return nil
}

// SubjectMap defines how the subject IRI (or blank node) is generated for
// each row of the logical table.
type SubjectMap struct {
	Template string   `json:"template" yaml:"template"`
	Class    string   `json:"class,omitempty" yaml:"class,omitempty"`
	TermType TermType `json:"term_type,omitempty" yaml:"term_type,omitempty"`
}

// Validate checks that the subject map is well-formed.
func (sm *SubjectMap) Validate() error {
	if sm.Template == "" {
		return fmt.Errorf("subject map template is required")
	}
	if sm.TermType != "" && !validTermTypes[sm.TermType] {
		return fmt.Errorf("subject map has invalid term type %q", sm.TermType)
	}
	return nil
}

// PredicateObjectMap pairs one or more predicate maps with one or more object
// maps, defining the predicate-object portion of the generated triples.
type PredicateObjectMap struct {
	PredicateMaps []PredicateMap `json:"predicate_maps" yaml:"predicate_maps"`
	ObjectMaps    []ObjectMap    `json:"object_maps" yaml:"object_maps"`
}

// Validate checks that the predicate-object map is well-formed.
func (pom *PredicateObjectMap) Validate() error {
	if len(pom.PredicateMaps) == 0 {
		return fmt.Errorf("predicate_object_map must have at least one predicate map")
	}
	if len(pom.ObjectMaps) == 0 {
		return fmt.Errorf("predicate_object_map must have at least one object map")
	}
	for i := range pom.PredicateMaps {
		if err := pom.PredicateMaps[i].Validate(); err != nil {
			return fmt.Errorf("predicate_map[%d]: %w", i, err)
		}
	}
	for i := range pom.ObjectMaps {
		if err := pom.ObjectMaps[i].Validate(); err != nil {
			return fmt.Errorf("object_map[%d]: %w", i, err)
		}
	}
	return nil
}

// PredicateMap specifies the predicate IRI for a predicate-object pair.
type PredicateMap struct {
	Constant string `json:"constant" yaml:"constant"`
}

// Validate checks that the predicate map is well-formed.
func (pm *PredicateMap) Validate() error {
	if pm.Constant == "" {
		return fmt.Errorf("predicate map constant is required")
	}
	return nil
}

// ObjectMap defines how the object of a triple is generated. Exactly one of
// Column, Template, or ParentTriplesMap should be set. If ParentTriplesMap is
// set, JoinCondition specifies how to join the current logical table to the
// parent triples map's logical table.
type ObjectMap struct {
	Column           string         `json:"column,omitempty" yaml:"column,omitempty"`
	Template         string         `json:"template,omitempty" yaml:"template,omitempty"`
	DataType         string         `json:"data_type,omitempty" yaml:"data_type,omitempty"`
	Language         string         `json:"language,omitempty" yaml:"language,omitempty"`
	TermType         TermType       `json:"term_type,omitempty" yaml:"term_type,omitempty"`
	ParentTriplesMap string         `json:"parent_triples_map,omitempty" yaml:"parent_triples_map,omitempty"`
	JoinCondition    *JoinCondition `json:"join_condition,omitempty" yaml:"join_condition,omitempty"`
}

// Validate checks that the object map is well-formed.
func (om *ObjectMap) Validate() error {
	hasColumn := om.Column != ""
	hasTemplate := om.Template != ""
	hasParent := om.ParentTriplesMap != ""
	count := 0
	if hasColumn {
		count++
	}
	if hasTemplate {
		count++
	}
	if hasParent {
		count++
	}
	if count == 0 {
		return fmt.Errorf("object map must specify one of column, template, or parent_triples_map")
	}
	if count > 1 {
		return fmt.Errorf("object map must specify only one of column, template, or parent_triples_map")
	}
	if hasParent && om.JoinCondition == nil {
		return fmt.Errorf("object map with parent_triples_map requires a join_condition")
	}
	if !hasParent && om.JoinCondition != nil {
		return fmt.Errorf("object map join_condition is only valid with parent_triples_map")
	}
	if om.TermType != "" && !validTermTypes[om.TermType] {
		return fmt.Errorf("object map has invalid term type %q", om.TermType)
	}
	return nil
}

// JoinCondition specifies the join columns between a child triples map's
// logical table and a parent triples map's logical table.
type JoinCondition struct {
	Child  string `json:"child" yaml:"child"`
	Parent string `json:"parent" yaml:"parent"`
}

// Validate checks that the join condition is well-formed.
func (jc *JoinCondition) Validate() error {
	if jc.Child == "" {
		return fmt.Errorf("join condition child column is required")
	}
	if jc.Parent == "" {
		return fmt.Errorf("join condition parent column is required")
	}
	return nil
}

// ExpandTemplate replaces column references in an R2RML URI template with
// the provided column values. Column references are written as {column_name}.
// For example, "http://example.org/patient/{patient_id}" with values
// {"patient_id": "123"} produces "http://example.org/patient/123".
func ExpandTemplate(template string, values map[string]string) string {
	result := template
	for col, val := range values {
		result = strings.ReplaceAll(result, "{"+col+"}", val)
	}
	return result
}
