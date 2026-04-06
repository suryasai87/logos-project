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

import (
	"fmt"
	"time"
)

// SemanticVersion represents a MAJOR.MINOR.PATCH version.
type SemanticVersion struct {
	Major int `json:"major" yaml:"major"`
	Minor int `json:"minor" yaml:"minor"`
	Patch int `json:"patch" yaml:"patch"`
}

// String returns the version in "MAJOR.MINOR.PATCH" format.
func (v SemanticVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// Validate checks that all version components are non-negative.
func (v SemanticVersion) Validate() error {
	if v.Major < 0 || v.Minor < 0 || v.Patch < 0 {
		return fmt.Errorf("version components must be non-negative, got %s", v.String())
	}
	return nil
}

// Ontology is the top-level container for an ontology definition.
type Ontology struct {
	ID          string            `json:"id" yaml:"id"`
	Name        string            `json:"name" yaml:"name"`
	Namespace   string            `json:"namespace" yaml:"namespace"`
	Version     SemanticVersion   `json:"version" yaml:"version"`
	Description string            `json:"description" yaml:"description"`
	CreatedAt   time.Time         `json:"created_at" yaml:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at" yaml:"updated_at"`
	CreatedBy   string            `json:"created_by" yaml:"created_by"`
	EntityTypes []EntityType      `json:"entity_types" yaml:"entity_types"`
	RelTypes    []RelationshipType `json:"rel_types" yaml:"rel_types"`
	Rules       []Rule            `json:"rules" yaml:"rules"`
	Metadata    map[string]string `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

// Validate checks that the ontology and all of its children are well-formed.
func (o *Ontology) Validate() error {
	if o.ID == "" {
		return fmt.Errorf("ontology id is required")
	}
	if o.Name == "" {
		return fmt.Errorf("ontology name is required")
	}
	if o.Namespace == "" {
		return fmt.Errorf("ontology namespace is required")
	}
	if err := o.Version.Validate(); err != nil {
		return fmt.Errorf("ontology version: %w", err)
	}
	for i := range o.EntityTypes {
		if err := o.EntityTypes[i].Validate(); err != nil {
			return fmt.Errorf("entity_type[%d]: %w", i, err)
		}
	}
	for i := range o.RelTypes {
		if err := o.RelTypes[i].Validate(); err != nil {
			return fmt.Errorf("rel_type[%d]: %w", i, err)
		}
	}
	for i := range o.Rules {
		if err := o.Rules[i].Validate(); err != nil {
			return fmt.Errorf("rule[%d]: %w", i, err)
		}
	}
	return nil
}
