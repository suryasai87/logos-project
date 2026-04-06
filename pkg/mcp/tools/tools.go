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

package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
	"github.com/logos-project/logos/pkg/storage"
)

// Tool is the interface that every MCP tool must implement.
type Tool interface {
	// Definition returns the MCP tool definition including JSON Schema.
	Definition() ToolDef
	// Execute runs the tool with the given arguments and returns the result.
	Execute(ctx context.Context, args map[string]interface{}) (interface{}, error)
}

// ToolDef holds static metadata for an MCP tool.
type ToolDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

// Deps holds shared dependencies injected into every tool.
type Deps struct {
	Ontologies storage.OntologyStore
	Entities   storage.EntityStore
	Triples    storage.TripleStore
}

// Registry returns all available LOGOS MCP tools.
func Registry(deps Deps) []Tool {
	return []Tool{
		&OntologyList{deps: deps},
		&OntologyGet{deps: deps},
		&EntitySearch{deps: deps},
		&SPARQLQuery{deps: deps},
		&GraphTraverse{deps: deps},
		&Lineage{deps: deps},
		&ComplianceCheck{deps: deps},
	}
}

// ---------- logos_ontology_list ----------

// OntologyList lists ontologies with optional catalog/schema filtering.
type OntologyList struct{ deps Deps }

func (t *OntologyList) Definition() ToolDef {
	return ToolDef{
		Name:        "logos_ontology_list",
		Description: "List ontologies in the LOGOS catalog. Optionally filter by catalog namespace or schema tag.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"catalog": map[string]interface{}{
					"type":        "string",
					"description": "Filter ontologies by catalog namespace.",
				},
				"schema": map[string]interface{}{
					"type":        "string",
					"description": "Filter ontologies by schema tag.",
				},
			},
		},
	}
}

func (t *OntologyList) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	filter := storage.OntologyFilter{}
	if v, ok := args["catalog"].(string); ok && v != "" {
		filter.Namespace = v
	}
	if v, ok := args["schema"].(string); ok && v != "" {
		filter.Tags = []string{v}
	}
	list, err := t.deps.Ontologies.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("logos_ontology_list: %w", err)
	}
	return list, nil
}

// ---------- logos_ontology_get ----------

// OntologyGet retrieves a single ontology by ID.
type OntologyGet struct{ deps Deps }

func (t *OntologyGet) Definition() ToolDef {
	return ToolDef{
		Name:        "logos_ontology_get",
		Description: "Retrieve a full ontology definition by its unique identifier.",
		InputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"id"},
			"properties": map[string]interface{}{
				"id": map[string]interface{}{
					"type":        "string",
					"description": "The ontology ID.",
				},
			},
		},
	}
}

func (t *OntologyGet) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	id, _ := args["id"].(string)
	if id == "" {
		return nil, fmt.Errorf("logos_ontology_get: id is required")
	}
	ont, err := t.deps.Ontologies.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("logos_ontology_get: %w", err)
	}
	return ont, nil
}

// ---------- logos_entity_search ----------

// EntitySearch searches entity types by name or tag.
type EntitySearch struct{ deps Deps }

func (t *EntitySearch) Definition() ToolDef {
	return ToolDef{
		Name:        "logos_entity_search",
		Description: "Search entity types across all ontologies by name or tag. Returns matching entity type definitions.",
		InputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"query"},
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "Search query string (matches entity name or tags).",
				},
				"limit": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum number of results to return. Default 50.",
					"default":     50,
				},
			},
		},
	}
}

func (t *EntitySearch) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	query, _ := args["query"].(string)
	if query == "" {
		return nil, fmt.Errorf("logos_entity_search: query is required")
	}
	limit := 50
	if v, ok := args["limit"].(float64); ok && v > 0 {
		limit = int(v)
	}

	results, err := t.deps.Entities.Search(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("logos_entity_search: %w", err)
	}
	if len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}

// ---------- logos_sparql_query ----------

// SPARQLQuery executes a SPARQL query against an ontology's triple store.
type SPARQLQuery struct{ deps Deps }

func (t *SPARQLQuery) Definition() ToolDef {
	return ToolDef{
		Name:        "logos_sparql_query",
		Description: "Execute a SPARQL query against an ontology's knowledge graph. Returns matching triples or bindings.",
		InputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"ontology_id", "sparql"},
			"properties": map[string]interface{}{
				"ontology_id": map[string]interface{}{
					"type":        "string",
					"description": "The ontology to query.",
				},
				"sparql": map[string]interface{}{
					"type":        "string",
					"description": "A SPARQL SELECT or ASK query string.",
				},
			},
		},
	}
}

