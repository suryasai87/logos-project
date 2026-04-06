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

package shacl

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// intPtr is a helper to create *int values for tests.
func intPtr(n int) *int {
	return &n
}

// testOntology returns a well-formed ontology for testing.
func testOntology() *model.Ontology {
	return &model.Ontology{
		ID:        "test-ontology",
		Name:      "TestOntology",
		Namespace: "http://example.org/test",
		EntityTypes: []model.EntityType{
			{
				ID:   "patient",
				Name: "Patient",
				Properties: []model.Property{
					{ID: "name", Name: "name", DataType: model.DataTypeString, Required: true},
					{ID: "age", Name: "age", DataType: model.DataTypeInt, Required: true},
					{ID: "email", Name: "email", DataType: model.DataTypeString, Required: false},
					{ID: "active", Name: "active", DataType: model.DataTypeBool, Required: false},
				},
				PHILevel: model.PHINone,
			},
			{
				ID:   "doctor",
				Name: "Doctor",
				Properties: []model.Property{
					{ID: "name", Name: "name", DataType: model.DataTypeString, Required: true},
					{ID: "specialty", Name: "specialty", DataType: model.DataTypeString, Required: true},
				},
				PHILevel: model.PHINone,
			},
		},
	}
}

func TestValidOntologyPassesAllShapes(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "PatientShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				{Path: "name", MinCount: intPtr(1), DataType: "String"},
				{Path: "age", MinCount: intPtr(1), DataType: "Int"},
			},
		},
		{
			ID:          "DoctorShape",
			TargetClass: "Doctor",
			Properties: []PropertyShape{
				{Path: "name", MinCount: intPtr(1), DataType: "String"},
				{Path: "specialty", MinCount: intPtr(1), DataType: "String"},
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if !report.Conforms {
		t.Errorf("expected ontology to conform, got %d violations:", len(report.Results))
		for _, r := range report.Results {
			t.Errorf("  - [%s] %s: %s", r.Severity, r.FocusNode, r.Message)
		}
	}
}

func TestMissingRequiredPropertyDetected(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "PatientShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				{Path: "name", MinCount: intPtr(1)},
				{Path: "social_security_number", MinCount: intPtr(1)}, // does not exist
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for missing required property")
	}
	if len(report.Results) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(report.Results))
	}
	r := report.Results[0]
	if r.Path != "social_security_number" {
		t.Errorf("expected path 'social_security_number', got %q", r.Path)
	}
	if !strings.Contains(r.Message, "required property") {
		t.Errorf("expected message about required property, got %q", r.Message)
	}
}

func TestWrongDatatypeDetected(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "PatientShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				{Path: "age", DataType: "String"}, // age is Int, not String
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for wrong datatype")
	}
	if len(report.Results) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(report.Results))
	}
	r := report.Results[0]
	if r.Path != "age" {
		t.Errorf("expected path 'age', got %q", r.Path)
	}
	if !strings.Contains(r.Message, "datatype") {
		t.Errorf("expected message about datatype, got %q", r.Message)
	}
}

func TestPatternViolationDetected(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "PatientShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				{Path: "email", Pattern: "^[A-Z]"}, // "email" starts with lowercase
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for pattern violation")
	}
	if len(report.Results) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(report.Results))
	}
	r := report.Results[0]
	if r.Path != "email" {
		t.Errorf("expected path 'email', got %q", r.Path)
	}
	if !strings.Contains(r.Message, "pattern") {
		t.Errorf("expected message about pattern, got %q", r.Message)
	}
}

func TestCardinalityViolationDetected(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "PatientShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				// maxCount=0 means the property should not exist, but it does.
				{Path: "active", MaxCount: intPtr(0)},
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for cardinality violation")
	}
	if len(report.Results) != 1 {
		t.Fatalf("expected 1 violation, got %d", len(report.Results))
	}
	r := report.Results[0]
	if r.Path != "active" {
		t.Errorf("expected path 'active', got %q", r.Path)
	}
	if !strings.Contains(r.Message, "cardinality") {
		t.Errorf("expected message about cardinality, got %q", r.Message)
	}
}

func TestClosedShapeWithExtraProperties(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "PatientShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				{Path: "name", MinCount: intPtr(1)},
				{Path: "age", MinCount: intPtr(1)},
				// "email" and "active" are NOT declared -> violations.
			},
			Constraints: []NodeConstraint{
				{Type: ConstraintClosed, Value: "true"},
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for closed shape with extra properties")
	}
	// Patient has 4 props, shape allows 2 -> 2 violations.
	if len(report.Results) != 2 {
		t.Fatalf("expected 2 violations, got %d", len(report.Results))
	}

	extraProps := make(map[string]bool)
	for _, r := range report.Results {
		extraProps[r.Path] = true
		if !strings.Contains(r.Message, "not allowed in closed shape") {
			t.Errorf("expected closed shape message, got %q", r.Message)
		}
	}
	if !extraProps["email"] {
		t.Error("expected 'email' to be flagged as extra property")
	}
	if !extraProps["active"] {
		t.Error("expected 'active' to be flagged as extra property")
	}
}

