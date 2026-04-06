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

// Package hipaa provides HIPAA compliance checking for LOGOS ontologies.
// It evaluates entity types, properties, and data bindings against HIPAA
// Security Rule requirements including PHI identification, access controls,
// and encryption mandates.
package hipaa

import (
	"time"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// FindingStatus indicates the result of a compliance check.
type FindingStatus string

const (
	StatusPass    FindingStatus = "Pass"
	StatusFail    FindingStatus = "Fail"
	StatusWarning FindingStatus = "Warning"
)

// FindingSeverity indicates how critical a finding is.
type FindingSeverity string

const (
	SeverityCritical FindingSeverity = "Critical"
	SeverityHigh     FindingSeverity = "High"
	SeverityMedium   FindingSeverity = "Medium"
	SeverityLow      FindingSeverity = "Low"
)

// Finding represents a single compliance check result.
type Finding struct {
	Rule        string          `json:"rule"`
	Description string          `json:"description"`
	Status      FindingStatus   `json:"status"`
	Remediation string          `json:"remediation,omitempty"`
	Severity    FindingSeverity `json:"severity"`
	EntityType  string          `json:"entity_type,omitempty"`
	Property    string          `json:"property,omitempty"`
}

// ComplianceReport is the result of running a full HIPAA compliance check.
type ComplianceReport struct {
	Standard  string    `json:"standard"`
	Score     int       `json:"score"`
	Findings  []Finding `json:"findings"`
	Timestamp time.Time `json:"timestamp"`
	Compliant bool      `json:"compliant"`
}

// Checker performs HIPAA compliance checks against an ontology and its bindings.
type Checker struct {
	// Bindings are the data bindings to check alongside the ontology.
	Bindings []model.DataBinding
}

// NewChecker creates a Checker with the given data bindings.
func NewChecker(bindings []model.DataBinding) *Checker {
	return &Checker{Bindings: bindings}
}

// Check runs all HIPAA compliance rules against the provided ontology and
// returns a ComplianceReport. The score is 0-100 where 100 means full
// compliance. The report is marked Compliant only when there are zero Fail
// findings.
func (c *Checker) Check(onto *model.Ontology) *ComplianceReport {
	report := &ComplianceReport{
		Standard:  "HIPAA",
		Timestamp: time.Now(),
	}

	// Collect all properties across entity types for PHI detection.
	var allProps []model.Property
	for _, et := range onto.EntityTypes {
		allProps = append(allProps, et.Properties...)
	}

	// Run PHI detection.
	phiFindings := DetectPHI(allProps)

	// Build a lookup of property names that were flagged as PHI.
	phiProps := make(map[string]PHIFinding)
	for _, pf := range phiFindings {
		phiProps[pf.PropertyName] = pf
	}

	// Run each rule.
	report.Findings = append(report.Findings, checkPHISensitiveFlags(onto, phiProps)...)
	report.Findings = append(report.Findings, checkPHIBindingEncryption(onto, c.Bindings, phiProps)...)
	report.Findings = append(report.Findings, checkAccessAudit(onto)...)
	report.Findings = append(report.Findings, checkMinimumNecessary(onto)...)
	report.Findings = append(report.Findings, checkBreakGlass(onto)...)

	// Calculate score and compliance.
	report.Score = calculateScore(report.Findings)
	report.Compliant = !hasFails(report.Findings)

	return report
}

// calculateScore returns 0-100 based on the ratio of passing findings.
func calculateScore(findings []Finding) int {
	if len(findings) == 0 {
		return 100
	}
	passed := 0
	for _, f := range findings {
		if f.Status == StatusPass {
			passed++
		}
	}
	return (passed * 100) / len(findings)
}

// hasFails returns true if any finding has StatusFail.
func hasFails(findings []Finding) bool {
	for _, f := range findings {
		if f.Status == StatusFail {
			return true
		}
	}
	return false
}
