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

package validator

import (
	"context"
	"testing"
	"time"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/ontology/reasoner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validHealthcareOntology returns a well-formed healthcare ontology that should
// pass all validation phases without errors.
func validHealthcareOntology() *model.Ontology {
	return &model.Ontology{
		ID:        "onto-healthcare-001",
		Name:      "Healthcare",
		Namespace: "urn:logos:healthcare",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		CreatedBy: "test",
		EntityTypes: []model.EntityType{
			{
				ID:       "et-patient",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{
						ID:        "prop-mrn",
						Name:      "medical_record_number",
						DataType:  model.DataTypeString,
						Required:  true,
						Sensitive: true,
					},
					{
						ID:        "prop-dob",
						Name:      "date_of_birth",
						DataType:  model.DataTypeDate,
						Required:  true,
						Sensitive: true,
					},
					{
						ID:       "prop-status",
						Name:     "status",
						DataType: model.DataTypeString,
						Required: true,
					},
				},
			},
			{
				ID:       "et-encounter",
				Name:     "Encounter",
				PHILevel: model.PHIMedium,
				Properties: []model.Property{
					{
						ID:       "prop-enc-id",
						Name:     "encounter_id",
						DataType: model.DataTypeString,
						Required: true,
					},
					{
						ID:        "prop-diagnosis",
						Name:      "diagnosis_code",
						DataType:  model.DataTypeString,
						Required:  true,
						Sensitive: true,
					},
				},
			},
		},
		RelTypes: []model.RelationshipType{
			{
				ID:           "rel-has-encounter",
				Name:         "has_encounter",
				SourceType:   "Patient",
				TargetType:   "Encounter",
				Cardinality:  model.OneToMany,
			},
		},
	}
}

func TestValidHealthcareOntologyPasses(t *testing.T) {
	v := NewValidator(
		WithCompliance("hipaa"),
	)

	report, err := v.ValidateOntology(context.Background(), validHealthcareOntology())
	require.NoError(t, err)

	// Structural: no errors expected (all PHI fields are marked sensitive).
	for _, iss := range report.Structural {
		assert.NotEqual(t, SeverityError, iss.Severity,
			"unexpected structural error: %s at %s", iss.Message, iss.Path)
	}

	// Consistency: no issues expected.
	assert.Empty(t, report.Consistency, "expected no consistency issues")

	// Overall score should be high (at least 70).
	assert.GreaterOrEqual(t, report.Overall, 70,
		"expected overall score >= 70, got %d", report.Overall)

	// Timestamp should be recent.
	assert.WithinDuration(t, time.Now(), report.Timestamp, 5*time.Second)
}

func TestMissingRequiredFieldsCaught(t *testing.T) {
	onto := &model.Ontology{
		// Missing ID, Name, Namespace.
		Version: model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
	}

	v := NewValidator()
	report, err := v.ValidateOntology(context.Background(), onto)
	require.NoError(t, err)

	// Should have structural issues for id, name, namespace.
	paths := make(map[string]bool)
	for _, iss := range report.Structural {
		if iss.Severity == SeverityError {
			paths[iss.Path] = true
		}
	}
	assert.True(t, paths["id"], "expected error for missing id")
	assert.True(t, paths["name"], "expected error for missing name")
	assert.True(t, paths["namespace"], "expected error for missing namespace")
}

