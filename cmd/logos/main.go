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

// Package main is the CLI entry point for the LOGOS platform.
package main

import (
	"fmt"
	"os"

	"github.com/logos-project/logos/internal/version"
	"github.com/spf13/cobra"
)

// rootCmd is the top-level command for the logos CLI.
var rootCmd = &cobra.Command{
	Use:   "logos",
	Short: "LOGOS — Linked Ontology Governance Open Standard",
	Long: `LOGOS is an open-standard ontology governance platform for healthcare
and life-sciences data. It provides ontology management, SPARQL querying,
SHACL validation, and interoperability through FHIR / HL7 mappings.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// versionCmd prints version information.
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print LOGOS version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println(version.Info())
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(queryCmd)
	rootCmd.AddCommand(exportCmd)

	// Global flags available to every subcommand.
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
