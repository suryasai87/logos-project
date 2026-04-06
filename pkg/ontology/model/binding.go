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

// RefreshPolicy controls how a data binding is kept in sync.
type RefreshPolicy struct {
	Schedule string `json:"schedule,omitempty" yaml:"schedule,omitempty"` // cron expression
	Mode     string `json:"mode" yaml:"mode"`                           // "full" or "incremental"
}

// Validate checks that the refresh policy is well-formed.
func (rp *RefreshPolicy) Validate() error {
	if rp.Mode != "full" && rp.Mode != "incremental" {
		return fmt.Errorf("refresh policy mode must be \"full\" or \"incremental\", got %q", rp.Mode)
	}
	return nil
}

// ColumnMapping maps an ontology property to a physical table column.
type ColumnMapping struct {
	PropertyID string `json:"property_id" yaml:"property_id"`
	ColumnName string `json:"column_name" yaml:"column_name"`
	Expression string `json:"expression,omitempty" yaml:"expression,omitempty"` // optional transform
}

// Validate checks that the column mapping is well-formed.
func (cm *ColumnMapping) Validate() error {
	if cm.PropertyID == "" {
		return fmt.Errorf("column mapping property_id is required")
	}
	if cm.ColumnName == "" {
		return fmt.Errorf("column mapping column_name is required")
	}
	return nil
}

// DataBinding links an entity type to a physical data source.
type DataBinding struct {
	ID             string          `json:"id" yaml:"id"`
	EntityTypeID   string          `json:"entity_type_id" yaml:"entity_type_id"`
	CatalogName    string          `json:"catalog_name" yaml:"catalog_name"`
	SchemaName     string          `json:"schema_name" yaml:"schema_name"`
	TableName      string          `json:"table_name" yaml:"table_name"`
	ColumnMappings []ColumnMapping `json:"column_mappings" yaml:"column_mappings"`
	FilterExpr     string          `json:"filter_expr,omitempty" yaml:"filter_expr,omitempty"`
	RefreshPolicy  RefreshPolicy   `json:"refresh_policy" yaml:"refresh_policy"`
}

// Validate checks that the data binding is well-formed.
func (db *DataBinding) Validate() error {
	if db.ID == "" {
		return fmt.Errorf("data binding id is required")
	}
	if db.EntityTypeID == "" {
		return fmt.Errorf("data binding entity_type_id is required")
	}
	if db.CatalogName == "" {
		return fmt.Errorf("data binding catalog_name is required")
	}
	if db.SchemaName == "" {
		return fmt.Errorf("data binding schema_name is required")
	}
	if db.TableName == "" {
		return fmt.Errorf("data binding table_name is required")
	}
	if len(db.ColumnMappings) == 0 {
		return fmt.Errorf("data binding must have at least one column mapping")
	}
	for i := range db.ColumnMappings {
		if err := db.ColumnMappings[i].Validate(); err != nil {
			return fmt.Errorf("data binding %q column_mapping[%d]: %w", db.ID, i, err)
		}
	}
	if err := db.RefreshPolicy.Validate(); err != nil {
		return fmt.Errorf("data binding %q refresh_policy: %w", db.ID, err)
	}
	return nil
}
