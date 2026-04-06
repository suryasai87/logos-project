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
	"encoding/json"
	"net/http"
)

// SPARQLRequest is the body for POST /api/v1/sparql.
type SPARQLRequest struct {
	OntologyID string `json:"ontology_id"`
	SPARQL     string `json:"sparql"`
	Dialect    string `json:"dialect,omitempty"` // e.g. "databricks", "postgres"
}

// SPARQLResponse is the envelope returned by the SPARQL endpoint.
type SPARQLResponse struct {
	SQL     string                   `json:"sql"`
	Results []map[string]interface{} `json:"results"`
	Explain string                   `json:"explain,omitempty"`
	SPARQL  string                   `json:"sparql"` // echoed back
}

// ExecuteSPARQL handles POST /api/v1/sparql.
// Currently returns a stub response echoing the input SPARQL.
func (s *Server) ExecuteSPARQL(w http.ResponseWriter, r *http.Request) {
	var req SPARQLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if req.OntologyID == "" {
		Error(w, http.StatusBadRequest, "ontology_id is required")
		return
	}
	if req.SPARQL == "" {
		Error(w, http.StatusBadRequest, "sparql query is required")
		return
	}

	// Stub: echo the SPARQL back with placeholder SQL.
	resp := SPARQLResponse{
		SQL:     "-- TODO: translate SPARQL to SQL",
		Results: []map[string]interface{}{},
		Explain: "stub response - SPARQL translation not yet implemented",
		SPARQL:  req.SPARQL,
	}

	JSON(w, http.StatusOK, resp)
}