func TestDeactivatedShapeSkipped(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "DeactivatedShape",
			TargetClass: "Patient",
			Deactivated: true,
			Properties: []PropertyShape{
				{Path: "nonexistent", MinCount: intPtr(1)},
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if !report.Conforms {
		t.Error("expected deactivated shape to be skipped")
	}
}

func TestParseShapes(t *testing.T) {
	input := map[string]interface{}{
		"shapes": []map[string]interface{}{
			{
				"id":           "TestShape",
				"target_class": "Patient",
				"properties": []map[string]interface{}{
					{"path": "name", "min_count": 1, "datatype": "String"},
				},
			},
		},
	}
	data, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("failed to marshal test input: %v", err)
	}

	shapes, err := ParseShapes(data)
	if err != nil {
		t.Fatalf("ParseShapes failed: %v", err)
	}
	if len(shapes) != 1 {
		t.Fatalf("expected 1 shape, got %d", len(shapes))
	}
	if shapes[0].ID != "TestShape" {
		t.Errorf("expected shape ID 'TestShape', got %q", shapes[0].ID)
	}
	if shapes[0].TargetClass != "Patient" {
		t.Errorf("expected target class 'Patient', got %q", shapes[0].TargetClass)
	}
	if len(shapes[0].Properties) != 1 {
		t.Fatalf("expected 1 property, got %d", len(shapes[0].Properties))
	}
	if shapes[0].Properties[0].Path != "name" {
		t.Errorf("expected property path 'name', got %q", shapes[0].Properties[0].Path)
	}
}

func TestParseShapesErrors(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{"empty input", ""},
		{"invalid json", "{not json"},
		{"no shapes", `{"shapes": []}`},
		{"missing id", `{"shapes": [{"target_class": "X"}]}`},
		{"missing target_class", `{"shapes": [{"id": "S1"}]}`},
		{"missing property path", `{"shapes": [{"id": "S1", "target_class": "X", "properties": [{"datatype": "String"}]}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseShapes([]byte(tt.input))
			if err == nil {
				t.Errorf("expected error for %q, got nil", tt.name)
			}
		})
	}
}

func TestMinLengthMaxLength(t *testing.T) {
	ont := testOntology()

	// "age" has name length 3. Test minLength=5 should fail.
	shapes := []Shape{
		{
			ID:          "LengthShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				{Path: "age", MinLength: intPtr(5)},
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for minLength violation")
	}
	if !strings.Contains(report.Results[0].Message, "minLength") {
		t.Errorf("expected minLength message, got %q", report.Results[0].Message)
	}

	// "email" has name length 5. Test maxLength=3 should fail.
	shapes2 := []Shape{
		{
			ID:          "LengthShape2",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				{Path: "email", MaxLength: intPtr(3)},
			},
		},
	}

	report2 := v.Validate(shapes2, ont)
	if report2.Conforms {
		t.Fatal("expected validation to fail for maxLength violation")
	}
	if !strings.Contains(report2.Results[0].Message, "maxLength") {
		t.Errorf("expected maxLength message, got %q", report2.Results[0].Message)
	}
}

func TestInConstraint(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "InShape",
			TargetClass: "Patient",
			Properties: []PropertyShape{
				// age is Int, but In only allows String and Bool.
				{Path: "age", In: []string{"String", "Bool"}},
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for sh:in violation")
	}
	if !strings.Contains(report.Results[0].Message, "sh:in") {
		t.Errorf("expected sh:in message, got %q", report.Results[0].Message)
	}
}

func TestClassConstraintMissingTarget(t *testing.T) {
	ont := testOntology()
	shapes := []Shape{
		{
			ID:          "MissingClassShape",
			TargetClass: "NonExistentEntity",
			Constraints: []NodeConstraint{
				{Type: ConstraintClass, Value: "NonExistentEntity"},
			},
		},
	}

	v := NewValidator()
	report := v.Validate(shapes, ont)

	if report.Conforms {
		t.Fatal("expected validation to fail for missing target class")
	}
	if !strings.Contains(report.Results[0].Message, "not found in ontology") {
		t.Errorf("expected 'not found' message, got %q", report.Results[0].Message)
	}
}
