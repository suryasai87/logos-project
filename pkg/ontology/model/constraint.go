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

// ConstraintType enumerates the kinds of constraints.
type ConstraintType string

const (
	ConstraintRequired   ConstraintType = "Required"
	ConstraintUnique     ConstraintType = "Unique"
	ConstraintRange      ConstraintType = "Range"
	ConstraintPattern    ConstraintType = "Pattern"
	ConstraintCustom     ConstraintType = "Custom"
	ConstraintForeignKey ConstraintType = "ForeignKey"
)

// validConstraintTypes is the set of recognized constraint types.
var validConstraintTypes = map[ConstraintType]bool{
	ConstraintRequired:   true,
	ConstraintUnique:     true,
	ConstraintRange:      true,
	ConstraintPattern:    true,
	ConstraintCustom:     true,
	ConstraintForeignKey: true,
}

// Severity indicates the severity of a constraint violation.
type Severity string

const (
	SeverityError   Severity = "Error"
	SeverityWarning Severity = "Warning"
	SeverityInfo    Severity = "Info"
)

// validSeverities is the set of recognized severity levels.
var validSeverities = map[Severity]bool{
	SeverityError:   true,
	SeverityWarning: true,
	SeverityInfo:    true,
}

// Constraint defines a validation rule on a property or entity type.
type Constraint struct {
	Type       ConstraintType `json:"type" yaml:"type"`
	Expression string         `json:"expression" yaml:"expression"`
	Message    string         `json:"message,omitempty" yaml:"message,omitempty"`
	Severity   Severity       `json:"severity" yaml:"severity"`
}

// Validate checks that the constraint is well-formed.
func (c *Constraint) Validate() error {
	if !validConstraintTypes[c.Type] {
		return fmt.Errorf("invalid constraint type %q", c.Type)
	}
	if c.Expression == "" {
		return fmt.Errorf("constraint expression is required")
	}
	if !validSeverities[c.Severity] {
		return fmt.Errorf("invalid constraint severity %q", c.Severity)
	}
	return nil
}
