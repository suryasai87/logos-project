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
	"encoding/json"
	"fmt"
)

// shapesEnvelope is the top-level JSON wrapper for a list of shapes.
type shapesEnvelope struct {
	Shapes []Shape `json:"shapes"`
}

// ParseShapes parses SHACL shape definitions from JSON data.
// The expected format is:
//
//	{ "shapes": [ { "id": "...", "target_class": "...", ... }, ... ] }
//
// It returns the parsed shapes or an error if the data is malformed.
func ParseShapes(data []byte) ([]Shape, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("shacl: empty input data")
	}

	var envelope shapesEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return nil, fmt.Errorf("shacl: failed to parse shapes: %w", err)
	}

	if len(envelope.Shapes) == 0 {
		return nil, fmt.Errorf("shacl: no shapes found in input")
	}

	// Validate each shape has required fields.
	for i, s := range envelope.Shapes {
		if s.ID == "" {
			return nil, fmt.Errorf("shacl: shape[%d] missing required field 'id'", i)
		}
		if s.TargetClass == "" {
			return nil, fmt.Errorf("shacl: shape %q missing required field 'target_class'", s.ID)
		}
		for j, ps := range s.Properties {
			if ps.Path == "" {
				return nil, fmt.Errorf("shacl: shape %q property[%d] missing required field 'path'", s.ID, j)
			}
		}
	}

	return envelope.Shapes, nil
}
