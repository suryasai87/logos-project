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

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/logos-project/logos/pkg/api/rest"
	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
	"github.com/logos-project/logos/pkg/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memoryOntologyAdapter wraps memory.OntologyStore to satisfy the
// rest.OntologyStore interface (List without filter parameter).
type memoryOntologyAdapter struct {
	store *memory.OntologyStore
}

func (a *memoryOntologyAdapter) List(ctx context.Context) ([]*model.Ontology, error) {
	return a.store.List(ctx, storage.OntologyFilter{})
}

func (a *memoryOntologyAdapter) Get(ctx context.Context, id string) (*model.Ontology, error) {
	return a.store.Get(ctx, id)
}

func (a *memoryOntologyAdapter) Create(ctx context.Context, o *model.Ontology) error {
	return a.store.Create(ctx, o)
}

func (a *memoryOntologyAdapter) Update(ctx context.Context, o *model.Ontology) error {
	return a.store.Update(ctx, o)
}

func (a *memoryOntologyAdapter) Delete(ctx context.Context, id string) error {
	return a.store.Delete(ctx, id)
}

// newTestServer creates an httptest.Server backed by in-memory stores.
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	ontStore := memory.NewOntologyStore()
	adapter := &memoryOntologyAdapter{store: ontStore}

	srv := rest.NewServer(adapter, nil, rest.DefaultConfig())
	r := mux.NewRouter()
	srv.RegisterRoutes(r)

	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts
}

// makeOntologyJSON returns a valid ontology JSON body with the given id and name.
func makeOntologyJSON(id, name, namespace string) []byte {
	o := model.Ontology{
		ID:        id,
		Name:      name,
		Namespace: namespace,
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
	}
	data, _ := json.Marshal(o)
	return data
}

// makeHealthcareOntologyJSON returns an ontology with entity types that exercise
// compliance checks (some with PHI levels, some without).
func makeHealthcareOntologyJSON() []byte {
	o := model.Ontology{
		ID:        "healthcare-onto",
		Name:      "Healthcare Ontology",
		Namespace: "urn:healthcare",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:       "patient",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{ID: "name", Name: "name", DataType: model.DataTypeString, Sensitive: true},
				},
			},
			{
				ID:   "diagnosis",
				Name: "Diagnosis",
				// Intentionally missing PHI level to trigger compliance warning.
				Properties: []model.Property{
					{ID: "code", Name: "code", DataType: model.DataTypeString},
				},
			},
		},
	}
	data, _ := json.Marshal(o)
	return data
}

// ---------- Tests ----------

func TestCreateAndGetOntology(t *testing.T) {
	ts := newTestServer(t)

	body := makeOntologyJSON("test-1", "Test Ontology", "urn:test")

	// POST to create.
	resp, err := http.Post(ts.URL+"/api/v1/ontologies", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var created model.Ontology
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	assert.Equal(t, "test-1", created.ID)
	assert.Equal(t, "Test Ontology", created.Name)
	assert.Equal(t, "urn:test", created.Namespace)
	assert.False(t, created.CreatedAt.IsZero(), "CreatedAt should be set")
	assert.False(t, created.UpdatedAt.IsZero(), "UpdatedAt should be set")

	// GET it back.
	resp2, err := http.Get(ts.URL + "/api/v1/ontologies/test-1")
	require.NoError(t, err)
	defer resp2.Body.Close()
	assert.Equal(t, http.StatusOK, resp2.StatusCode)

	var fetched model.Ontology
	require.NoError(t, json.NewDecoder(resp2.Body).Decode(&fetched))
	assert.Equal(t, created.ID, fetched.ID)
	assert.Equal(t, created.Name, fetched.Name)
	assert.Equal(t, created.Namespace, fetched.Namespace)
	assert.Equal(t, created.Version, fetched.Version)
}

func TestListOntologies(t *testing.T) {
	ts := newTestServer(t)

	// Create 3 ontologies.
	for i := 1; i <= 3; i++ {
		body := makeOntologyJSON(
			fmt.Sprintf("onto-%d", i),
			fmt.Sprintf("Ontology %d", i),
			"urn:test",
		)
		resp, err := http.Post(ts.URL+"/api/v1/ontologies", "application/json", bytes.NewReader(body))
		require.NoError(t, err)
		resp.Body.Close()
		require.Equal(t, http.StatusCreated, resp.StatusCode)
	}

	// List all.
	resp, err := http.Get(ts.URL + "/api/v1/ontologies")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var list []*model.Ontology
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&list))
	assert.Len(t, list, 3, "expected 3 ontologies")
}

func TestSPARQLEndpoint(t *testing.T) {
	ts := newTestServer(t)

	// First create an ontology so the SPARQL endpoint has context.
	body := makeOntologyJSON("sparql-test", "SPARQL Test", "urn:sparql")
	resp, err := http.Post(ts.URL+"/api/v1/ontologies", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	resp.Body.Close()

	// POST a SPARQL query.
	sparqlReq := rest.SPARQLRequest{
		OntologyID: "sparql-test",
		SPARQL:     "SELECT ?s ?p ?o WHERE { ?s ?p ?o } LIMIT 10",
	}
	reqBody, _ := json.Marshal(sparqlReq)
	resp2, err := http.Post(ts.URL+"/api/v1/sparql", "application/json", bytes.NewReader(reqBody))
	require.NoError(t, err)
	defer resp2.Body.Close()
	assert.Equal(t, http.StatusOK, resp2.StatusCode)

	var sparqlResp rest.SPARQLResponse
	require.NoError(t, json.NewDecoder(resp2.Body).Decode(&sparqlResp))
	assert.NotEmpty(t, sparqlResp.SQL, "SQL field should be populated")
	assert.Equal(t, sparqlReq.SPARQL, sparqlResp.SPARQL, "SPARQL should be echoed back")
	assert.NotNil(t, sparqlResp.Results, "Results should not be nil")
}

func TestHealthEndpoint(t *testing.T) {
	ts := newTestServer(t)

	resp, err := http.Get(ts.URL + "/health")
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var health rest.HealthResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&health))
	assert.Equal(t, "ok", health.Status)
}

func TestComplianceEndpoint(t *testing.T) {
	ts := newTestServer(t)

	// Create a healthcare ontology with mixed PHI levels.
	body := makeHealthcareOntologyJSON()
	resp, err := http.Post(ts.URL+"/api/v1/ontologies", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode)

	// Check compliance.
	resp2, err := http.Get(ts.URL + "/api/v1/compliance/healthcare-onto")
	require.NoError(t, err)
	defer resp2.Body.Close()
	assert.Equal(t, http.StatusOK, resp2.StatusCode)

	var result rest.ComplianceResult
	require.NoError(t, json.NewDecoder(resp2.Body).Decode(&result))
	assert.Equal(t, "healthcare-onto", result.OntologyID)
	// Diagnosis entity has no PHI level, so compliance should flag it.
	assert.False(t, result.Compliant, "ontology with missing PHI levels should not be fully compliant")
	assert.NotEmpty(t, result.Issues, "expected at least one compliance issue")

	// Verify at least one issue mentions the Diagnosis entity.
	found := false
	for _, issue := range result.Issues {
		if issue.Entity == "Diagnosis" {
			found = true
			break
		}
	}
	assert.True(t, found, "expected a compliance issue for Diagnosis entity")
}
