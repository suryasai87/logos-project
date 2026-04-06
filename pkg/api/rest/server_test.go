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
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/logos-project/logos/pkg/ontology/model"
)

// ---------------------------------------------------------------------------
// In-memory mock stores
// ---------------------------------------------------------------------------

type mockOntologyStore struct {
	ontologies map[string]*model.Ontology
}

func newMockOntologyStore() *mockOntologyStore {
	return &mockOntologyStore{ontologies: make(map[string]*model.Ontology)}
}

func (m *mockOntologyStore) List(_ context.Context) ([]*model.Ontology, error) {
	out := make([]*model.Ontology, 0, len(m.ontologies))
	for _, o := range m.ontologies {
		out = append(out, o)
	}
	return out, nil
}

func (m *mockOntologyStore) Get(_ context.Context, id string) (*model.Ontology, error) {
	o, ok := m.ontologies[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return o, nil
}

func (m *mockOntologyStore) Create(_ context.Context, o *model.Ontology) error {
	m.ontologies[o.ID] = o
	return nil
}

func (m *mockOntologyStore) Update(_ context.Context, o *model.Ontology) error {
	if _, ok := m.ontologies[o.ID]; !ok {
		return fmt.Errorf("not found")
	}
	m.ontologies[o.ID] = o
	return nil
}

func (m *mockOntologyStore) Delete(_ context.Context, id string) error {
	if _, ok := m.ontologies[id]; !ok {
		return fmt.Errorf("not found")
	}
	delete(m.ontologies, id)
	return nil
}

type mockAuditStore struct{}

func (m *mockAuditStore) Query(_ context.Context, _ AuditFilter) ([]AuditEntry, error) {
	return []AuditEntry{
		{ID: "a1", Timestamp: "2024-01-01T00:00:00Z", User: "admin", Action: "create", Resource: "ontology/test"},
	}, nil
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func newTestServer() (*Server, *mux.Router) {
	store := newMockOntologyStore()
	audit := &mockAuditStore{}
	srv := NewServer(store, audit, DefaultConfig())
	r := mux.NewRouter()
	srv.RegisterRoutes(r)
	return srv, r
}

func sampleOntologyJSON() []byte {
	o := model.Ontology{
		ID:        "test-onto-1",
		Name:      "Test Ontology",
		Namespace: "urn:logos:test",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		Description: "A test ontology",
		EntityTypes: []model.EntityType{
			{
				ID:       "et-1",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{ID: "p-1", Name: "name", DataType: model.DataTypeString, Required: true},
				},
			},
		},
		RelTypes: []model.RelationshipType{
			{
				ID:          "rt-1",
				Name:        "treated_by",
				SourceType:  "et-1",
				TargetType:  "et-2",
				Cardinality: model.ManyToOne,
				Traversable: true,
			},
		},
	}
	b, _ := json.Marshal(o)
	return b
}

// ---------------------------------------------------------------------------
// Health endpoint tests
// ---------------------------------------------------------------------------

func TestHealthCheck(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp HealthResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.Status != "ok" {
		t.Fatalf("expected status ok, got %s", resp.Status)
	}
}

func TestReadinessCheck(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("GET", "/health/ready", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// Ontology CRUD tests
// ---------------------------------------------------------------------------

func TestCreateAndGetOntology(t *testing.T) {
	_, r := newTestServer()

	// Create
	body := sampleOntologyJSON()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d: %s", w.Code, w.Body.String())
	}

	// Get
	req = httptest.NewRequest("GET", "/api/v1/ontologies/test-onto-1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("get: expected 200, got %d", w.Code)
	}

	var o model.Ontology
	json.NewDecoder(w.Body).Decode(&o)
	if o.Name != "Test Ontology" {
		t.Fatalf("expected name 'Test Ontology', got %q", o.Name)
	}
}

func TestListOntologies(t *testing.T) {
	_, r := newTestServer()

	// Seed
	body := sampleOntologyJSON()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// List
	req = httptest.NewRequest("GET", "/api/v1/ontologies", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("list: expected 200, got %d", w.Code)
	}

	var list []*model.Ontology
	json.NewDecoder(w.Body).Decode(&list)
	if len(list) != 1 {
		t.Fatalf("expected 1 ontology, got %d", len(list))
	}
}

func TestDeleteOntology(t *testing.T) {
	_, r := newTestServer()

	// Seed
	body := sampleOntologyJSON()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Delete
	req = httptest.NewRequest("DELETE", "/api/v1/ontologies/test-onto-1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("delete: expected 204, got %d", w.Code)
	}

	// Verify gone
	req = httptest.NewRequest("GET", "/api/v1/ontologies/test-onto-1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("get after delete: expected 404, got %d", w.Code)
	}
}

func TestGetOntologyNotFound(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("GET", "/api/v1/ontologies/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestCreateOntologyBadJSON(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader([]byte("not json")))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestListEntityTypes(t *testing.T) {
	_, r := newTestServer()

	body := sampleOntologyJSON()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	req = httptest.NewRequest("GET", "/api/v1/ontologies/test-onto-1/entities", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var entities []model.EntityType
	json.NewDecoder(w.Body).Decode(&entities)
	if len(entities) != 1 {
		t.Fatalf("expected 1 entity type, got %d", len(entities))
	}
}

func TestListRelationshipTypes(t *testing.T) {
	_, r := newTestServer()

	body := sampleOntologyJSON()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	req = httptest.NewRequest("GET", "/api/v1/ontologies/test-onto-1/relationships", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var rels []model.RelationshipType
	json.NewDecoder(w.Body).Decode(&rels)
	if len(rels) != 1 {
		t.Fatalf("expected 1 relationship type, got %d", len(rels))
	}
}

// ---------------------------------------------------------------------------
// SPARQL endpoint tests
// ---------------------------------------------------------------------------

func TestExecuteSPARQL(t *testing.T) {
	_, r := newTestServer()

	body := `{"ontology_id":"test","sparql":"SELECT ?s WHERE { ?s ?p ?o }","dialect":"databricks"}`
	req := httptest.NewRequest("POST", "/api/v1/sparql", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var resp SPARQLResponse
	json.NewDecoder(w.Body).Decode(&resp)
	if resp.SPARQL != "SELECT ?s WHERE { ?s ?p ?o }" {
		t.Fatalf("expected SPARQL echoed back, got %q", resp.SPARQL)
	}
}

func TestExecuteSPARQLMissingFields(t *testing.T) {
	_, r := newTestServer()

	// Missing ontology_id
	body := `{"sparql":"SELECT ?s WHERE { ?s ?p ?o }"}`
	req := httptest.NewRequest("POST", "/api/v1/sparql", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing ontology_id, got %d", w.Code)
	}

	// Missing sparql
	body = `{"ontology_id":"test"}`
	req = httptest.NewRequest("POST", "/api/v1/sparql", bytes.NewReader([]byte(body)))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing sparql, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// Governance endpoint tests
// ---------------------------------------------------------------------------

func TestComplianceCheck(t *testing.T) {
	_, r := newTestServer()

	body := sampleOntologyJSON()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	req = httptest.NewRequest("GET", "/api/v1/compliance/test-onto-1", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var result ComplianceResult
	json.NewDecoder(w.Body).Decode(&result)
	if result.OntologyID != "test-onto-1" {
		t.Fatalf("expected ontology_id test-onto-1, got %s", result.OntologyID)
	}
}

func TestComplianceCheckNotFound(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("GET", "/api/v1/compliance/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestQueryAuditTrail(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("GET", "/api/v1/audit?user=admin&action=create", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var entries []AuditEntry
	json.NewDecoder(w.Body).Decode(&entries)
	if len(entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(entries))
	}
}

func TestGovernanceSummary(t *testing.T) {
	_, r := newTestServer()

	// Seed an ontology
	body := sampleOntologyJSON()
	req := httptest.NewRequest("POST", "/api/v1/ontologies", bytes.NewReader(body))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	req = httptest.NewRequest("GET", "/api/v1/governance/summary", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var summary GovernanceSummaryResponse
	json.NewDecoder(w.Body).Decode(&summary)
	if summary.TotalOntologies != 1 {
		t.Fatalf("expected 1 total ontology, got %d", summary.TotalOntologies)
	}
}

// ---------------------------------------------------------------------------
// Middleware tests
// ---------------------------------------------------------------------------

func TestRequestIDMiddleware(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	rid := w.Header().Get(RequestIDHeader)
	if rid == "" {
		t.Fatal("expected X-Request-ID header to be set")
	}
}

func TestRequestIDPreserved(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("GET", "/health", nil)
	req.Header.Set(RequestIDHeader, "my-custom-id")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get(RequestIDHeader) != "my-custom-id" {
		t.Fatal("expected custom request ID to be preserved")
	}
}

func TestCORSPreflight(t *testing.T) {
	_, r := newTestServer()
	req := httptest.NewRequest("OPTIONS", "/api/v1/ontologies", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("expected CORS headers on OPTIONS request")
	}
}
