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
	"strings"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func validProperty() Property {
	return Property{
		ID:       "prop-1",
		Name:     "email",
		DataType: DataTypeString,
	}
}

func validConstraint() Constraint {
	return Constraint{
		Type:       ConstraintPattern,
		Expression: "^[a-z]+$",
		Severity:   SeverityError,
	}
}

func validEntityType() EntityType {
	return EntityType{
		ID:         "et-1",
		Name:       "Patient",
		Properties: []Property{validProperty()},
		PHILevel:   PHIHigh,
	}
}

func validRelationshipType() RelationshipType {
	return RelationshipType{
		ID:          "rt-1",
		Name:        "treats",
		SourceType:  "Doctor",
		TargetType:  "Patient",
		Cardinality: OneToMany,
	}
}

func validRuleAction() RuleAction {
	return RuleAction{Type: RuleActionAlert}
}

func validRule() Rule {
	return Rule{
		ID:        "rule-1",
		Name:      "high-phi-alert",
		Condition: "?e a :Patient . ?e :phi_level 'High'",
		Action:    validRuleAction(),
		Enabled:   true,
	}
}

func validColumnMapping() ColumnMapping {
	return ColumnMapping{
		PropertyID: "prop-1",
		ColumnName: "email_address",
	}
}

func validRefreshPolicy() RefreshPolicy {
	return RefreshPolicy{Mode: "full"}
}

func validDataBinding() DataBinding {
	return DataBinding{
		ID:             "db-1",
		EntityTypeID:   "et-1",
		CatalogName:    "hls_catalog",
		SchemaName:     "gold",
		TableName:      "patients",
		ColumnMappings: []ColumnMapping{validColumnMapping()},
		RefreshPolicy:  validRefreshPolicy(),
	}
}

func validOntology() Ontology {
	return Ontology{
		ID:          "onto-1",
		Name:        "Healthcare",
		Namespace:   "urn:logos:healthcare",
		Version:     SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		CreatedBy:   "admin",
		EntityTypes: []EntityType{validEntityType()},
		RelTypes:    []RelationshipType{validRelationshipType()},
		Rules:       []Rule{validRule()},
	}
}

// ---------------------------------------------------------------------------
// SemanticVersion
// ---------------------------------------------------------------------------

func TestSemanticVersion_Validate(t *testing.T) {
	tests := []struct {
		name    string
		v       SemanticVersion
		wantErr string
	}{
		{"valid", SemanticVersion{1, 2, 3}, ""},
		{"zero version", SemanticVersion{0, 0, 0}, ""},
		{"negative major", SemanticVersion{-1, 0, 0}, "non-negative"},
		{"negative minor", SemanticVersion{0, -1, 0}, "non-negative"},
		{"negative patch", SemanticVersion{0, 0, -1}, "non-negative"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.v.Validate()
			assertError(t, err, tc.wantErr)
		})
	}
}

func TestSemanticVersion_String(t *testing.T) {
	v := SemanticVersion{2, 10, 4}
	if s := v.String(); s != "2.10.4" {
		t.Fatalf("expected 2.10.4, got %s", s)
	}
}

// ---------------------------------------------------------------------------
// Constraint
// ---------------------------------------------------------------------------

