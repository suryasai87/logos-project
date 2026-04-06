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
	"fmt"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// ---------------------------------------------------------------------------
// Rule 1: PHI fields must have Sensitive=true
// HIPAA §164.312(a)(1) — Access Control
// ---------------------------------------------------------------------------

// checkPHISensitiveFlags verifies that every property identified as PHI has
// the Sensitive flag set to true on the model.Property.
func checkPHISensitiveFlags(onto *model.Ontology, phiProps map[string]PHIFinding) []Finding {
	var findings []Finding
	for _, et := range onto.EntityTypes {
		for _, prop := range et.Properties {
			pf, isPHI := phiProps[prop.Name]
			if !isPHI {
				continue
			}
			if prop.Sensitive {
				findings = append(findings, Finding{
					Rule:        "HIPAA-164.312(a)(1)",
					Description: fmt.Sprintf("PHI property %q on entity %q is correctly marked Sensitive", prop.Name, et.Name),
					Status:      StatusPass,
					Severity:    pf.Level,
					EntityType:  et.Name,
					Property:    prop.Name,
				})
			} else {
				findings = append(findings, Finding{
					Rule:        "HIPAA-164.312(a)(1)",
					Description: fmt.Sprintf("PHI property %q (%s) on entity %q is not marked Sensitive", prop.Name, pf.Indicator, et.Name),
					Status:      StatusFail,
					Remediation: fmt.Sprintf("Set Sensitive=true on property %q to enable access controls", prop.Name),
					Severity:    pf.Level,
					EntityType:  et.Name,
					Property:    prop.Name,
				})
			}
		}
	}
	return findings
}

// ---------------------------------------------------------------------------
// Rule 2: PHI fields must not appear in unencrypted bindings
// HIPAA §164.312(a)(2)(iv) — Encryption and Decryption
// ---------------------------------------------------------------------------

// checkPHIBindingEncryption verifies that PHI properties mapped through data
// bindings target catalogs/schemas that indicate encryption (by convention,
// names containing "encrypted", "secure", or "protected"). Bindings to
// plaintext/staging areas are flagged.
func checkPHIBindingEncryption(onto *model.Ontology, bindings []model.DataBinding, phiProps map[string]PHIFinding) []Finding {
	var findings []Finding

	// Build entity-type-ID -> entity-type lookup.
	etByID := make(map[string]model.EntityType)
	for _, et := range onto.EntityTypes {
		etByID[et.ID] = et
	}

	// Build property ID -> Property lookup per entity type.
	propByET := make(map[string]map[string]model.Property)
	for _, et := range onto.EntityTypes {
		m := make(map[string]model.Property)
		for _, p := range et.Properties {
			m[p.ID] = p
		}
		propByET[et.ID] = m
	}

	for _, binding := range bindings {
		et, ok := etByID[binding.EntityTypeID]
		if !ok {
			continue
		}
		isSecure := isSecureTarget(binding)
		for _, cm := range binding.ColumnMappings {
			prop, ok := propByET[binding.EntityTypeID][cm.PropertyID]
			if !ok {
				continue
			}
			pf, isPHI := phiProps[prop.Name]
			if !isPHI {
				continue
			}
			if isSecure {
				findings = append(findings, Finding{
					Rule:        "HIPAA-164.312(a)(2)(iv)",
					Description: fmt.Sprintf("PHI property %q bound to secure target %s.%s.%s", prop.Name, binding.CatalogName, binding.SchemaName, binding.TableName),
					Status:      StatusPass,
					Severity:    pf.Level,
					EntityType:  et.Name,
					Property:    prop.Name,
				})
			} else {
				findings = append(findings, Finding{
					Rule:        "HIPAA-164.312(a)(2)(iv)",
					Description: fmt.Sprintf("PHI property %q bound to unprotected target %s.%s.%s", prop.Name, binding.CatalogName, binding.SchemaName, binding.TableName),
					Status:      StatusFail,
					Remediation: "Move PHI data to an encrypted catalog/schema or add encryption at the binding layer",
					Severity:    pf.Level,
					EntityType:  et.Name,
					Property:    prop.Name,
				})
			}
		}
	}
	return findings
}

