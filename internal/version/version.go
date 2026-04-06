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

// Package version exposes build-time version metadata injected via ldflags.
package version

import "fmt"

// Version, Commit, and Date are set at build time via:
//
//	go build -ldflags "-X github.com/logos-project/logos/internal/version.Version=v1.0.0 ..."
var (
	Version = "dev"
	Commit  = "unknown"
	Date    = "unknown"
)

// Info returns a human-readable version string including commit and date.
func Info() string {
	return fmt.Sprintf("logos %s (commit: %s, built: %s)", Version, Commit, Date)
}

// Short returns only the version string (e.g. "v1.0.0" or "dev").
func Short() string {
	return Version
}
