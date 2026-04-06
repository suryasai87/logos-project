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

package model

import "fmt"

// DataType enumerates the supported property data types.
type DataType string

const (
	DataTypeString   DataType = "String"
	DataTypeInt      DataType = "Int"
	DataTypeFloat    DataType = "Float"
	DataTypeBool     DataType = "Bool"
	DataTypeDate     DataType = "Date"
	DataTypeDateTime DataType = "DateTime"
	DataTypeBinary   DataType = "Binary"
	DataTypeJSON     DataType = "JSON"
	DataTypeURI      DataType = "URI"
)

// validDataTypes is the set of recognized data types.
var validDataTypes = map[DataType]bool{
	DataTypeString:   true,
	DataTypeInt:      true,
	DataTypeFloat:    true,
	DataTypeBool:     true,
	DataTypeDate:     true,
	DataTypeDateTime: true,
	DataTypeBinary:   true,
	DataTypeJSON:     true,
	DataTypeURI:      true,
}

// PHILevel indicates the sensitivity level of protected health information.
type PHILevel string

const (
	PHINone       PHILevel = "None"
	PHILow        PHILevel = "Low"
	PHIMedium     PHILevel = "Medium"
	PHIHigh       PHILevel = "High"
	PHIRestricted PHILevel = "Restricted"
)

// validPHILevels is the set of recognized PHI levels.
var validPHILevels = map[PHILevel]bool{
	PHINone:       true,
	PHILow:        true,
	PHIMedium:     true,
	PHIHigh:       true,
	PHIRestricted: true,
}

// Property describes a single field on an entity type.
type Property struct {
	ID          string       `json:"id" yaml:"id"`
	Name        string       `json:"name" yaml:"name"`
	DataType    DataType     `json:"data_type" yaml:"data_type"`
	Required    bool         `json:"required" yaml:"required"`
	Unique      bool         `json:"unique" yaml:"unique"`
	Indexed     bool         `json:"indexed" yaml:"indexed"`
	Sensitive   bool         `json:"sensitive" yaml:"sensitive"`
	Description string       `json:"description,omitempty" yaml:"description,omitempty"`
	Constraints []Constraint `json:"constraints,omitempty" yaml:"constraints,omitempty"`
	DefaultExpr string       `json:"default_expr,omitempty" yaml:"default_expr,omitempty"`
}

// Validate checks that the property is well-formed.
func (p *Property) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("property id is required")
	}
	if p.Name == "" {
		return fmt.Errorf("property name is required")
	}
	if !validDataTypes[p.DataType] {
		return fmt.Errorf("property %q has invalid data type %q", p.Name, p.DataType)
	}
	for i := range p.Constraints {
		if err := p.Constraints[i].Validate(); err != nil {
			return fmt.Errorf("property %q constraint[%d]: %w", p.Name, i, err)
		}
	}
	return nil
}

// EntityType defines a class of entities within the ontology.
type EntityType struct {
	ID          string       `json:"id" yaml:"id"`
	Name        string       `json:"name" yaml:"name"`
	Description string       `json:"description,omitempty" yaml:"description,omitempty"`
	Namespace   string       `json:"namespace,omitempty" yaml:"namespace,omitempty"`
	SuperTypes  []string     `json:"super_types,omitempty" yaml:"super_types,omitempty"`
	Properties  []Property   `json:"properties" yaml:"properties"`
	Constraints []Constraint `json:"constraints,omitempty" yaml:"constraints,omitempty"`
	Tags        []string     `json:"tags,omitempty" yaml:"tags,omitempty"`
	PHILevel    PHILevel     `json:"phi_level" yaml:"phi_level"`
}

// Validate checks that the entity type is well-formed.
func (e *EntityType) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("entity type id is required")
	}
	if e.Name == "" {
		return fmt.Errorf("entity type name is required")
	}
	if e.PHILevel != "" && !validPHILevels[e.PHILevel] {
		return fmt.Errorf("entity type %q has invalid PHI level %q", e.Name, e.PHILevel)
	}
	for i := range e.Properties {
		if err := e.Properties[i].Validate(); err != nil {
			return fmt.Errorf("entity type %q property[%d]: %w", e.Name, i, err)
		}
	}
	for i := range e.Constraints {
		if err := e.Constraints[i].Validate(); err != nil {
			return fmt.Errorf("entity type %q constraint[%d]: %w", e.Name, i, err)
		}
	}
	return nil
}