// isSecureTarget checks if the binding target name suggests encryption or
// protection by convention.
func isSecureTarget(b model.DataBinding) bool {
	target := strings.ToLower(b.CatalogName + "." + b.SchemaName + "." + b.TableName)
	for _, indicator := range []string{"encrypted", "secure", "protected", "phi_vault"} {
		if strings.Contains(target, indicator) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Rule 3: Access audit must be configured
// HIPAA §164.312(b) — Audit Controls
// ---------------------------------------------------------------------------

// checkAccessAudit verifies that the ontology includes at least one enabled
// rule with an Alert or Notify action, indicating audit logging is configured.
func checkAccessAudit(onto *model.Ontology) []Finding {
	for _, rule := range onto.Rules {
		if rule.Enabled && (rule.Action.Type == model.RuleActionAlert || rule.Action.Type == model.RuleActionNotify) {
			return []Finding{{
				Rule:        "HIPAA-164.312(b)",
				Description: "Access audit rule is configured and enabled",
				Status:      StatusPass,
				Severity:    SeverityHigh,
			}}
		}
	}
	return []Finding{{
		Rule:        "HIPAA-164.312(b)",
		Description: "No enabled audit rule (Alert or Notify action) found in ontology",
		Status:      StatusFail,
		Remediation: "Add at least one enabled Rule with action type Alert or Notify to track PHI access",
		Severity:    SeverityHigh,
	}}
}

// ---------------------------------------------------------------------------
// Rule 4: Minimum necessary — no wildcard access patterns
// HIPAA §164.502(b) — Minimum Necessary
// ---------------------------------------------------------------------------

// checkMinimumNecessary verifies that rule conditions do not contain wildcard
// patterns (e.g., SELECT *, MATCH *) that would grant broad access to PHI.
func checkMinimumNecessary(onto *model.Ontology) []Finding {
	var findings []Finding
	wildcardFound := false
	for _, rule := range onto.Rules {
		if containsWildcard(rule.Condition) {
			wildcardFound = true
			findings = append(findings, Finding{
				Rule:        "HIPAA-164.502(b)",
				Description: fmt.Sprintf("Rule %q contains wildcard access pattern in condition", rule.Name),
				Status:      StatusFail,
				Remediation: "Replace wildcard patterns with explicit property references to enforce minimum necessary access",
				Severity:    SeverityHigh,
			})
		}
	}
	if !wildcardFound {
		findings = append(findings, Finding{
			Rule:        "HIPAA-164.502(b)",
			Description: "No wildcard access patterns found in rule conditions",
			Status:      StatusPass,
			Severity:    SeverityHigh,
		})
	}
	return findings
}

// containsWildcard checks for common wildcard patterns in a rule condition.
func containsWildcard(condition string) bool {
	lower := strings.ToLower(condition)
	wildcards := []string{"select *", "match *", ":*", "access:all", "grant *"}
	for _, w := range wildcards {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Rule 5: Break-glass procedures documented
// HIPAA §164.312(a)(2)(ii) — Emergency Access Procedure
// ---------------------------------------------------------------------------

// checkBreakGlass verifies that the ontology metadata includes documentation
// of break-glass (emergency access) procedures.
func checkBreakGlass(onto *model.Ontology) []Finding {
	if onto.Metadata != nil {
		for key := range onto.Metadata {
			lower := strings.ToLower(key)
			if strings.Contains(lower, "break_glass") || strings.Contains(lower, "breakglass") || strings.Contains(lower, "emergency_access") {
				return []Finding{{
					Rule:        "HIPAA-164.312(a)(2)(ii)",
					Description: "Break-glass emergency access procedure is documented in ontology metadata",
					Status:      StatusPass,
					Severity:    SeverityMedium,
				}}
			}
		}
	}
	return []Finding{{
		Rule:        "HIPAA-164.312(a)(2)(ii)",
		Description: "No break-glass emergency access procedure documented in ontology metadata",
		Status:      StatusWarning,
		Remediation: "Add a 'break_glass' or 'emergency_access' key to ontology metadata describing the emergency access procedure",
		Severity:    SeverityMedium,
	}}
}
