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

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var validateFilePath string

// validateCmd validates an ontology definition file.
var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate an ontology file",
	Long:  `Parse a JSON or YAML ontology file and run structural validation rules.`,
	RunE:  runValidate,
}

func init() {
	validateCmd.Flags().StringVarP(&validateFilePath, "file", "f", "", "Path to ontology file (JSON or YAML)")
	_ = validateCmd.MarkFlagRequired("file")
}

// runValidate reads the ontology file, unmarshals it, and runs Validate().
func runValidate(cmd *cobra.Command, args []string) error {
	data, err := os.ReadFile(validateFilePath)
	if err != nil {
		return fmt.Errorf("reading file %s: %w", validateFilePath, err)
	}

	var ont model.Ontology

	ext := strings.ToLower(filepath.Ext(validateFilePath))
	switch ext {
	case ".json":
		if err := json.Unmarshal(data, &ont); err != nil {
			return fmt.Errorf("parsing JSON: %w", err)
		}
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &ont); err != nil {
			return fmt.Errorf("parsing YAML: %w", err)
		}
	default:
		return fmt.Errorf("unsupported file extension %q (expected .json, .yaml, or .yml)", ext)
	}

	if err := ont.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Validation FAILED: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Ontology %q (v%s) is valid.\n", ont.Name, ont.Version)
	return nil
}
