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
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/mux"
	"github.com/logos-project/logos/pkg/mcp/resources"
	"github.com/logos-project/logos/pkg/mcp/tools"
	"github.com/logos-project/logos/pkg/storage"
)

// MCPServer implements the Model Context Protocol over HTTP with SSE transport.
type MCPServer struct {
	tools       []tools.Tool
	resources   []resources.Resource
	mu          sync.RWMutex
	initialized bool
}

// NewMCPServer creates a new MCP server wired to the given storage backends.
func NewMCPServer(
	ontologies storage.OntologyStore,
	entities storage.EntityStore,
	triples storage.TripleStore,
) *MCPServer {
	toolDeps := tools.Deps{
		Ontologies: ontologies,
		Entities:   entities,
		Triples:    triples,
	}
	resDeps := resources.Deps{
		Ontologies: ontologies,
		Entities:   entities,
	}
	return &MCPServer{
		tools:     tools.Registry(toolDeps),
		resources: resources.Registry(resDeps),
	}
}

// RegisterRoutes mounts the MCP endpoints on the given router under /mcp.
func (s *MCPServer) RegisterRoutes(r *mux.Router) {
	sub := r.PathPrefix("/mcp").Subrouter()
	sub.HandleFunc("/sse", s.ServeSSE).Methods(http.MethodGet)
	sub.HandleFunc("/message", s.handleMessage).Methods(http.MethodPost)
}

// ServeSSE handles Server-Sent Events transport for MCP. The client connects
// via GET and receives a stream of SSE events. Each event contains a JSON-RPC
// response to a previously submitted request.
func (s *MCPServer) ServeSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Send the endpoint URI so the client knows where to POST messages.
	fmt.Fprintf(w, "event: endpoint\ndata: /mcp/message\n\n")
	flusher.Flush()

	// Keep the connection open until the client disconnects.
	<-r.Context().Done()
}

// handleMessage accepts a JSON-RPC 2.0 POST, dispatches it, and returns the
// response synchronously. In a full SSE implementation the response would be
// pushed to the event stream; here we support the simpler HTTP request/response
// pattern that most MCP clients use.
func (s *MCPServer) handleMessage(w http.ResponseWriter, r *http.Request) {
	var req JSONRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, JSONRPCResponse{
			Jsonrpc: "2.0",
			Error:   &MCPError{Code: CodeParseError, Message: "invalid JSON"},
		})
		return
	}

	resp, err := s.HandleJSONRPC(req)
	if err != nil {
		log.Printf("MCP handler error: method=%s err=%v", req.Method, err)
	}
	writeJSON(w, http.StatusOK, resp)
}

// HandleJSONRPC dispatches a single JSON-RPC 2.0 request and returns the
// response. This is the core protocol handler.
func (s *MCPServer) HandleJSONRPC(req JSONRPCRequest) (JSONRPCResponse, error) {
	resp := JSONRPCResponse{
		Jsonrpc: "2.0",
		ID:      req.ID,
	}

	switch req.Method {
	case "initialize":
		result, err := s.handleInitialize(req.Params)
		if err != nil {
			resp.Error = &MCPError{Code: CodeInvalidParams, Message: err.Error()}
			return resp, err
		}
		resp.Result = result

	case "initialized":
		// Notification — no response required but we acknowledge.
		s.mu.Lock()
		s.initialized = true
		s.mu.Unlock()
		resp.Result = map[string]interface{}{}

	case "tools/list":
		resp.Result = s.handleListTools()

	case "tools/call":
		result, err := s.handleCallTool(req.Params)
		if err != nil {
			resp.Error = &MCPError{Code: CodeInternalError, Message: err.Error()}
			return resp, err
		}
		resp.Result = result

	case "resources/list":
		resp.Result = s.handleListResources()

	case "resources/read":
		result, err := s.handleReadResource(req.Params)
		if err != nil {
			resp.Error = &MCPError{Code: CodeInternalError, Message: err.Error()}
			return resp, err
		}
		resp.Result = result

	default:
		resp.Error = &MCPError{
			Code:    CodeMethodNotFound,
			Message: fmt.Sprintf("unknown method: %s", req.Method),
		}
		return resp, fmt.Errorf("unknown method: %s", req.Method)
	}

	return resp, nil
}

// ---------- method handlers ----------

func (s *MCPServer) handleInitialize(params json.RawMessage) (*InitializeResult, error) {
	var p InitializeParams
	if params != nil {
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("invalid initialize params: %w", err)
		}
	}

	return &InitializeResult{
		ProtocolVersion: "2024-11-05",
		Capabilities: ServerCaps{
			Tools:     &ToolsCap{ListChanged: false},
			Resources: &ResourcesCap{Subscribe: false, ListChanged: false},
		},
		ServerInfo: ServerInfo{
			Name:    "logos-mcp-server",
			Version: "0.1.0",
		},
	}, nil
}

func (s *MCPServer) handleListTools() ListToolsResult {
	defs := make([]ToolDefinition, 0, len(s.tools))
	for _, t := range s.tools {
		d := t.Definition()
		defs = append(defs, ToolDefinition{
			Name:        d.Name,
			Description: d.Description,
			InputSchema: d.InputSchema,
		})
	}
	return ListToolsResult{Tools: defs}
}

func (s *MCPServer) handleCallTool(params json.RawMessage) (*CallToolResult, error) {
	var p CallToolParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, fmt.Errorf("invalid tool call params: %w", err)
	}

	for _, t := range s.tools {
		if t.Definition().Name == p.Name {
			result, err := t.Execute(context.Background(), p.Arguments)
			if err != nil {
				return &CallToolResult{
					Content: []ContentBlock{{Type: "text", Text: err.Error()}},
					IsError: true,
				}, nil
			}
			data, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return nil, fmt.Errorf("marshal tool result: %w", err)
			}
			return &CallToolResult{
				Content: []ContentBlock{{Type: "text", Text: string(data)}},
			}, nil
		}
	}

	return nil, fmt.Errorf("unknown tool: %s", p.Name)
}

func (s *MCPServer) handleListResources() ListResourcesResult {
	defs := make([]ResourceDefinition, 0, len(s.resources))
	for _, res := range s.resources {
		d := res.Definition()
		defs = append(defs, ResourceDefinition{
			URI:         d.URI,
			Name:        d.Name,
			Description: d.Description,
			MimeType:    d.MimeType,
		})
	}
	return ListResourcesResult{Resources: defs}
}

func (s *MCPServer) handleReadResource(params json.RawMessage) (*ReadResourceResult, error) {
	var p ReadResourceParams
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, fmt.Errorf("invalid resource read params: %w", err)
	}

	for _, res := range s.resources {
		if res.Match(p.URI) {
			text, err := res.Read(context.Background(), p.URI)
			if err != nil {
				return nil, err
			}
			d := res.Definition()
			return &ReadResourceResult{
				Contents: []ResourceContent{{
					URI:      p.URI,
					MimeType: d.MimeType,
					Text:     text,
				}},
			}, nil
		}
	}

	return nil, fmt.Errorf("no resource matches URI: %s", p.URI)
}

// ---------- helpers ----------

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}
