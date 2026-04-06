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

package hipaa

import (
	"testing"
	"time"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// compliantOntology returns an ontology where all PHI properties are properly
// tagged as Sensitive, an audit rule exists, no wildcards are used, and
// break-glass is documented.
func compliantOntology() *model.Ontology {
	return &model.Ontology{
		ID:        "onto-hipaa-1",
		Name:      "Healthcare Compliant",
		Namespace: "urn:logos:healthcare",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		CreatedBy: "admin",
		EntityTypes: []model.EntityType{
			{
				ID:       "et-patient",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{ID: "p-ssn", Name: "ssn", DataType: model.DataTypeString, Sensitive: true},
					{ID: "p-mrn", Name: "mrn", DataType: model.DataTypeString, Sensitive: true},
					{ID: "p-name", Name: "patient_name", DataType: model.DataTypeString, Sensitive: true},
					{ID: "p-dob", Name: "dob", DataType: model.DataTypeDate, Sensitive: true},
					{ID: "p-zip", Name: "zip_code", DataType: model.DataTypeString, Sensitive: true},
					{ID: "p-internal", Name: "record_version", DataType: model.DataTypeInt},
				},
			},
		},
		Rules: []model.Rule{
			{
				ID:        "rule-audit",
				Name:      "phi-access-audit",
				Condition: "?e a :Patient . ?e :phi_level 'High'",
				Action:    model.RuleAction{Type: model.RuleActionAlert},
				Enabled:   true,
			},
		},
		Metadata: map[string]string{
			"break_glass": "Contact security team at ext 5555 for emergency PHI access",
		},
	}
}

func secureBindings() []model.DataBinding {
	return []model.DataBinding{
		{
			ID:           "db-1",
			EntityTypeID: "et-patient",
			CatalogName:  "hls_secure_catalog",
			SchemaName:   "protected",
			TableName:    "patients",
			ColumnMappings: []model.ColumnMapping{
				{PropertyID: "p-ssn", ColumnName: "ssn_encrypted"},
				{PropertyID: "p-mrn", ColumnName: "mrn_val"},
			},
			RefreshPolicy: model.RefreshPolicy{Mode: "full"},
		},
	}
}

func insecureBindings() []model.DataBinding {
	return []model.DataBinding{
		{
			ID:           "db-2",
			EntityTypeID: "et-patient",
			CatalogName:  "raw_landing",
			SchemaName:   "staging",
			TableName:    "patient_dump",
			ColumnMappings: []model.ColumnMapping{
				{PropertyID: "p-ssn", ColumnName: "ssn_plain"},
				{PropertyID: "p-mrn", ColumnName: "mrn_plain"},
			},
			RefreshPolicy: model.RefreshPolicy{Mode: "full"},
		},
	}
}

// ---------------------------------------------------------------------------
// Test: properly tagged PHI passes all checks
// ---------------------------------------------------------------------------

func TestCompliantOntologyPasses(t *testing.T) {
	onto := compliantOntology()
	checker := NewChecker(secureBindings())
	report := checker.Check(onto)

	if report.Standard != "HIPAA" {
		t.Fatalf("expected standard HIPAA, got %q", report.Standard)
	}
	if !report.Compliant {
		t.Fatalf("expected compliant=true for properly tagged ontology; findings:")
	}
	if report.Score != 100 {
		// There may be warnings (break-glass) which don't count as fails
		// but score should still be 100 if everything passes.
		for _, f := range report.Findings {
			if f.Status == StatusFail {
				t.Errorf("unexpected Fail finding: %s - %s", f.Rule, f.Description)
			}
		}
	}
	if report.Timestamp.IsZero() {
		t.Fatal("expected non-zero timestamp")
	}
}

// ---------------------------------------------------------------------------
// Test: missing PHI Sensitive tags detected
// ---------------------------------------------------------------------------

func TestMissingSensitiveTagsDetected(t *testing.T) {
	onto := compliantOntology()
	// Remove Sensitive flag from SSN and MRN.
	onto.EntityTypes[0].Properties[0].Sensitive = false // ssn
	onto.EntityTypes[0].Properties[1].Sensitive = false // mrn

	checker := NewChecker(nil)
	report := checker.Check(onto)

	if report.Compliant {
		t.Fatal("expected compliant=false when PHI properties lack Sensitive flag")
	}

	failCount := 0
	for _, f := range report.Findings {
		if f.Status == StatusFail && f.Rule == "HIPAA-164.312(a)(1)" {
			failCount++
		}
	}
	if failCount < 2 {
		t.Fatalf("expected at least 2 Sensitive-flag failures (ssn + mrn), got %d", failCount)
	}
}

