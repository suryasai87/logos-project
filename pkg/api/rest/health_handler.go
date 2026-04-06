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

package rest

import (
	"net/http"
)

// HealthResponse is the payload for health check endpoints.
type HealthResponse struct {
	Status  string            `json:"status"`
	Checks  map[string]string `json:"checks,omitempty"`
}

// HealthCheck handles GET /health. Returns a simple liveness probe.
func (s *Server) HealthCheck(w http.ResponseWriter, r *http.Request) {
	JSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

// ReadinessCheck handles GET /health/ready. Verifies storage connectivity.
func (s *Server) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	checks := make(map[string]string)

	// Probe the ontology store by attempting a list.
	if s.ontologyStore != nil {
		if _, err := s.ontologyStore.List(r.Context()); err != nil {
			checks["ontology_store"] = "unavailable: " + err.Error()
			JSON(w, http.StatusServiceUnavailable, HealthResponse{
				Status: "not ready",
				Checks: checks,
			})
			return
		}
		checks["ontology_store"] = "ok"
	} else {
		checks["ontology_store"] = "not configured"
	}

	JSON(w, http.StatusOK, HealthResponse{
		Status: "ready",
		Checks: checks,
	})
}
