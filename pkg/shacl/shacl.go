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

// Package shacl implements SHACL (Shapes Constraint Language) validation
// for LOGOS ontologies. It validates ontology entity types and their
// properties against declarative shape definitions.
package shacl

// NodeConstraintType enumerates the kinds of node-level constraints.
type NodeConstraintType string

const (
	// ConstraintClass requires the node to be an instance of a specific class.
	ConstraintClass NodeConstraintType = "Class"
	// ConstraintDatatype requires the node value to have a specific datatype.
	ConstraintDatatype NodeConstraintType = "Datatype"
	// ConstraintNodeKind restricts the node kind (IRI, Literal, etc.).
	ConstraintNodeKind NodeConstraintType = "NodeKind"
	// ConstraintClosed requires that no properties exist beyond those declared.
	ConstraintClosed NodeConstraintType = "Closed"
)

// SeverityLevel indicates the severity of a SHACL validation result.
type SeverityLevel string

const (
	SeverityViolation SeverityLevel = "Violation"
	SeverityWarning   SeverityLevel = "Warning"
	SeverityInfo      SeverityLevel = "Info"
)

// Shape defines a SHACL node shape that targets a class in the ontology
// and declares constraints on its structure.
type Shape struct {
	ID          string           `json:"id" yaml:"id"`
	TargetClass string           `json:"target_class" yaml:"target_class"`
	Properties  []PropertyShape  `json:"properties,omitempty" yaml:"properties,omitempty"`
	Constraints []NodeConstraint `json:"constraints,omitempty" yaml:"constraints,omitempty"`
	Severity    SeverityLevel    `json:"severity,omitempty" yaml:"severity,omitempty"`
	Message     string           `json:"message,omitempty" yaml:"message,omitempty"`
	Deactivated bool             `json:"deactivated,omitempty" yaml:"deactivated,omitempty"`
}

// PropertyShape defines constraints on a single property within a shape.
type PropertyShape struct {
	Path      string   `json:"path" yaml:"path"`
	MinCount  *int     `json:"min_count,omitempty" yaml:"min_count,omitempty"`
	MaxCount  *int     `json:"max_count,omitempty" yaml:"max_count,omitempty"`
	DataType  string   `json:"datatype,omitempty" yaml:"datatype,omitempty"`
	Pattern   string   `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	MinLength *int     `json:"min_length,omitempty" yaml:"min_length,omitempty"`
	MaxLength *int     `json:"max_length,omitempty" yaml:"max_length,omitempty"`
	In        []string `json:"in,omitempty" yaml:"in,omitempty"`
	HasValue  string   `json:"has_value,omitempty" yaml:"has_value,omitempty"`
	NodeShape string   `json:"node_shape,omitempty" yaml:"node_shape,omitempty"`
}

// NodeConstraint defines a constraint applied at the node (entity type) level.
type NodeConstraint struct {
	Type  NodeConstraintType `json:"type" yaml:"type"`
	Value string             `json:"value" yaml:"value"`
}

// ValidationReport is the output of SHACL validation, following the
// SHACL Validation Report structure (sh:ValidationReport).
type ValidationReport struct {
	Conforms bool               `json:"conforms" yaml:"conforms"`
	Results  []ValidationResult `json:"results,omitempty" yaml:"results,omitempty"`
}

// ValidationResult represents a single constraint violation found during
// validation (sh:ValidationResult).
type ValidationResult struct {
	FocusNode   string        `json:"focus_node" yaml:"focus_node"`
	Path        string        `json:"path,omitempty" yaml:"path,omitempty"`
	Value       string        `json:"value,omitempty" yaml:"value,omitempty"`
	SourceShape string        `json:"source_shape" yaml:"source_shape"`
	Message     string        `json:"message" yaml:"message"`
	Severity    SeverityLevel `json:"severity" yaml:"severity"`
}