// ---------------------------------------------------------------------------
// Test: PHI in unprotected binding flagged
// ---------------------------------------------------------------------------

func TestPHIInUnprotectedBindingFlagged(t *testing.T) {
	onto := compliantOntology()
	checker := NewChecker(insecureBindings())
	report := checker.Check(onto)

	encryptionFails := 0
	for _, f := range report.Findings {
		if f.Status == StatusFail && f.Rule == "HIPAA-164.312(a)(2)(iv)" {
			encryptionFails++
		}
	}
	if encryptionFails < 2 {
		t.Fatalf("expected at least 2 encryption failures for insecure bindings, got %d", encryptionFails)
	}
}

// ---------------------------------------------------------------------------
// Test: score calculation
// ---------------------------------------------------------------------------

func TestScoreCalculation(t *testing.T) {
	tests := []struct {
		name     string
		findings []Finding
		want     int
	}{
		{"no findings", nil, 100},
		{"all pass", []Finding{
			{Status: StatusPass}, {Status: StatusPass},
		}, 100},
		{"all fail", []Finding{
			{Status: StatusFail}, {Status: StatusFail},
		}, 0},
		{"half pass", []Finding{
			{Status: StatusPass}, {Status: StatusFail},
		}, 50},
		{"one pass two fail", []Finding{
			{Status: StatusPass}, {Status: StatusFail}, {Status: StatusFail},
		}, 33},
		{"warnings count as non-pass", []Finding{
			{Status: StatusPass}, {Status: StatusWarning},
		}, 50},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := calculateScore(tc.findings)
			if got != tc.want {
				t.Errorf("calculateScore() = %d, want %d", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Test: PHI detection patterns
// ---------------------------------------------------------------------------

func TestDetectPHI(t *testing.T) {
	props := []model.Property{
		{ID: "1", Name: "ssn", DataType: model.DataTypeString},
		{ID: "2", Name: "patient_name", DataType: model.DataTypeString},
		{ID: "3", Name: "zip_code", DataType: model.DataTypeString},
		{ID: "4", Name: "record_version", DataType: model.DataTypeInt},
		{ID: "5", Name: "medical_record_number", DataType: model.DataTypeString, Description: "The MRN"},
	}

	findings := DetectPHI(props)

	// ssn -> Critical, patient_name -> Medium, zip_code -> Low, medical_record_number -> Critical
	// record_version should not match anything.
	foundProps := make(map[string]bool)
	for _, f := range findings {
		foundProps[f.PropertyName] = true
	}

	if !foundProps["ssn"] {
		t.Error("expected ssn to be detected as PHI")
	}
	if !foundProps["patient_name"] {
		t.Error("expected patient_name to be detected as PHI")
	}
	if !foundProps["zip_code"] {
		t.Error("expected zip_code to be detected as PHI")
	}
	if !foundProps["medical_record_number"] {
		t.Error("expected medical_record_number to be detected as PHI")
	}
	if foundProps["record_version"] {
		t.Error("record_version should not be detected as PHI")
	}
}

// ---------------------------------------------------------------------------
// Test: audit rule missing
// ---------------------------------------------------------------------------

func TestMissingAuditRuleFails(t *testing.T) {
	onto := compliantOntology()
	onto.Rules = nil // remove all rules

	checker := NewChecker(nil)
	report := checker.Check(onto)

	found := false
	for _, f := range report.Findings {
		if f.Rule == "HIPAA-164.312(b)" && f.Status == StatusFail {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected audit control failure when no rules are defined")
	}
}

// ---------------------------------------------------------------------------
// Test: wildcard in rule condition
// ---------------------------------------------------------------------------

func TestWildcardRuleConditionFails(t *testing.T) {
	onto := compliantOntology()
	onto.Rules = append(onto.Rules, model.Rule{
		ID:        "rule-bad",
		Name:      "broad-access",
		Condition: "SELECT * FROM :Patient",
		Action:    model.RuleAction{Type: model.RuleActionValidate},
		Enabled:   true,
	})

	checker := NewChecker(nil)
	report := checker.Check(onto)

	found := false
	for _, f := range report.Findings {
		if f.Rule == "HIPAA-164.502(b)" && f.Status == StatusFail {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected minimum-necessary failure for wildcard rule condition")
	}
}
