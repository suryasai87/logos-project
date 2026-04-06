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

// Package validator provides a high-level validation orchestrator for LOGOS
// ontologies. It combines structural model validation, SHACL shape checking,
// OWL 2 QL consistency reasoning, and regulatory compliance evaluation into
// a single ValidationReport with an overall score.
package validator

import (
	"context"
	"fmt"
	"time"

	"github.com/logos-project/logos/pkg/governance/compliance/gdpr"
	"github.com/logos-project/logos/pkg/governance/compliance/hipaa"
	"github.com/logos-project/logos/pkg/governance/compliance/soc2"
	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/ontology/reasoner"
	"github.com/logos-project/logos/pkg/shacl"
)

// Severity indicates how critical a validation issue is.
type Severity string

const (
	SeverityError   Severity = "Error"
	SeverityWarning Severity = "Warning"
	SeverityInfo    Severity = "Info"
)

// Issue describes a single structural validation finding.
type Issue struct {
	// Path is a dot-path locator such as "entity_types[0].properties[2]".
	Path     string   `json:"path"`
	Message  string   `json:"message"`
	Severity Severity `json:"severity"`
}

// ComplianceReport wraps the result of a single compliance standard check.
type ComplianceReport struct {
	Standard  string `json:"standard"`
	Score     int    `json:"score"`
	Compliant bool   `json:"compliant"`
	// Details contains standard-specific report data. The concrete type
	// depends on the standard (hipaa.ComplianceReport, gdpr.ComplianceReport,
	// soc2.ComplianceReport).
	Details interface{} `json:"details"`
}

// ValidationReport is the aggregate output of a full ontology validation pass.
type ValidationReport struct {
	// Structural issues found by model.Validate() on each type.
	Structural []Issue `json:"structural"`

	// SHACL is the SHACL shape validation report (nil if no shapes configured).
	SHACL *shacl.ValidationReport `json:"shacl,omitempty"`

	// Consistency issues found by the OWL 2 QL reasoner.
	Consistency []reasoner.Issue `json:"consistency"`

	// Compliance maps standard name (e.g. "hipaa") to its report.
	Compliance map[string]*ComplianceReport `json:"compliance,omitempty"`

	// Overall is a 0-100 score summarizing the validation results.
	Overall int `json:"overall"`

	// Timestamp records when the validation was performed.
	Timestamp time.Time `json:"timestamp"`
}

// Validator orchestrates structural, SHACL, consistency, and compliance
// validation of a LOGOS ontology.
type Validator struct {
	reasoner    reasoner.Reasoner
	shaclShapes []shacl.Shape
	standards   []string
	strictMode  bool
}

// NewValidator creates a Validator configured via functional options. If no
// reasoner is supplied, a default OWL2QLReasoner is used.
func NewValidator(opts ...Option) *Validator {
	v := &Validator{}
	for _, opt := range opts {
		opt(v)
	}
	if v.reasoner == nil {
		v.reasoner = reasoner.NewOWL2QLReasoner()
	}
	return v
}

// ValidateOntology runs all configured validation phases against the ontology
// and returns an aggregate ValidationReport.
func (v *Validator) ValidateOntology(ctx context.Context, onto *model.Ontology) (*ValidationReport, error) {
	report := &ValidationReport{
		Timestamp:  time.Now(),
		Compliance: make(map[string]*ComplianceReport),
	}

	// Phase 1: Structural validation via model.Validate().
	report.Structural = v.validateStructural(onto)

	// Phase 2: SHACL shape validation.
	if len(v.shaclShapes) > 0 {
		sv := shacl.NewValidator()
		report.SHACL = sv.Validate(v.shaclShapes, onto)
	}

	// Phase 3: Consistency checking via the reasoner.
	consistencyIssues, err := v.reasoner.CheckConsistency(onto)
	if err != nil {
		return nil, fmt.Errorf("consistency check failed: %w", err)
	}
	report.Consistency = consistencyIssues

	// Phase 4: Compliance checks.
	for _, std := range v.standards {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		cr, err := v.runComplianceCheck(std, onto)
		if err != nil {
			return nil, fmt.Errorf("compliance check %q failed: %w", std, err)
		}
		report.Compliance[std] = cr
	}

	// Compute overall score.
	report.Overall = v.computeScore(report)

	return report, nil
}

