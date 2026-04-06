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
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/logos-project/logos/pkg/ontology/model"
)

// ListOntologies handles GET /api/v1/ontologies.
func (s *Server) ListOntologies(w http.ResponseWriter, r *http.Request) {
	ontologies, err := s.ontologyStore.List(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "failed to list ontologies: "+err.Error())
		return
	}
	JSON(w, http.StatusOK, ontologies)
}

// CreateOntology handles POST /api/v1/ontologies.
func (s *Server) CreateOntology(w http.ResponseWriter, r *http.Request) {
	var o model.Ontology
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	now := time.Now().UTC()
	o.CreatedAt = now
	o.UpdatedAt = now

	if err := o.Validate(); err != nil {
		Error(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return
	}

	if err := s.ontologyStore.Create(r.Context(), &o); err != nil {
		Error(w, http.StatusInternalServerError, "failed to create ontology: "+err.Error())
		return
	}

	JSON(w, http.StatusCreated, o)
}

// GetOntology handles GET /api/v1/ontologies/{id}.
func (s *Server) GetOntology(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	o, err := s.ontologyStore.Get(r.Context(), id)
	if err != nil {
		Error(w, http.StatusNotFound, "ontology not found: "+err.Error())
		return
	}
	JSON(w, http.StatusOK, o)
}

// UpdateOntology handles PUT /api/v1/ontologies/{id}.
func (s *Server) UpdateOntology(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var o model.Ontology
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	o.ID = id
	o.UpdatedAt = time.Now().UTC()

	if err := o.Validate(); err != nil {
		Error(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return
	}

	if err := s.ontologyStore.Update(r.Context(), &o); err != nil {
		Error(w, http.StatusInternalServerError, "failed to update ontology: "+err.Error())
		return
	}

	JSON(w, http.StatusOK, o)
}

// DeleteOntology handles DELETE /api/v1/ontologies/{id}.
func (s *Server) DeleteOntology(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := s.ontologyStore.Delete(r.Context(), id); err != nil {
		Error(w, http.StatusInternalServerError, "failed to delete ontology: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListEntityTypes handles GET /api/v1/ontologies/{id}/entities.
func (s *Server) ListEntityTypes(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	o, err := s.ontologyStore.Get(r.Context(), id)
	if err != nil {
		Error(w, http.StatusNotFound, "ontology not found: "+err.Error())
		return
	}
	JSON(w, http.StatusOK, o.EntityTypes)
}

// ListRelationshipTypes handles GET /api/v1/ontologies/{id}/relationships.
func (s *Server) ListRelationshipTypes(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	o, err := s.ontologyStore.Get(r.Context(), id)
	if err != nil {
		Error(w, http.StatusNotFound, "ontology not found: "+err.Error())
		return
	}
	JSON(w, http.StatusOK, o.RelTypes)
}
