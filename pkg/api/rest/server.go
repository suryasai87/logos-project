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
	"context"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/logos-project/logos/pkg/ontology/model"
)

// OntologyStore defines the persistence operations for ontologies.
type OntologyStore interface {
	List(ctx context.Context) ([]*model.Ontology, error)
	Get(ctx context.Context, id string) (*model.Ontology, error)
	Create(ctx context.Context, o *model.Ontology) error
	Update(ctx context.Context, o *model.Ontology) error
	Delete(ctx context.Context, id string) error
}

// AuditStore defines the persistence operations for audit trail queries.
type AuditStore interface {
	Query(ctx context.Context, filter AuditFilter) ([]AuditEntry, error)
}

// AuditFilter describes the query parameters for an audit trail search.
type AuditFilter struct {
	StartTime string `json:"start_time,omitempty"`
	EndTime   string `json:"end_time,omitempty"`
	User      string `json:"user,omitempty"`
	Action    string `json:"action,omitempty"`
}

// AuditEntry represents a single audit trail record.
type AuditEntry struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	User      string `json:"user"`
	Action    string `json:"action"`
	Resource  string `json:"resource"`
	Details   string `json:"details,omitempty"`
}

// Config holds configuration for the REST server.
type Config struct {
	CORS CORSConfig
}

// DefaultConfig returns a Config populated with sensible defaults.
func DefaultConfig() Config {
	return Config{
		CORS: DefaultCORSConfig(),
	}
}

// Server is the REST API server. It holds storage dependencies and exposes
// RegisterRoutes to mount all handlers on a gorilla/mux router.
type Server struct {
	ontologyStore OntologyStore
	auditStore    AuditStore
	config        Config
}

// NewServer creates a new Server with the given stores and configuration.
func NewServer(ontologyStore OntologyStore, auditStore AuditStore, cfg Config) *Server {
	return &Server{
		ontologyStore: ontologyStore,
		auditStore:    auditStore,
		config:        cfg,
	}
}

// RegisterRoutes mounts all API routes and middleware on the provided router.
func (s *Server) RegisterRoutes(r *mux.Router) {
	// Global middleware (applied outermost-first).
	r.Use(requestIDMiddleware)
	r.Use(loggingMiddleware)
	r.Use(recoveryMiddleware)
	r.Use(corsMiddleware(s.config.CORS))
	r.Use(contentTypeJSON)

	// Handle CORS preflight (OPTIONS) for all routes so the CORS middleware
	// can set the appropriate headers before mux rejects unmatched methods.
	r.PathPrefix("/").Methods("OPTIONS").HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	// Health endpoints (outside /api/v1 prefix).
	r.HandleFunc("/health", s.HealthCheck).Methods("GET")
	r.HandleFunc("/health/ready", s.ReadinessCheck).Methods("GET")

	// API v1 sub-router.
	api := r.PathPrefix("/api/v1").Subrouter()

	// Ontology CRUD.
	api.HandleFunc("/ontologies", s.ListOntologies).Methods("GET")
	api.HandleFunc("/ontologies", s.CreateOntology).Methods("POST")
	api.HandleFunc("/ontologies/{id}", s.GetOntology).Methods("GET")
	api.HandleFunc("/ontologies/{id}", s.UpdateOntology).Methods("PUT")
	api.HandleFunc("/ontologies/{id}", s.DeleteOntology).Methods("DELETE")
	api.HandleFunc("/ontologies/{id}/entities", s.ListEntityTypes).Methods("GET")
	api.HandleFunc("/ontologies/{id}/relationships", s.ListRelationshipTypes).Methods("GET")

	// SPARQL.
	api.HandleFunc("/sparql", s.ExecuteSPARQL).Methods("POST")

	// Governance & compliance.
	api.HandleFunc("/compliance/{ontology_id}", s.ComplianceCheck).Methods("GET")
	api.HandleFunc("/audit", s.QueryAuditTrail).Methods("GET")
	api.HandleFunc("/governance/summary", s.GovernanceSummary).Methods("GET")
}
