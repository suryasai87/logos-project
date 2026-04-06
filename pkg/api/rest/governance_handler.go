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

	"github.com/gorilla/mux"
)

// ComplianceResult holds the outcome of a compliance check for one ontology.
type ComplianceResult struct {
	OntologyID string            `json:"ontology_id"`
	Compliant  bool              `json:"compliant"`
	Issues     []ComplianceIssue `json:"issues"`
	CheckedAt  string            `json:"checked_at"`
}

// ComplianceIssue describes a single compliance violation.
type ComplianceIssue struct {
	Severity    string `json:"severity"` // "error", "warning", "info"
	Rule        string `json:"rule"`
	Entity      string `json:"entity,omitempty"`
	Property    string `json:"property,omitempty"`
	Description string `json:"description"`
}

// GovernanceSummaryResponse holds the dashboard-level compliance overview.
type GovernanceSummaryResponse struct {
	TotalOntologies    int     `json:"total_ontologies"`
	CompliantCount     int     `json:"compliant_count"`
	NonCompliantCount  int     `json:"non_compliant_count"`
	CompliancePercent  float64 `json:"compliance_percent"`
	TopIssues          []ComplianceIssue `json:"top_issues"`
}

// ComplianceCheck handles GET /api/v1/compliance/{ontology_id}.
func (s *Server) ComplianceCheck(w http.ResponseWriter, r *http.Request) {
	ontologyID := mux.Vars(r)["ontology_id"]

	// Verify the ontology exists.
	o, err := s.ontologyStore.Get(r.Context(), ontologyID)
	if err != nil {
		Error(w, http.StatusNotFound, "ontology not found: "+err.Error())
		return
	}

	// Run basic validation as a compliance proxy.
	var issues []ComplianceIssue
	if err := o.Validate(); err != nil {
		issues = append(issues, ComplianceIssue{
			Severity:    "error",
			Rule:        "schema-validation",
			Description: err.Error(),
		})
	}

	// Check that every entity type declares a PHI level.
	for _, et := range o.EntityTypes {
		if et.PHILevel == "" {
			issues = append(issues, ComplianceIssue{
				Severity:    "warning",
				Rule:        "phi-level-required",
				Entity:      et.Name,
				Description: "entity type does not declare a PHI level",
			})
		}
	}

	result := ComplianceResult{
		OntologyID: ontologyID,
		Compliant:  len(issues) == 0,
		Issues:     issues,
		CheckedAt:  "now", // simplified; real impl uses time.Now()
	}

	JSON(w, http.StatusOK, result)
}

// QueryAuditTrail handles GET /api/v1/audit.
func (s *Server) QueryAuditTrail(w http.ResponseWriter, r *http.Request) {
	filter := AuditFilter{
		StartTime: r.URL.Query().Get("start_time"),
		EndTime:   r.URL.Query().Get("end_time"),
		User:      r.URL.Query().Get("user"),
		Action:    r.URL.Query().Get("action"),
	}

	if s.auditStore == nil {
		// Return empty list when no audit store is configured.
		JSON(w, http.StatusOK, []AuditEntry{})
		return
	}

	entries, err := s.auditStore.Query(r.Context(), filter)
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to query audit trail: "+err.Error())
		return
	}

	JSON(w, http.StatusOK, entries)
}

// GovernanceSummary handles GET /api/v1/governance/summary.
func (s *Server) GovernanceSummary(w http.ResponseWriter, r *http.Request) {
	ontologies, err := s.ontologyStore.List(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to list ontologies: "+err.Error())
		return
	}

	total := len(ontologies)
	compliant := 0
	var topIssues []ComplianceIssue

	for _, o := range ontologies {
		hasIssue := false
		for _, et := range o.EntityTypes {
			if et.PHILevel == "" {
				hasIssue = true
				topIssues = append(topIssues, ComplianceIssue{
					Severity:    "warning",
					Rule:        "phi-level-required",
					Entity:      et.Name,
					Description: "entity type does not declare a PHI level",
				})
			}
		}
		if !hasIssue {
			compliant++
		}
	}

	pct := float64(0)
	if total > 0 {
		pct = float64(compliant) / float64(total) * 100
	}

	JSON(w, http.StatusOK, GovernanceSummaryResponse{
		TotalOntologies:   total,
		CompliantCount:    compliant,
		NonCompliantCount: total - compliant,
		CompliancePercent: pct,
		TopIssues:         topIssues,
	})
}
