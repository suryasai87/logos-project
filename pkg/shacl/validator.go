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
	"fmt"
	"regexp"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// Validator validates an ontology against a set of SHACL shapes.
type Validator struct{}

// NewValidator creates a new SHACL Validator.
func NewValidator() *Validator {
	return &Validator{}
}

// Validate checks the given ontology against the provided SHACL shapes
// and returns a ValidationReport. Deactivated shapes are skipped.
func (v *Validator) Validate(shapes []Shape, ontology *model.Ontology) *ValidationReport {
	report := &ValidationReport{Conforms: true}

	for _, shape := range shapes {
		if shape.Deactivated {
			continue
		}
		v.validateShape(shape, ontology, report)
	}

	return report
}

// validateShape validates a single shape against the ontology.
func (v *Validator) validateShape(shape Shape, ontology *model.Ontology, report *ValidationReport) {
	severity := shape.Severity
	if severity == "" {
		severity = SeverityViolation
	}

	// Find all entity types that match the target class.
	matched := false
	for _, et := range ontology.EntityTypes {
		if et.Name == shape.TargetClass || et.ID == shape.TargetClass {
			matched = true
			v.validateEntityAgainstShape(shape, et, severity, report)
		}
	}

	// sh:class — if the target class doesn't exist at all, that's a violation.
	if !matched {
		for _, nc := range shape.Constraints {
			if nc.Type == ConstraintClass {
				v.addResult(report, ValidationResult{
					FocusNode:   shape.TargetClass,
					SourceShape: shape.ID,
					Message:     fmt.Sprintf("target class %q not found in ontology", shape.TargetClass),
					Severity:    severity,
				})
			}
		}
	}
}

// validateEntityAgainstShape validates a single entity type against a shape.
func (v *Validator) validateEntityAgainstShape(shape Shape, et model.EntityType, severity SeverityLevel, report *ValidationReport) {
	// Build a lookup of entity properties by name.
	propMap := make(map[string]model.Property)
	for _, p := range et.Properties {
		propMap[p.Name] = p
	}

	// Validate each property shape.
	for _, ps := range shape.Properties {
		v.validatePropertyShape(ps, et, propMap, shape.ID, severity, report)
	}

	// Validate node constraints.
	for _, nc := range shape.Constraints {
		v.validateNodeConstraint(nc, et, shape, severity, report)
	}
}

