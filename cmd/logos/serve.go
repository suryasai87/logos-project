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

package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/logos-project/logos/internal/version"
	"github.com/spf13/cobra"
)

var (
	serveAddr       string
	serveConfigPath string
)

// serveCmd starts the LOGOS HTTP server.
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the LOGOS server",
	Long:  `Start the LOGOS HTTP API server with ontology management, SPARQL, and governance endpoints.`,
	RunE:  runServe,
}

func init() {
	serveCmd.Flags().StringVar(&serveAddr, "addr", ":8080", "Listen address (host:port)")
	serveCmd.Flags().StringVar(&serveConfigPath, "config", "", "Path to configuration file")
}

// runServe starts the HTTP server and blocks until a shutdown signal is received.
func runServe(cmd *cobra.Command, args []string) error {
	fmt.Printf("LOGOS %s starting...\n", version.Short())

	if serveConfigPath != "" {
		fmt.Printf("Loading configuration from %s\n", serveConfigPath)
		// TODO: load configuration via internal/config once implemented.
	}

	router := newRouter()

	srv := &http.Server{
		Addr:         serveAddr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine so we can listen for shutdown signals.
	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("Listening on %s\n", serveAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	// Block until SIGINT or SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		fmt.Printf("\nReceived %s, shutting down gracefully...\n", sig)
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}

	fmt.Println("Server stopped.")
	return nil
}

// newRouter builds the gorilla/mux router with all API routes registered.
func newRouter() *mux.Router {
	r := mux.NewRouter()

	// Health / readiness probes.
	r.HandleFunc("/healthz", healthHandler).Methods(http.MethodGet)
	r.HandleFunc("/readyz", readyHandler).Methods(http.MethodGet)

	// API v1 sub-router.
	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/version", versionHandler).Methods(http.MethodGet)

	// Ontology CRUD endpoints (stubs — handlers live in pkg/api/rest once implemented).
	api.HandleFunc("/ontologies", listOntologiesHandler).Methods(http.MethodGet)
	api.HandleFunc("/ontologies", createOntologyHandler).Methods(http.MethodPost)
	api.HandleFunc("/ontologies/{id}", getOntologyHandler).Methods(http.MethodGet)
	api.HandleFunc("/ontologies/{id}", updateOntologyHandler).Methods(http.MethodPut)
	api.HandleFunc("/ontologies/{id}", deleteOntologyHandler).Methods(http.MethodDelete)

	// Validation endpoint.
	api.HandleFunc("/ontologies/{id}/validate", validateOntologyHandler).Methods(http.MethodPost)

	// SPARQL query endpoint.
	api.HandleFunc("/sparql", sparqlHandler).Methods(http.MethodPost)

	return r
}

// ---------------------------------------------------------------------------
// Handler stubs — will delegate to service layer once wired up.
// ---------------------------------------------------------------------------

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status":"ok"}`)
}

func readyHandler(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"status":"ready"}`)
}

func versionHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"version":%q,"commit":%q,"date":%q}`+"\n",
		version.Version, version.Commit, version.Date)
}

func listOntologiesHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, `{"ontologies":[],"total":0}`)
}

func createOntologyHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintln(w, `{"message":"ontology created (stub)"}`)
}

func getOntologyHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id":%q,"message":"ontology retrieved (stub)"}`+"\n", vars["id"])
}

func updateOntologyHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id":%q,"message":"ontology updated (stub)"}`+"\n", vars["id"])
}

func deleteOntologyHandler(w http.ResponseWriter, r *http.Request) {
	_ = mux.Vars(r)
	w.WriteHeader(http.StatusNoContent)
}

func validateOntologyHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"id":%q,"valid":true,"errors":[]}`+"\n", vars["id"])
}

func sparqlHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotImplemented)
	fmt.Fprintln(w, `{"message":"SPARQL engine not yet implemented"}`)
}
