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
	"regexp"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// PHIFinding represents a detected PHI indicator in a property.
type PHIFinding struct {
	PropertyName string          `json:"property_name"`
	Indicator    string          `json:"indicator"`
	Level        FindingSeverity `json:"level"`
}

// phiPattern pairs a regex with its PHI classification level.
type phiPattern struct {
	Pattern *regexp.Regexp
	Name    string
	Level   FindingSeverity
}

// phiPatterns defines the PHI indicator patterns ordered from highest to
// lowest sensitivity. Patterns are matched against property names and
// descriptions (case-insensitive).
var phiPatterns = []phiPattern{
	// Critical/High: direct individual identifiers
	{regexp.MustCompile(`(?i)\bssn\b|social.?security`), "SSN", SeverityCritical},
	{regexp.MustCompile(`(?i)\bmrn\b|medical.?record`), "MRN", SeverityCritical},
	{regexp.MustCompile(`(?i)insurance.?id|policy.?number|member.?id`), "Insurance ID", SeverityHigh},
	{regexp.MustCompile(`(?i)driver.?licen|passport`), "Government ID", SeverityHigh},
	{regexp.MustCompile(`(?i)account.?number|credit.?card|bank.?account`), "Financial ID", SeverityHigh},

	// Medium: quasi-identifiers
	{regexp.MustCompile(`(?i)patient.?name|full.?name|first.?name|last.?name`), "Patient Name", SeverityMedium},
	{regexp.MustCompile(`(?i)\bdob\b|date.?of.?birth|birth.?date`), "Date of Birth", SeverityMedium},
	{regexp.MustCompile(`(?i)phone|telephone|fax`), "Phone Number", SeverityMedium},
	{regexp.MustCompile(`(?i)\bemail\b|e.?mail`), "Email Address", SeverityMedium},
	{regexp.MustCompile(`(?i)street|address|city|state|county`), "Address", SeverityMedium},
	{regexp.MustCompile(`(?i)diagnosis|icd.?code|procedure.?code|medication`), "Clinical Data", SeverityMedium},

	// Low: indirect identifiers
	{regexp.MustCompile(`(?i)\bzip\b|zip.?code|postal`), "Zip Code", SeverityLow},
	{regexp.MustCompile(`(?i)\bage\b|age.?group`), "Age", SeverityLow},
	{regexp.MustCompile(`(?i)gender|sex`), "Gender", SeverityLow},
	{regexp.MustCompile(`(?i)race|ethnicity`), "Race/Ethnicity", SeverityLow},
}

// DetectPHI scans property names and descriptions for PHI indicators and
// returns a finding for each match. A property may produce multiple findings
// if it matches more than one pattern.
func DetectPHI(properties []model.Property) []PHIFinding {
	var findings []PHIFinding
	for _, prop := range properties {
		text := strings.ToLower(prop.Name + " " + prop.Description)
		for _, pat := range phiPatterns {
			if pat.Pattern.MatchString(text) {
				findings = append(findings, PHIFinding{
					PropertyName: prop.Name,
					Indicator:    pat.Name,
					Level:        pat.Level,
				})
			}
		}
	}
	return findings
}