func TestConstraint_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Constraint)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing type", func(c *Constraint) { c.Type = "" }, "invalid constraint type"},
		{"bad type", func(c *Constraint) { c.Type = "Nope" }, "invalid constraint type"},
		{"missing expression", func(c *Constraint) { c.Expression = "" }, "expression is required"},
		{"bad severity", func(c *Constraint) { c.Severity = "Critical" }, "invalid constraint severity"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := validConstraint()
			if tc.modify != nil {
				tc.modify(&c)
			}
			assertError(t, c.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// Property
// ---------------------------------------------------------------------------

func TestProperty_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Property)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing id", func(p *Property) { p.ID = "" }, "property id is required"},
		{"missing name", func(p *Property) { p.Name = "" }, "property name is required"},
		{"bad data type", func(p *Property) { p.DataType = "Blob" }, "invalid data type"},
		{"invalid nested constraint", func(p *Property) {
			p.Constraints = []Constraint{{Type: "Bad", Expression: "x", Severity: SeverityError}}
		}, "invalid constraint type"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := validProperty()
			if tc.modify != nil {
				tc.modify(&p)
			}
			assertError(t, p.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// EntityType
// ---------------------------------------------------------------------------

func TestEntityType_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*EntityType)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing id", func(e *EntityType) { e.ID = "" }, "entity type id is required"},
		{"missing name", func(e *EntityType) { e.Name = "" }, "entity type name is required"},
		{"bad phi level", func(e *EntityType) { e.PHILevel = "Max" }, "invalid PHI level"},
		{"empty phi level ok", func(e *EntityType) { e.PHILevel = "" }, ""},
		{"invalid property", func(e *EntityType) {
			e.Properties = []Property{{ID: "", Name: "x", DataType: DataTypeString}}
		}, "property id is required"},
		{"invalid entity constraint", func(e *EntityType) {
			e.Constraints = []Constraint{{Type: "", Expression: "x", Severity: SeverityError}}
		}, "invalid constraint type"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := validEntityType()
			if tc.modify != nil {
				tc.modify(&e)
			}
			assertError(t, e.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// RelationshipType
// ---------------------------------------------------------------------------

func TestRelationshipType_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*RelationshipType)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing id", func(r *RelationshipType) { r.ID = "" }, "relationship type id is required"},
		{"missing name", func(r *RelationshipType) { r.Name = "" }, "relationship type name is required"},
		{"missing source", func(r *RelationshipType) { r.SourceType = "" }, "source_type is required"},
		{"missing target", func(r *RelationshipType) { r.TargetType = "" }, "target_type is required"},
		{"bad cardinality", func(r *RelationshipType) { r.Cardinality = "FewToFew" }, "invalid cardinality"},
		{"invalid property", func(r *RelationshipType) {
			r.Properties = []Property{{ID: "p", Name: "", DataType: DataTypeInt}}
		}, "property name is required"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := validRelationshipType()
			if tc.modify != nil {
				tc.modify(&r)
			}
			assertError(t, r.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// RuleAction
// ---------------------------------------------------------------------------

func TestRuleAction_Validate(t *testing.T) {
	tests := []struct {
		name    string
		action  RuleAction
		wantErr string
	}{
		{"valid alert", RuleAction{Type: RuleActionAlert}, ""},
		{"valid transform", RuleAction{Type: RuleActionTransform}, ""},
		{"valid validate", RuleAction{Type: RuleActionValidate}, ""},
		{"valid notify", RuleAction{Type: RuleActionNotify}, ""},
		{"bad type", RuleAction{Type: "Delete"}, "invalid rule action type"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertError(t, tc.action.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// Rule
// ---------------------------------------------------------------------------

func TestRule_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Rule)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing id", func(r *Rule) { r.ID = "" }, "rule id is required"},
		{"missing name", func(r *Rule) { r.Name = "" }, "rule name is required"},
		{"missing condition", func(r *Rule) { r.Condition = "" }, "condition is required"},
		{"bad action", func(r *Rule) { r.Action.Type = "Explode" }, "invalid rule action type"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := validRule()
			if tc.modify != nil {
				tc.modify(&r)
			}
			assertError(t, r.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// ColumnMapping
// ---------------------------------------------------------------------------

func TestColumnMapping_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*ColumnMapping)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing property_id", func(cm *ColumnMapping) { cm.PropertyID = "" }, "property_id is required"},
		{"missing column_name", func(cm *ColumnMapping) { cm.ColumnName = "" }, "column_name is required"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cm := validColumnMapping()
			if tc.modify != nil {
				tc.modify(&cm)
			}
			assertError(t, cm.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// RefreshPolicy
// ---------------------------------------------------------------------------

func TestRefreshPolicy_Validate(t *testing.T) {
	tests := []struct {
		name    string
		policy  RefreshPolicy
		wantErr string
	}{
		{"full", RefreshPolicy{Mode: "full"}, ""},
		{"incremental", RefreshPolicy{Mode: "incremental"}, ""},
		{"bad mode", RefreshPolicy{Mode: "streaming"}, "must be \"full\" or \"incremental\""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertError(t, tc.policy.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// DataBinding
// ---------------------------------------------------------------------------

func TestDataBinding_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*DataBinding)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing id", func(db *DataBinding) { db.ID = "" }, "data binding id is required"},
		{"missing entity_type_id", func(db *DataBinding) { db.EntityTypeID = "" }, "entity_type_id is required"},
		{"missing catalog", func(db *DataBinding) { db.CatalogName = "" }, "catalog_name is required"},
		{"missing schema", func(db *DataBinding) { db.SchemaName = "" }, "schema_name is required"},
		{"missing table", func(db *DataBinding) { db.TableName = "" }, "table_name is required"},
		{"no column mappings", func(db *DataBinding) { db.ColumnMappings = nil }, "at least one column mapping"},
		{"bad column mapping", func(db *DataBinding) {
			db.ColumnMappings = []ColumnMapping{{PropertyID: "", ColumnName: "x"}}
		}, "property_id is required"},
		{"bad refresh policy", func(db *DataBinding) {
			db.RefreshPolicy = RefreshPolicy{Mode: "bad"}
		}, "must be \"full\" or \"incremental\""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			db := validDataBinding()
			if tc.modify != nil {
				tc.modify(&db)
			}
			assertError(t, db.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// Ontology
// ---------------------------------------------------------------------------

func TestOntology_Validate(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Ontology)
		wantErr string
	}{
		{"valid", nil, ""},
		{"missing id", func(o *Ontology) { o.ID = "" }, "ontology id is required"},
		{"missing name", func(o *Ontology) { o.Name = "" }, "ontology name is required"},
		{"missing namespace", func(o *Ontology) { o.Namespace = "" }, "ontology namespace is required"},
		{"bad version", func(o *Ontology) { o.Version = SemanticVersion{-1, 0, 0} }, "non-negative"},
		{"bad entity type", func(o *Ontology) {
			o.EntityTypes = []EntityType{{ID: "", Name: "Bad"}}
		}, "entity type id is required"},
		{"bad rel type", func(o *Ontology) {
			o.RelTypes = []RelationshipType{{ID: "", Name: "Bad"}}
		}, "relationship type id is required"},
		{"bad rule", func(o *Ontology) {
			o.Rules = []Rule{{ID: "", Name: "Bad"}}
		}, "rule id is required"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o := validOntology()
			if tc.modify != nil {
				tc.modify(&o)
			}
			assertError(t, o.Validate(), tc.wantErr)
		})
	}
}

// ---------------------------------------------------------------------------
// ValidateAll
// ---------------------------------------------------------------------------

func TestValidateAll(t *testing.T) {
	c := validConstraint()
	p := validProperty()
	if err := ValidateAll(&c, &p); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	bad := Constraint{Type: "Nope", Expression: "x", Severity: SeverityError}
	if err := ValidateAll(&c, &bad); err == nil {
		t.Fatal("expected error for invalid constraint")
	}
}

// ---------------------------------------------------------------------------
// assertion helper
// ---------------------------------------------------------------------------

func assertError(t *testing.T, err error, wantSubstr string) {
	t.Helper()
	if wantSubstr == "" {
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected error containing %q, got nil", wantSubstr)
	}
	if !strings.Contains(err.Error(), wantSubstr) {
		t.Fatalf("expected error containing %q, got: %v", wantSubstr, err)
	}
}
