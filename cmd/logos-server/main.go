// Copyright 2024 The LOGOS Authors
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/logos-project/logos/internal/version"
	"github.com/logos-project/logos/pkg/api/rest"
	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
	"github.com/logos-project/logos/pkg/storage/memory"
)

//go:embed static
var staticFiles embed.FS

func main() {
	addr := envOrDefault("LOGOS_ADDR", ":8000")
	fmt.Printf("LOGOS server %s starting...\n", version.Short())

	ontoStore := memory.NewOntologyStore()
	loadSampleData(ontoStore)

	apiServer := rest.NewServer(
		&storeAdapter{s: ontoStore},
		&auditAdapter{},
		rest.DefaultConfig(),
	)

	router := mux.NewRouter()
	apiServer.RegisterRoutes(router)

	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		fmt.Println("No embedded UI, API-only mode")
	} else {
		fh := http.FileServer(http.FS(staticFS))
		router.PathPrefix("/").Handler(spaHandler{staticFS: staticFS, fileServer: fh})
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		fmt.Printf("Listening on %s\n", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	select {
	case sig := <-quit:
		fmt.Printf("\nReceived %s, shutting down...\n", sig)
	case err := <-errCh:
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	fmt.Println("Server stopped.")
}

type spaHandler struct {
	staticFS   fs.FS
	fileServer http.Handler
}

func (h spaHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if path == "/" {
		path = "index.html"
	} else if len(path) > 0 && path[0] == '/' {
		path = path[1:]
	}
	if _, err := fs.Stat(h.staticFS, path); err == nil {
		h.fileServer.ServeHTTP(w, r)
		return
	}
	r.URL.Path = "/"
	h.fileServer.ServeHTTP(w, r)
}

func loadSampleData(store *memory.OntologyStore) {
	ctx := context.Background()
	data, err := os.ReadFile("examples/healthcare/ontology.json")
	if err != nil {
		data, err = os.ReadFile("/app/examples/healthcare/ontology.json")
		if err != nil {
			fmt.Println("No sample data found, starting empty")
			return
		}
	}
	var onto model.Ontology
	if err := json.Unmarshal(data, &onto); err != nil {
		fmt.Printf("Warning: bad sample ontology: %v\n", err)
		return
	}
	if err := store.Create(ctx, &onto); err != nil {
		fmt.Printf("Warning: could not load sample: %v\n", err)
		return
	}
	fmt.Printf("Loaded: %s (v%s)\n", onto.Name, onto.Version.String())
}

type storeAdapter struct{ s *memory.OntologyStore }

func (a *storeAdapter) List(ctx context.Context) ([]*model.Ontology, error) {
	return a.s.List(ctx, storage.OntologyFilter{})
}
func (a *storeAdapter) Get(ctx context.Context, id string) (*model.Ontology, error) {
	return a.s.Get(ctx, id)
}
func (a *storeAdapter) Create(ctx context.Context, o *model.Ontology) error {
	return a.s.Create(ctx, o)
}
func (a *storeAdapter) Update(ctx context.Context, o *model.Ontology) error {
	return a.s.Update(ctx, o)
}
func (a *storeAdapter) Delete(ctx context.Context, id string) error {
	return a.s.Delete(ctx, id)
}

type auditAdapter struct{}

func (a *auditAdapter) Query(_ context.Context, _ rest.AuditFilter) ([]rest.AuditEntry, error) {
	return []rest.AuditEntry{}, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
