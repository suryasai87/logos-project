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

// RuleActionType enumerates the kinds of actions a rule can trigger.
type RuleActionType string

const (
	RuleActionAlert     RuleActionType = "Alert"
	RuleActionTransform RuleActionType = "Transform"
	RuleActionValidate  RuleActionType = "Validate"
	RuleActionNotify    RuleActionType = "Notify"
)

// validRuleActionTypes is the set of recognized rule action types.
var validRuleActionTypes = map[RuleActionType]bool{
	RuleActionAlert:     true,
	RuleActionTransform: true,
	RuleActionValidate:  true,
	RuleActionNotify:    true,
}

// RuleAction describes what happens when a rule's condition is met.
type RuleAction struct {
	Type   RuleActionType    `json:"type" yaml:"type"`
	Config map[string]string `json:"config,omitempty" yaml:"config,omitempty"`
}

// Validate checks that the rule action is well-formed.
func (a *RuleAction) Validate() error {
	if !validRuleActionTypes[a.Type] {
		return fmt.Errorf("invalid rule action type %q", a.Type)
	}
	return nil
}

// Rule defines a condition-action pair evaluated against the ontology graph.
type Rule struct {
	ID          string     `json:"id" yaml:"id"`
	Name        string     `json:"name" yaml:"name"`
	Description string     `json:"description,omitempty" yaml:"description,omitempty"`
	Condition   string     `json:"condition" yaml:"condition"`   // SPARQL WHERE clause
	Action      RuleAction `json:"action" yaml:"action"`
	Enabled     bool       `json:"enabled" yaml:"enabled"`
	Schedule    string     `json:"schedule,omitempty" yaml:"schedule,omitempty"`
}

// Validate checks that the rule is well-formed.
func (r *Rule) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("rule id is required")
	}
	if r.Name == "" {
		return fmt.Errorf("rule name is required")
	}
	if r.Condition == "" {
		return fmt.Errorf("rule %q condition is required", r.Name)
	}
	if err := r.Action.Validate(); err != nil {
		return fmt.Errorf("rule %q action: %w", r.Name, err)
	}
	return nil
}
