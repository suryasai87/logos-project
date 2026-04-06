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

// Package main is a server-only entry point for LOGOS.
//
// It starts the HTTP server directly, bypassing the cobra CLI. This is
// intended for container / Databricks Apps deployments where a single
// binary should start serving immediately without subcommand dispatch.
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
)

func main() {
	addr := envOrDefault("LOGOS_ADDR", ":8080")

	fmt.Printf("LOGOS server %s starting...\n", version.Short())

	router := newServerRouter()

	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine.
	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("Listening on %s\n", addr)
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
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Graceful shutdown failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Server stopped.")
}

// newServerRouter builds the same API routes as the CLI serve command.
func newServerRouter() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok"}`)
	}).Methods(http.MethodGet)

	r.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ready"}`)
	}).Methods(http.MethodGet)

	api := r.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/version", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"version":%q,"commit":%q,"date":%q}`+"\n",
			version.Version, version.Commit, version.Date)
	}).Methods(http.MethodGet)

	// Ontology CRUD stubs.
	api.HandleFunc("/ontologies", stubJSON(http.StatusOK, `{"ontologies":[],"total":0}`)).Methods(http.MethodGet)
	api.HandleFunc("/ontologies", stubJSON(http.StatusCreated, `{"message":"ontology created (stub)"}`)).Methods(http.MethodPost)
	api.HandleFunc("/ontologies/{id}", stubJSON(http.StatusOK, `{"message":"ontology retrieved (stub)"}`)).Methods(http.MethodGet)
	api.HandleFunc("/ontologies/{id}", stubJSON(http.StatusOK, `{"message":"ontology updated (stub)"}`)).Methods(http.MethodPut)
	api.HandleFunc("/ontologies/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}).Methods(http.MethodDelete)

	// Validation stub.
	api.HandleFunc("/ontologies/{id}/validate", stubJSON(http.StatusOK, `{"valid":true,"errors":[]}`)).Methods(http.MethodPost)

	// SPARQL stub.
	api.HandleFunc("/sparql", stubJSON(http.StatusNotImplemented, `{"message":"SPARQL engine not yet implemented"}`)).Methods(http.MethodPost)

	return r
}

// stubJSON returns a handler that writes a fixed JSON response.
func stubJSON(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprintln(w, body)
	}
}

// envOrDefault reads an environment variable, returning a default if unset.
func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