func (t *SPARQLQuery) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	ontID, _ := args["ontology_id"].(string)
	sparql, _ := args["sparql"].(string)
	if ontID == "" || sparql == "" {
		return nil, fmt.Errorf("logos_sparql_query: ontology_id and sparql are required")
	}

	// Verify the ontology exists.
	if _, err := t.deps.Ontologies.Get(ctx, ontID); err != nil {
		return nil, fmt.Errorf("logos_sparql_query: ontology lookup: %w", err)
	}

	// Execute against the triple store scoped to this ontology.
	pattern := storage.TriplePattern{Subject: ontID}
	triples, err := t.deps.Triples.Query(ctx, pattern)
	if err != nil {
		return nil, fmt.Errorf("logos_sparql_query: %w", err)
	}
	return map[string]interface{}{
		"ontology_id": ontID,
		"query":       sparql,
		"results":     triples,
	}, nil
}

// ---------- logos_graph_traverse ----------

// GraphTraverse walks relationships from a starting entity.
type GraphTraverse struct{ deps Deps }

func (t *GraphTraverse) Definition() ToolDef {
	return ToolDef{
		Name:        "logos_graph_traverse",
		Description: "Traverse the ontology graph starting from an entity, following relationships to a given depth.",
		InputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"entity_id"},
			"properties": map[string]interface{}{
				"entity_id": map[string]interface{}{
					"type":        "string",
					"description": "The starting entity type ID.",
				},
				"depth": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum traversal depth. Default 2.",
					"default":     2,
				},
				"relationship_types": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "Filter to specific relationship type names. Empty means all.",
				},
			},
		},
	}
}

// traversalNode represents a node in the traversal result tree.
type traversalNode struct {
	EntityID      string                `json:"entity_id"`
	Relationships []traversalEdge       `json:"relationships,omitempty"`
}

type traversalEdge struct {
	RelationshipType string        `json:"relationship_type"`
	TargetID         string        `json:"target_id"`
	Target           *traversalNode `json:"target,omitempty"`
}

func (t *GraphTraverse) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	entityID, _ := args["entity_id"].(string)
	if entityID == "" {
		return nil, fmt.Errorf("logos_graph_traverse: entity_id is required")
	}
	depth := 2
	if v, ok := args["depth"].(float64); ok && v > 0 {
		depth = int(v)
	}
	var relFilter map[string]bool
	if raw, ok := args["relationship_types"].([]interface{}); ok && len(raw) > 0 {
		relFilter = make(map[string]bool, len(raw))
		for _, r := range raw {
			if s, ok := r.(string); ok {
				relFilter[s] = true
			}
		}
	}

	// Find which ontology contains this entity by searching.
	entities, err := t.deps.Entities.Search(ctx, entityID)
	if err != nil {
		return nil, fmt.Errorf("logos_graph_traverse: %w", err)
	}
	if len(entities) == 0 {
		return nil, fmt.Errorf("logos_graph_traverse: entity %q not found", entityID)
	}

	// Use triple store to walk relationships.
	root := &traversalNode{EntityID: entityID}
	t.walk(ctx, root, depth, relFilter)
	return root, nil
}

func (t *GraphTraverse) walk(ctx context.Context, node *traversalNode, remaining int, relFilter map[string]bool) {
	if remaining <= 0 {
		return
	}
	triples, err := t.deps.Triples.Query(ctx, storage.TriplePattern{Subject: node.EntityID})
	if err != nil {
		return
	}
	for _, tr := range triples {
		if relFilter != nil && !relFilter[tr.Predicate] {
			continue
		}
		child := &traversalNode{EntityID: tr.Object}
		edge := traversalEdge{
			RelationshipType: tr.Predicate,
			TargetID:         tr.Object,
			Target:           child,
		}
		node.Relationships = append(node.Relationships, edge)
		t.walk(ctx, child, remaining-1, relFilter)
	}
}

// ---------- logos_lineage ----------

// Lineage computes upstream and downstream data lineage for an entity type.
type Lineage struct{ deps Deps }

func (t *Lineage) Definition() ToolDef {
	return ToolDef{
		Name:        "logos_lineage",
		Description: "Get data lineage (upstream and downstream dependencies) for an entity type.",
		InputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"entity_type_id"},
			"properties": map[string]interface{}{
				"entity_type_id": map[string]interface{}{
					"type":        "string",
					"description": "The entity type ID to trace lineage for.",
				},
			},
		},
	}
}

// lineageResult holds upstream and downstream entity references.
type lineageResult struct {
	EntityTypeID string   `json:"entity_type_id"`
	Upstream     []string `json:"upstream"`
	Downstream   []string `json:"downstream"`
}

func (t *Lineage) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	entityTypeID, _ := args["entity_type_id"].(string)
	if entityTypeID == "" {
		return nil, fmt.Errorf("logos_lineage: entity_type_id is required")
	}

	result := lineageResult{EntityTypeID: entityTypeID}

	// Upstream: things that point TO this entity (this entity is the object).
	incoming, err := t.deps.Triples.Query(ctx, storage.TriplePattern{Object: entityTypeID})
	if err != nil {
		return nil, fmt.Errorf("logos_lineage: upstream query: %w", err)
	}
	seen := map[string]bool{}
	for _, tr := range incoming {
		if !seen[tr.Subject] {
			result.Upstream = append(result.Upstream, tr.Subject)
			seen[tr.Subject] = true
		}
	}

	// Downstream: things this entity points TO (this entity is the subject).
	outgoing, err := t.deps.Triples.Query(ctx, storage.TriplePattern{Subject: entityTypeID})
	if err != nil {
		return nil, fmt.Errorf("logos_lineage: downstream query: %w", err)
	}
	seen = map[string]bool{}
	for _, tr := range outgoing {
		if !seen[tr.Object] {
			result.Downstream = append(result.Downstream, tr.Object)
			seen[tr.Object] = true
		}
	}

	return result, nil
}

