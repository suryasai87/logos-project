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

// Cardinality describes the multiplicity of a relationship.
type Cardinality string

const (
	OneToOne   Cardinality = "OneToOne"
	OneToMany  Cardinality = "OneToMany"
	ManyToOne  Cardinality = "ManyToOne"
	ManyToMany Cardinality = "ManyToMany"
)

// validCardinalities is the set of recognized cardinality values.
var validCardinalities = map[Cardinality]bool{
	OneToOne:   true,
	OneToMany:  true,
	ManyToOne:  true,
	ManyToMany: true,
}

// RelationshipType defines a directed edge type between two entity types.
type RelationshipType struct {
	ID          string     `json:"id" yaml:"id"`
	Name        string     `json:"name" yaml:"name"`
	Description string     `json:"description,omitempty" yaml:"description,omitempty"`
	SourceType  string     `json:"source_type" yaml:"source_type"`
	TargetType  string     `json:"target_type" yaml:"target_type"`
	Cardinality Cardinality `json:"cardinality" yaml:"cardinality"`
	Inverse     string     `json:"inverse,omitempty" yaml:"inverse,omitempty"`
	Properties  []Property `json:"properties,omitempty" yaml:"properties,omitempty"`
	Traversable bool       `json:"traversable" yaml:"traversable"`
}

// Validate checks that the relationship type is well-formed.
func (r *RelationshipType) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("relationship type id is required")
	}
	if r.Name == "" {
		return fmt.Errorf("relationship type name is required")
	}
	if r.SourceType == "" {
		return fmt.Errorf("relationship type %q source_type is required", r.Name)
	}
	if r.TargetType == "" {
		return fmt.Errorf("relationship type %q target_type is required", r.Name)
	}
	if !validCardinalities[r.Cardinality] {
		return fmt.Errorf("relationship type %q has invalid cardinality %q", r.Name, r.Cardinality)
	}
	for i := range r.Properties {
		if err := r.Properties[i].Validate(); err != nil {
			return fmt.Errorf("relationship type %q property[%d]: %w", r.Name, i, err)
		}
	}
	return nil
}