// validateStructural runs model.Validate() on the ontology and each child,
// collecting all errors as Issues with dot-path locations.
func (v *Validator) validateStructural(onto *model.Ontology) []Issue {
	var issues []Issue

	// Top-level ontology fields.
	if onto.ID == "" {
		issues = append(issues, Issue{
			Path:     "id",
			Message:  "ontology id is required",
			Severity: SeverityError,
		})
	}
	if onto.Name == "" {
		issues = append(issues, Issue{
			Path:     "name",
			Message:  "ontology name is required",
			Severity: SeverityError,
		})
	}
	if onto.Namespace == "" {
		issues = append(issues, Issue{
			Path:     "namespace",
			Message:  "ontology namespace is required",
			Severity: SeverityError,
		})
	}
	if err := onto.Version.Validate(); err != nil {
		issues = append(issues, Issue{
			Path:     "version",
			Message:  err.Error(),
			Severity: SeverityError,
		})
	}

	// Entity types.
	for i := range onto.EntityTypes {
		et := &onto.EntityTypes[i]
		if err := et.Validate(); err != nil {
			issues = append(issues, Issue{
				Path:     fmt.Sprintf("entity_types[%d]", i),
				Message:  err.Error(),
				Severity: SeverityError,
			})
		}

		// Check PHI-sensitive properties: if a property name suggests PHI
		// content but the sensitive flag is not set, emit a warning.
		for j := range et.Properties {
			prop := &et.Properties[j]
			if isPHISuggestive(prop.Name) && !prop.Sensitive {
				sev := SeverityWarning
				if v.strictMode {
					sev = SeverityError
				}
				issues = append(issues, Issue{
					Path:     fmt.Sprintf("entity_types[%d].properties[%d]", i, j),
					Message:  fmt.Sprintf("property %q appears to contain PHI but is not marked sensitive", prop.Name),
					Severity: sev,
				})
			}
		}
	}

	// Relationship types.
	for i := range onto.RelTypes {
		if err := onto.RelTypes[i].Validate(); err != nil {
			issues = append(issues, Issue{
				Path:     fmt.Sprintf("rel_types[%d]", i),
				Message:  err.Error(),
				Severity: SeverityError,
			})
		}
	}

	// Rules.
	for i := range onto.Rules {
		if err := onto.Rules[i].Validate(); err != nil {
			issues = append(issues, Issue{
				Path:     fmt.Sprintf("rules[%d]", i),
				Message:  err.Error(),
				Severity: SeverityError,
			})
		}
	}

	return issues
}

// isPHISuggestive returns true if a property name matches common PHI patterns.
func isPHISuggestive(name string) bool {
	phiKeywords := []string{
		"ssn", "social_security",
		"mrn", "medical_record",
		"date_of_birth", "dob",
		"patient_name", "first_name", "last_name",
		"phone", "email", "address",
		"diagnosis", "medication",
		"insurance_id",
	}
	lower := toLower(name)
	for _, kw := range phiKeywords {
		if containsKeyword(lower, kw) {
			return true
		}
	}
	return false
}

// toLower converts a string to lowercase for case-insensitive comparison.
func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		result[i] = c
	}
	return string(result)
}

// containsKeyword checks if s contains the keyword as a substring.
func containsKeyword(s, keyword string) bool {
	if len(keyword) > len(s) {
		return false
	}
	for i := 0; i <= len(s)-len(keyword); i++ {
		if s[i:i+len(keyword)] == keyword {
			return true
		}
	}
	return false
}

// runComplianceCheck dispatches to the appropriate compliance checker.
func (v *Validator) runComplianceCheck(standard string, onto *model.Ontology) (*ComplianceReport, error) {
	switch standard {
	case "hipaa":
		checker := hipaa.NewChecker(nil) // no bindings in basic validation
		hr := checker.Check(onto)
		return &ComplianceReport{
			Standard:  hr.Standard,
			Score:     hr.Score,
			Compliant: hr.Compliant,
			Details:   hr,
		}, nil

	case "gdpr":
		checker := gdpr.NewChecker()
		gr := checker.Check(onto)
		return &ComplianceReport{
			Standard:  gr.Standard,
			Score:     gr.Score,
			Compliant: gr.Compliant,
			Details:   gr,
		}, nil

	case "soc2":
		checker := soc2.NewChecker()
		sr := checker.Check(onto)
		return &ComplianceReport{
			Standard:  sr.Standard,
			Score:     sr.Score,
			Compliant: sr.Compliant,
			Details:   sr,
		}, nil

	default:
		return nil, fmt.Errorf("unknown compliance standard: %q", standard)
	}
}

// computeScore calculates the overall 0-100 validation score. The score is
// the weighted average of four components:
//   - Structural (30%): 100 if no errors, reduced by 10 per error
//   - SHACL (20%): 100 if conforms or no shapes, reduced by 10 per result
//   - Consistency (30%): 100 if no issues, reduced by severity weight
//   - Compliance (20%): average of all compliance standard scores
func (v *Validator) computeScore(report *ValidationReport) int {
	// Structural score.
	structuralErrors := 0
	for _, iss := range report.Structural {
		if iss.Severity == SeverityError {
			structuralErrors++
		}
	}
	structScore := max(0, 100-structuralErrors*10)

	// SHACL score.
	shaclScore := 100
	if report.SHACL != nil {
		shaclScore = max(0, 100-len(report.SHACL.Results)*10)
	}

	// Consistency score.
	consistencyScore := 100
	for _, iss := range report.Consistency {
		switch iss.Severity {
		case reasoner.SeverityCritical:
			consistencyScore -= 30
		case reasoner.SeverityError:
			consistencyScore -= 15
		case reasoner.SeverityWarning:
			consistencyScore -= 5
		}
	}
	consistencyScore = max(0, consistencyScore)

	// Compliance score: average of all standard scores.
	complianceScore := 100
	if len(report.Compliance) > 0 {
		total := 0
		for _, cr := range report.Compliance {
			total += cr.Score
		}
		complianceScore = total / len(report.Compliance)
	}

	// Weighted average.
	overall := (structScore*30 + shaclScore*20 + consistencyScore*30 + complianceScore*20) / 100
	if overall > 100 {
		overall = 100
	}
	if overall < 0 {
		overall = 0
	}
	return overall
}

// max returns the larger of a and b.
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