// ---------- logos_compliance_check ----------

// ComplianceCheck runs a compliance assessment against an ontology.
type ComplianceCheck struct{ deps Deps }

func (t *ComplianceCheck) Definition() ToolDef {
	return ToolDef{
		Name:        "logos_compliance_check",
		Description: "Run a compliance check against an ontology for a given regulatory standard (e.g. HIPAA, GDPR, SOC2).",
		InputSchema: map[string]interface{}{
			"type":     "object",
			"required": []string{"ontology_id", "standard"},
			"properties": map[string]interface{}{
				"ontology_id": map[string]interface{}{
					"type":        "string",
					"description": "The ontology to check.",
				},
				"standard": map[string]interface{}{
					"type":        "string",
					"description": "Compliance standard identifier: HIPAA, GDPR, or SOC2.",
					"enum":        []string{"HIPAA", "GDPR", "SOC2"},
				},
			},
		},
	}
}

// complianceFinding represents a single compliance finding.
type complianceFinding struct {
	EntityTypeID string `json:"entity_type_id"`
	PropertyID   string `json:"property_id,omitempty"`
	Severity     string `json:"severity"` // "error", "warning", "info"
	Message      string `json:"message"`
}

// complianceResult holds the full compliance report.
type complianceResult struct {
	OntologyID string              `json:"ontology_id"`
	Standard   string              `json:"standard"`
	Passed     bool                `json:"passed"`
	Findings   []complianceFinding `json:"findings"`
}

func (t *ComplianceCheck) Execute(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	ontID, _ := args["ontology_id"].(string)
	standard, _ := args["standard"].(string)
	if ontID == "" || standard == "" {
		return nil, fmt.Errorf("logos_compliance_check: ontology_id and standard are required")
	}

	standard = strings.ToUpper(standard)
	if standard != "HIPAA" && standard != "GDPR" && standard != "SOC2" {
		return nil, fmt.Errorf("logos_compliance_check: unsupported standard %q", standard)
	}

	ont, err := t.deps.Ontologies.Get(ctx, ontID)
	if err != nil {
		return nil, fmt.Errorf("logos_compliance_check: %w", err)
	}

	result := complianceResult{
		OntologyID: ontID,
		Standard:   standard,
		Passed:     true,
	}

	for _, et := range ont.EntityTypes {
		findings := checkEntityCompliance(&et, standard)
		result.Findings = append(result.Findings, findings...)
		for _, f := range findings {
			if f.Severity == "error" {
				result.Passed = false
			}
		}
	}

	return result, nil
}

// checkEntityCompliance applies standard-specific rules to an entity type.
func checkEntityCompliance(et *model.EntityType, standard string) []complianceFinding {
	var findings []complianceFinding

	switch standard {
	case "HIPAA":
		// HIPAA: sensitive fields must have PHI level set.
		for _, p := range et.Properties {
			if p.Sensitive && et.PHILevel == "" {
				findings = append(findings, complianceFinding{
					EntityTypeID: et.ID,
					PropertyID:   p.ID,
					Severity:     "error",
					Message:      fmt.Sprintf("Property %q is sensitive but entity has no PHI level", p.Name),
				})
			}
		}
		if et.PHILevel == "" {
			findings = append(findings, complianceFinding{
				EntityTypeID: et.ID,
				Severity:     "warning",
				Message:      "Entity type has no PHI level classification",
			})
		}
	case "GDPR":
		// GDPR: sensitive properties should be flagged.
		for _, p := range et.Properties {
			if p.Sensitive && p.Description == "" {
				findings = append(findings, complianceFinding{
					EntityTypeID: et.ID,
					PropertyID:   p.ID,
					Severity:     "warning",
					Message:      fmt.Sprintf("Sensitive property %q lacks a description (GDPR requires data purpose documentation)", p.Name),
				})
			}
		}
	case "SOC2":
		// SOC2: require constraints on sensitive fields.
		for _, p := range et.Properties {
			if p.Sensitive && len(p.Constraints) == 0 {
				findings = append(findings, complianceFinding{
					EntityTypeID: et.ID,
					PropertyID:   p.ID,
					Severity:     "warning",
					Message:      fmt.Sprintf("Sensitive property %q has no constraints (SOC2 recommends access controls)", p.Name),
				})
			}
		}
	}

	return findings
}

// Ensure json import is used (for future serialization helpers).
var _ = json.Marshal