// validatePropertyShape validates a property shape against an entity type.
func (v *Validator) validatePropertyShape(
	ps PropertyShape,
	et model.EntityType,
	propMap map[string]model.Property,
	shapeID string,
	severity SeverityLevel,
	report *ValidationReport,
) {
	prop, exists := propMap[ps.Path]

	// sh:minCount — check if required property exists.
	if ps.MinCount != nil && *ps.MinCount > 0 && !exists {
		v.addResult(report, ValidationResult{
			FocusNode:   et.Name,
			Path:        ps.Path,
			SourceShape: shapeID,
			Message:     fmt.Sprintf("required property %q not found (sh:minCount=%d)", ps.Path, *ps.MinCount),
			Severity:    severity,
		})
		return // No point checking other constraints if property is missing.
	}

	if !exists {
		return
	}

	// sh:maxCount — cardinality upper bound. In an ontology schema context,
	// a property that exists counts as 1 occurrence.
	if ps.MaxCount != nil && *ps.MaxCount < 1 {
		v.addResult(report, ValidationResult{
			FocusNode:   et.Name,
			Path:        ps.Path,
			Value:       string(prop.DataType),
			SourceShape: shapeID,
			Message:     fmt.Sprintf("property %q exceeds maximum cardinality (sh:maxCount=%d)", ps.Path, *ps.MaxCount),
			Severity:    severity,
		})
	}

	// sh:datatype — check property data type matches.
	if ps.DataType != "" {
		if !strings.EqualFold(string(prop.DataType), ps.DataType) {
			v.addResult(report, ValidationResult{
				FocusNode:   et.Name,
				Path:        ps.Path,
				Value:       string(prop.DataType),
				SourceShape: shapeID,
				Message:     fmt.Sprintf("property %q has datatype %q, expected %q (sh:datatype)", ps.Path, prop.DataType, ps.DataType),
				Severity:    severity,
			})
		}
	}

	// sh:pattern — regex validation on the property name.
	if ps.Pattern != "" {
		re, err := regexp.Compile(ps.Pattern)
		if err != nil {
			v.addResult(report, ValidationResult{
				FocusNode:   et.Name,
				Path:        ps.Path,
				SourceShape: shapeID,
				Message:     fmt.Sprintf("invalid regex pattern %q for property %q: %v", ps.Pattern, ps.Path, err),
				Severity:    severity,
			})
		} else if !re.MatchString(prop.Name) {
			v.addResult(report, ValidationResult{
				FocusNode:   et.Name,
				Path:        ps.Path,
				Value:       prop.Name,
				SourceShape: shapeID,
				Message:     fmt.Sprintf("property name %q does not match pattern %q (sh:pattern)", prop.Name, ps.Pattern),
				Severity:    severity,
			})
		}
	}

	// sh:minLength — minimum length of the property name.
	if ps.MinLength != nil && len(prop.Name) < *ps.MinLength {
		v.addResult(report, ValidationResult{
			FocusNode:   et.Name,
			Path:        ps.Path,
			Value:       prop.Name,
			SourceShape: shapeID,
			Message:     fmt.Sprintf("property name %q length %d is less than sh:minLength=%d", prop.Name, len(prop.Name), *ps.MinLength),
			Severity:    severity,
		})
	}

	// sh:maxLength — maximum length of the property name.
	if ps.MaxLength != nil && len(prop.Name) > *ps.MaxLength {
		v.addResult(report, ValidationResult{
			FocusNode:   et.Name,
			Path:        ps.Path,
			Value:       prop.Name,
			SourceShape: shapeID,
			Message:     fmt.Sprintf("property name %q length %d exceeds sh:maxLength=%d", prop.Name, len(prop.Name), *ps.MaxLength),
			Severity:    severity,
		})
	}

	// sh:in — enumeration constraint on the data type.
	if len(ps.In) > 0 {
		found := false
		for _, allowed := range ps.In {
			if strings.EqualFold(string(prop.DataType), allowed) {
				found = true
				break
			}
		}
		if !found {
			v.addResult(report, ValidationResult{
				FocusNode:   et.Name,
				Path:        ps.Path,
				Value:       string(prop.DataType),
				SourceShape: shapeID,
				Message:     fmt.Sprintf("property %q datatype %q not in allowed values %v (sh:in)", ps.Path, prop.DataType, ps.In),
				Severity:    severity,
			})
		}
	}

	// sh:hasValue — check the property has a specific default expression value.
	if ps.HasValue != "" {
		if prop.DefaultExpr != ps.HasValue {
			v.addResult(report, ValidationResult{
				FocusNode:   et.Name,
				Path:        ps.Path,
				Value:       prop.DefaultExpr,
				SourceShape: shapeID,
				Message:     fmt.Sprintf("property %q expected value %q but got %q (sh:hasValue)", ps.Path, ps.HasValue, prop.DefaultExpr),
				Severity:    severity,
			})
		}
	}
}

// validateNodeConstraint validates a node-level constraint against an entity type.
func (v *Validator) validateNodeConstraint(
	nc NodeConstraint,
	et model.EntityType,
	shape Shape,
	severity SeverityLevel,
	report *ValidationReport,
) {
	switch nc.Type {
	case ConstraintClass:
		// Already handled in validateShape (target class existence).

	case ConstraintDatatype:
		// Node-level datatype constraint: all properties must have this type.
		for _, p := range et.Properties {
			if !strings.EqualFold(string(p.DataType), nc.Value) {
				v.addResult(report, ValidationResult{
					FocusNode:   et.Name,
					Path:        p.Name,
					Value:       string(p.DataType),
					SourceShape: shape.ID,
					Message:     fmt.Sprintf("property %q has datatype %q, node constraint requires %q", p.Name, p.DataType, nc.Value),
					Severity:    severity,
				})
			}
		}

	case ConstraintNodeKind:
		// Validate that the entity type name matches expected node kind pattern.
		if nc.Value != "" && et.Name != nc.Value {
			v.addResult(report, ValidationResult{
				FocusNode:   et.Name,
				SourceShape: shape.ID,
				Message:     fmt.Sprintf("entity %q does not match expected node kind %q", et.Name, nc.Value),
				Severity:    severity,
			})
		}

	case ConstraintClosed:
		// sh:closed — no properties beyond those declared in the shape.
		if nc.Value == "true" {
			allowedProps := make(map[string]bool)
			for _, ps := range shape.Properties {
				allowedProps[ps.Path] = true
			}
			for _, p := range et.Properties {
				if !allowedProps[p.Name] {
					v.addResult(report, ValidationResult{
						FocusNode:   et.Name,
						Path:        p.Name,
						Value:       p.Name,
						SourceShape: shape.ID,
						Message:     fmt.Sprintf("property %q not allowed in closed shape %q", p.Name, shape.ID),
						Severity:    severity,
					})
				}
			}
		}
	}
}

// addResult appends a validation result to the report and marks it as non-conforming.
func (v *Validator) addResult(report *ValidationReport, result ValidationResult) {
	report.Conforms = false
	report.Results = append(report.Results, result)
}
