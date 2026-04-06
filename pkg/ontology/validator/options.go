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
	"github.com/logos-project/logos/pkg/ontology/reasoner"
	"github.com/logos-project/logos/pkg/shacl"
)

// Option is a functional option for configuring a Validator.
type Option func(*Validator)

// WithReasoner sets the OWL 2 QL reasoner used for consistency checking.
// If not provided, NewValidator falls back to reasoner.NewOWL2QLReasoner().
func WithReasoner(r reasoner.Reasoner) Option {
	return func(v *Validator) {
		v.reasoner = r
	}
}

// WithSHACLShapes configures the SHACL shapes to validate against. If no
// shapes are provided, the SHACL validation phase is skipped.
func WithSHACLShapes(shapes []shacl.Shape) Option {
	return func(v *Validator) {
		v.shaclShapes = shapes
	}
}

// WithCompliance enables compliance checking for the given regulatory
// standards. Supported values: "hipaa", "gdpr", "soc2".
func WithCompliance(standards ...string) Option {
	return func(v *Validator) {
		v.standards = append(v.standards, standards...)
	}
}

// WithStrictMode controls whether warnings are promoted to errors. When
// strict mode is enabled, issues that would normally be warnings (such as
// PHI-suggestive properties without the sensitive flag) become errors and
// reduce the overall score.
func WithStrictMode(strict bool) Option {
	return func(v *Validator) {
		v.strictMode = strict
	}
}