func TestPHIFieldsWithoutSensitiveFlagCaught(t *testing.T) {
	onto := &model.Ontology{
		ID:        "onto-phi-test",
		Name:      "PHITest",
		Namespace: "urn:logos:phi-test",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:       "et-patient",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{
						ID:        "prop-ssn",
						Name:      "ssn",
						DataType:  model.DataTypeString,
						Sensitive: false, // Should be flagged!
					},
					{
						ID:        "prop-dob",
						Name:      "date_of_birth",
						DataType:  model.DataTypeDate,
						Sensitive: false, // Should be flagged!
					},
					{
						ID:       "prop-code",
						Name:     "status_code",
						DataType: model.DataTypeString,
						// Not PHI — should NOT be flagged.
					},
				},
			},
		},
	}

	// Default mode: warnings.
	v := NewValidator()
	report, err := v.ValidateOntology(context.Background(), onto)
	require.NoError(t, err)

	var phiWarnings []Issue
	for _, iss := range report.Structural {
		if iss.Severity == SeverityWarning && containsKeyword(iss.Message, "sensitive") {
			phiWarnings = append(phiWarnings, iss)
		}
	}
	assert.GreaterOrEqual(t, len(phiWarnings), 2,
		"expected at least 2 PHI warnings, got %d", len(phiWarnings))

	// Strict mode: promoted to errors.
	vs := NewValidator(WithStrictMode(true))
	reportStrict, err := vs.ValidateOntology(context.Background(), onto)
	require.NoError(t, err)

	var phiErrors []Issue
	for _, iss := range reportStrict.Structural {
		if iss.Severity == SeverityError && containsKeyword(iss.Message, "sensitive") {
			phiErrors = append(phiErrors, iss)
		}
	}
	assert.GreaterOrEqual(t, len(phiErrors), 2,
		"expected at least 2 PHI errors in strict mode, got %d", len(phiErrors))
}

func TestCycleInInheritanceDetected(t *testing.T) {
	onto := &model.Ontology{
		ID:        "onto-cycle",
		Name:      "CycleTest",
		Namespace: "urn:logos:cycle-test",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:         "et-a",
				Name:       "A",
				SuperTypes: []string{"B"},
				PHILevel:   model.PHINone,
				Properties: []model.Property{
					{ID: "prop-a1", Name: "a_field", DataType: model.DataTypeString},
				},
			},
			{
				ID:         "et-b",
				Name:       "B",
				SuperTypes: []string{"A"}, // Cycle: A -> B -> A
				PHILevel:   model.PHINone,
				Properties: []model.Property{
					{ID: "prop-b1", Name: "b_field", DataType: model.DataTypeString},
				},
			},
		},
	}

	v := NewValidator()
	report, err := v.ValidateOntology(context.Background(), onto)
	require.NoError(t, err)

	// Should detect cycle in consistency issues.
	var cycleFound bool
	for _, iss := range report.Consistency {
		if iss.Type == "CycleDetected" {
			cycleFound = true
			assert.Equal(t, reasoner.SeverityCritical, iss.Severity)
		}
	}
	assert.True(t, cycleFound, "expected CycleDetected consistency issue")

	// Score should be significantly reduced.
	assert.Less(t, report.Overall, 100,
		"expected overall score < 100 with cycle, got %d", report.Overall)
}

func TestOverallScoreCalculation(t *testing.T) {
	// A perfect ontology with no issues should score 100.
	onto := validHealthcareOntology()

	v := NewValidator() // No compliance standards — all phases clean.
	report, err := v.ValidateOntology(context.Background(), onto)
	require.NoError(t, err)

	assert.Equal(t, 100, report.Overall,
		"perfect ontology should score 100, got %d", report.Overall)

	// An ontology with structural errors should score lower.
	brokenOnto := &model.Ontology{
		ID:        "onto-broken",
		Name:      "Broken",
		Namespace: "urn:logos:broken",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				// Missing ID — triggers structural error.
				Name:     "BadEntity",
				PHILevel: model.PHINone,
				Properties: []model.Property{
					{ID: "prop-1", Name: "field", DataType: model.DataTypeString},
				},
			},
		},
	}
	report2, err := v.ValidateOntology(context.Background(), brokenOnto)
	require.NoError(t, err)

	assert.Less(t, report2.Overall, 100,
		"broken ontology should score less than 100, got %d", report2.Overall)
}

func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately.

	v := NewValidator(WithCompliance("hipaa", "gdpr", "soc2"))
	_, err := v.ValidateOntology(ctx, validHealthcareOntology())
	assert.Error(t, err, "expected error from cancelled context")
}

func TestNewValidatorDefaults(t *testing.T) {
	v := NewValidator()
	assert.NotNil(t, v.reasoner, "default reasoner should be set")
	assert.Empty(t, v.shaclShapes, "no shapes by default")
	assert.Empty(t, v.standards, "no standards by default")
	assert.False(t, v.strictMode, "strict mode off by default")
}
