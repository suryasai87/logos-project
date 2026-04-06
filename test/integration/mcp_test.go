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
	"encoding/json"
	"testing"

	mcpserver "github.com/logos-project/logos/pkg/mcp/server"
	"github.com/logos-project/logos/pkg/storage/memory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestMCPServer creates an MCP server backed by in-memory stores.
func newTestMCPServer(t *testing.T) *mcpserver.MCPServer {
	t.Helper()

	ontStore := memory.NewOntologyStore()
	entStore := memory.NewEntityStore(ontStore)
	tripleStore := memory.NewTripleStore()

	return mcpserver.NewMCPServer(ontStore, entStore, tripleStore)
}

// sendJSONRPC is a helper that sends a JSON-RPC request and returns the response.
func sendJSONRPC(t *testing.T, srv *mcpserver.MCPServer, method string, params interface{}) mcpserver.JSONRPCResponse {
	t.Helper()

	var rawParams json.RawMessage
	if params != nil {
		data, err := json.Marshal(params)
		require.NoError(t, err)
		rawParams = data
	}

	req := mcpserver.JSONRPCRequest{
		Jsonrpc: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  method,
		Params:  rawParams,
	}

	resp, err := srv.HandleJSONRPC(req)
	require.NoError(t, err)
	return resp
}

func TestMCPInitialize(t *testing.T) {
	srv := newTestMCPServer(t)

	params := mcpserver.InitializeParams{
		ProtocolVersion: "2024-11-05",
		ClientInfo: mcpserver.ClientInfo{
			Name:    "test-client",
			Version: "1.0.0",
		},
	}

	resp := sendJSONRPC(t, srv, "initialize", params)
	require.Nil(t, resp.Error, "initialize should not return an error")
	require.NotNil(t, resp.Result)

	// Decode the result into InitializeResult.
	data, err := json.Marshal(resp.Result)
	require.NoError(t, err)

	var result mcpserver.InitializeResult
	require.NoError(t, json.Unmarshal(data, &result))

	assert.Equal(t, "2024-11-05", result.ProtocolVersion)
	assert.Equal(t, "logos-mcp-server", result.ServerInfo.Name)
	assert.Equal(t, "0.1.0", result.ServerInfo.Version)
	assert.NotNil(t, result.Capabilities.Tools, "server should advertise tools capability")
	assert.NotNil(t, result.Capabilities.Resources, "server should advertise resources capability")
}

func TestMCPListTools(t *testing.T) {
	srv := newTestMCPServer(t)

	resp := sendJSONRPC(t, srv, "tools/list", nil)
	require.Nil(t, resp.Error)
	require.NotNil(t, resp.Result)

	// Decode the result into ListToolsResult.
	data, err := json.Marshal(resp.Result)
	require.NoError(t, err)

	var result mcpserver.ListToolsResult
	require.NoError(t, json.Unmarshal(data, &result))

	// Registry returns exactly 7 tools.
	assert.Len(t, result.Tools, 7, "expected 7 registered MCP tools")

	// Verify expected tool names are present.
	expectedTools := map[string]bool{
		"logos_ontology_list":    false,
		"logos_ontology_get":     false,
		"logos_entity_search":    false,
		"logos_sparql_query":     false,
		"logos_graph_traverse":   false,
		"logos_lineage":          false,
		"logos_compliance_check": false,
	}
	for _, tool := range result.Tools {
		if _, ok := expectedTools[tool.Name]; ok {
			expectedTools[tool.Name] = true
		}
	}
	for name, found := range expectedTools {
		assert.True(t, found, "expected tool %q to be registered", name)
	}
}

func TestMCPCallTool(t *testing.T) {
	srv := newTestMCPServer(t)

	// Call logos_ontology_list with no arguments (should return empty list).
	params := mcpserver.CallToolParams{
		Name:      "logos_ontology_list",
		Arguments: map[string]interface{}{},
	}

	resp := sendJSONRPC(t, srv, "tools/call", params)
	require.Nil(t, resp.Error, "tools/call should not return a protocol error")
	require.NotNil(t, resp.Result)

	// Decode the result into CallToolResult.
	data, err := json.Marshal(resp.Result)
	require.NoError(t, err)

	var result mcpserver.CallToolResult
	require.NoError(t, json.Unmarshal(data, &result))

	assert.False(t, result.IsError, "tool call should not be an error")
	assert.NotEmpty(t, result.Content, "tool result should have at least one content block")
	assert.Equal(t, "text", result.Content[0].Type, "content block should be text type")
}

func TestMCPListResources(t *testing.T) {
	srv := newTestMCPServer(t)

	resp := sendJSONRPC(t, srv, "resources/list", nil)
	require.Nil(t, resp.Error)
	require.NotNil(t, resp.Result)

	// Decode the result into ListResourcesResult.
	data, err := json.Marshal(resp.Result)
	require.NoError(t, err)

	var result mcpserver.ListResourcesResult
	require.NoError(t, json.Unmarshal(data, &result))

	// Registry returns 2 resource templates: ontology://{id} and entity://{id}.
	assert.Len(t, result.Resources, 2, "expected 2 resource templates")

	uris := make([]string, len(result.Resources))
	for i, r := range result.Resources {
		uris[i] = r.URI
	}
	assert.Contains(t, uris, "ontology://{id}")
	assert.Contains(t, uris, "entity://{id}")
}
