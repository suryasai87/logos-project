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

//go:build e2e

package e2e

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

// e2eOntologyAdapter wraps memory.OntologyStore to satisfy rest.OntologyStore.
type e2eOntologyAdapter struct {
	store *memory.OntologyStore
}

func (a *e2eOntologyAdapter) List(ctx context.Context) ([]*model.Ontology, error) {
	return a.store.List(ctx, storage.OntologyFilter{})
}

func (a *e2eOntologyAdapter) Get(ctx context.Context, id string) (*model.Ontology, error) {
	return a.store.Get(ctx, id)
}

func (a *e2eOntologyAdapter) Create(ctx context.Context, o *model.Ontology) error {
	return a.store.Create(ctx, o)
}

func (a *e2eOntologyAdapter) Update(ctx context.Context, o *model.Ontology) error {
	return a.store.Update(ctx, o)
}

func (a *e2eOntologyAdapter) Delete(ctx context.Context, id string) error {
	return a.store.Delete(ctx, id)
}

// newE2EServer creates a full server stack for end-to-end testing.
func newE2EServer(t *testing.T) *httptest.Server {
	t.Helper()

	ontStore := memory.NewOntologyStore()
	adapter := &e2eOntologyAdapter{store: ontStore}

	srv := rest.NewServer(adapter, nil, rest.DefaultConfig())
	r := mux.NewRouter()
	srv.RegisterRoutes(r)

	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts
}

// TestFullWorkflow exercises the complete lifecycle:
//
//  1. Create an ontology with entity types
//  2. Verify entities are returned via the entities sub-resource
//  3. Run a SPARQL query against the ontology
//  4. Check compliance and verify findings
func TestFullWorkflow(t *testing.T) {
	ts := newE2EServer(t)

	// Step 1: Create an ontology with entity types and relationships.
	ontology := model.Ontology{
		ID:        "e2e-healthcare",
		Name:      "E2E Healthcare Ontology",
		Namespace: "urn:e2e:healthcare",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:       "patient",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{ID: "mrn", Name: "MRN", DataType: model.DataTypeString, Required: true, Sensitive: true},
					{ID: "name", Name: "Name", DataType: model.DataTypeString, Required: true, Sensitive: true},
					{ID: "dob", Name: "DateOfBirth", DataType: model.DataTypeDate, Sensitive: true},
				},
			},
			{
				ID:       "encounter",
				Name:     "Encounter",
				PHILevel: model.PHIMedium,
				Properties: []model.Property{
					{ID: "enc_id", Name: "EncounterID", DataType: model.DataTypeString, Required: true},
					{ID: "date", Name: "EncounterDate", DataType: model.DataTypeDateTime},
				},
			},
			{
				ID:   "medication",
				Name: "Medication",
				// No PHI level -- will trigger compliance warning.
				Properties: []model.Property{
					{ID: "ndc", Name: "NDC", DataType: model.DataTypeString, Required: true},
					{ID: "med_name", Name: "MedicationName", DataType: model.DataTypeString},
				},
			},
		},
		RelTypes: []model.RelationshipType{
			{
				ID:          "patient-encounter",
				Name:        "HasEncounter",
				SourceType:  "Patient",
				TargetType:  "Encounter",
				Cardinality: model.OneToMany,
				Traversable: true,
			},
		},
	}

	body, err := json.Marshal(ontology)
	require.NoError(t, err)

	resp, err := http.Post(ts.URL+"/api/v1/ontologies", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusCreated, resp.StatusCode, "ontology creation should succeed")

	// Step 2: List entities for the ontology.
	resp2, err := http.Get(ts.URL + fmt.Sprintf("/api/v1/ontologies/%s/entities", ontology.ID))
	require.NoError(t, err)
	defer resp2.Body.Close()
	require.Equal(t, http.StatusOK, resp2.StatusCode)

	var entities []model.EntityType
	require.NoError(t, json.NewDecoder(resp2.Body).Decode(&entities))
	assert.Len(t, entities, 3, "expected 3 entity types")

	// Step 3: Execute a SPARQL query.
	sparqlReq := rest.SPARQLRequest{
		OntologyID: ontology.ID,
		SPARQL:     "SELECT ?patient ?encounter WHERE { ?patient :hasEncounter ?encounter }",
	}
	sparqlBody, _ := json.Marshal(sparqlReq)
	resp3, err := http.Post(ts.URL+"/api/v1/sparql", "application/json", bytes.NewReader(sparqlBody))
	require.NoError(t, err)
	defer resp3.Body.Close()
	assert.Equal(t, http.StatusOK, resp3.StatusCode, "SPARQL endpoint should respond successfully")

	var sparqlResp rest.SPARQLResponse
	require.NoError(t, json.NewDecoder(resp3.Body).Decode(&sparqlResp))
	assert.NotEmpty(t, sparqlResp.SQL)

	// Step 4: Run compliance check.
	resp4, err := http.Get(ts.URL + fmt.Sprintf("/api/v1/compliance/%s", ontology.ID))
	require.NoError(t, err)
	defer resp4.Body.Close()
	assert.Equal(t, http.StatusOK, resp4.StatusCode)

	var compliance rest.ComplianceResult
	require.NoError(t, json.NewDecoder(resp4.Body).Decode(&compliance))
	assert.Equal(t, ontology.ID, compliance.OntologyID)

	// Medication has no PHI level, so we expect at least one issue.
	assert.False(t, compliance.Compliant, "ontology should not be fully compliant")
	assert.NotEmpty(t, compliance.Issues)

	// Verify health endpoint still works after all operations.
	resp5, err := http.Get(ts.URL + "/health")
	require.NoError(t, err)
	defer resp5.Body.Close()
	assert.Equal(t, http.StatusOK, resp5.StatusCode)
}
