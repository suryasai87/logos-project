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

package server

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestServer creates an MCPServer backed by in-memory stores with seed data.
func newTestServer(t *testing.T) *MCPServer {
	t.Helper()
	ctx := context.Background()
	ontStore := memory.NewOntologyStore()
	entityStore := memory.NewEntityStore(ontStore)
	tripleStore := memory.NewTripleStore()

	// Seed an ontology.
	ont := &model.Ontology{
		ID:        "test-ont-1",
		Name:      "Test Ontology",
		Namespace: "https://example.com/test",
		Version:   model.SemanticVersion{Major: 1, Minor: 0, Patch: 0},
		EntityTypes: []model.EntityType{
			{
				ID:       "patient",
				Name:     "Patient",
				PHILevel: model.PHIHigh,
				Properties: []model.Property{
					{ID: "ssn", Name: "SSN", DataType: model.DataTypeString, Sensitive: true, Required: true},
					{ID: "name", Name: "Name", DataType: model.DataTypeString, Required: true},
				},
				Tags: []string{"healthcare", "phi"},
			},
			{
				ID:       "encounter",
				Name:     "Encounter",
				PHILevel: model.PHIMedium,
				Properties: []model.Property{
					{ID: "date", Name: "Date", DataType: model.DataTypeDate, Required: true},
				},
			},
		},
	}
	require.NoError(t, ontStore.Create(ctx, ont))

	return NewMCPServer(ontStore, entityStore, tripleStore)
}

func TestInitializeHandshake(t *testing.T) {
	srv := newTestServer(t)

	params, _ := json.Marshal(InitializeParams{
		ProtocolVersion: "2024-11-05",
		ClientInfo:      ClientInfo{Name: "test-client", Version: "1.0.0"},
	})

	resp, err := srv.HandleJSONRPC(JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "initialize",
		Params:  params,
	})

	require.NoError(t, err)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(*InitializeResult)
	require.True(t, ok, "result should be *InitializeResult")
	assert.Equal(t, "2024-11-05", result.ProtocolVersion)
	assert.Equal(t, "logos-mcp-server", result.ServerInfo.Name)
	assert.NotNil(t, result.Capabilities.Tools)
	assert.NotNil(t, result.Capabilities.Resources)
}

func TestListToolsReturnsAll7(t *testing.T) {
	srv := newTestServer(t)

	resp, err := srv.HandleJSONRPC(JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "tools/list",
	})

	require.NoError(t, err)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(ListToolsResult)
	require.True(t, ok, "result should be ListToolsResult")
	assert.Len(t, result.Tools, 7, "expected 7 tools")

	// Verify all expected tool names are present.
	names := make(map[string]bool)
	for _, tool := range result.Tools {
		names[tool.Name] = true
	}
	expectedNames := []string{
		"logos_ontology_list",
		"logos_ontology_get",
		"logos_entity_search",
		"logos_sparql_query",
		"logos_graph_traverse",
		"logos_lineage",
		"logos_compliance_check",
	}
	for _, name := range expectedNames {
		assert.True(t, names[name], "missing tool: %s", name)
	}
}

func TestCallToolWithValidParams(t *testing.T) {
	srv := newTestServer(t)

	callParams, _ := json.Marshal(CallToolParams{
		Name:      "logos_ontology_get",
		Arguments: map[string]interface{}{"id": "test-ont-1"},
	})

	resp, err := srv.HandleJSONRPC(JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`3`),
		Method:  "tools/call",
		Params:  callParams,
	})

	require.NoError(t, err)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(*CallToolResult)
	require.True(t, ok, "result should be *CallToolResult")
	assert.False(t, result.IsError)
	assert.Len(t, result.Content, 1)
	assert.Equal(t, "text", result.Content[0].Type)
	assert.Contains(t, result.Content[0].Text, "test-ont-1")
	assert.Contains(t, result.Content[0].Text, "Test Ontology")
}

func TestCallToolComplianceCheck(t *testing.T) {
	srv := newTestServer(t)

	callParams, _ := json.Marshal(CallToolParams{
		Name: "logos_compliance_check",
		Arguments: map[string]interface{}{
			"ontology_id": "test-ont-1",
			"standard":    "HIPAA",
		},
	})

	resp, err := srv.HandleJSONRPC(JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`4`),
		Method:  "tools/call",
		Params:  callParams,
	})

	require.NoError(t, err)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(*CallToolResult)
	require.True(t, ok)
	assert.False(t, result.IsError)
	assert.Contains(t, result.Content[0].Text, "HIPAA")
}

func TestListResources(t *testing.T) {
	srv := newTestServer(t)

	resp, err := srv.HandleJSONRPC(JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`5`),
		Method:  "resources/list",
	})

	require.NoError(t, err)
	assert.Nil(t, resp.Error)

	result, ok := resp.Result.(ListResourcesResult)
	require.True(t, ok, "result should be ListResourcesResult")
	assert.Len(t, result.Resources, 2)

	uris := make(map[string]bool)
	for _, r := range result.Resources {
		uris[r.URI] = true
	}
	assert.True(t, uris["ontology://{id}"], "missing ontology resource")
	assert.True(t, uris["entity://{id}"], "missing entity resource")
}

func TestErrorHandlingUnknownTool(t *testing.T) {
	srv := newTestServer(t)

	callParams, _ := json.Marshal(CallToolParams{
		Name:      "nonexistent_tool",
		Arguments: map[string]interface{}{},
	})

	resp, err := srv.HandleJSONRPC(JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`6`),
		Method:  "tools/call",
		Params:  callParams,
	})

	assert.Error(t, err)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, CodeInternalError, resp.Error.Code)
	assert.Contains(t, resp.Error.Message, "unknown tool")
}

func TestErrorHandlingUnknownMethod(t *testing.T) {
	srv := newTestServer(t)

	resp, err := srv.HandleJSONRPC(JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`7`),
		Method:  "bogus/method",
	})

	assert.Error(t, err)
	assert.NotNil(t, resp.Error)
	assert.Equal(t, CodeMethodNotFound, resp.Error.Code)
	assert.Contains(t, resp.Error.Message, "bogus/method")
}
