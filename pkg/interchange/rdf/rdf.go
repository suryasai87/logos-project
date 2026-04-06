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

// Package rdf provides N-Triples and JSON-LD serialization for LOGOS ontologies.
package rdf

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// Triple represents an RDF triple with an optional named graph.
type Triple struct {
	Subject   string `json:"subject"`
	Predicate string `json:"predicate"`
	Object    string `json:"object"`
	Graph     string `json:"graph,omitempty"`
}

// Namespace constants.
const (
	nsOWL  = "http://www.w3.org/2002/07/owl#"
	nsRDF  = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
	nsRDFS = "http://www.w3.org/2000/01/rdf-schema#"
	nsXSD  = "http://www.w3.org/2001/XMLSchema#"
)

// ToNTriples serializes a slice of triples to N-Triples format.
func ToNTriples(triples []Triple) []byte {
	var buf bytes.Buffer
	for _, t := range triples {
		if t.Graph != "" {
			// N-Quads format
			fmt.Fprintf(&buf, "<%s> <%s> %s <%s> .\n", t.Subject, t.Predicate, formatObject(t.Object), t.Graph)
		} else {
			fmt.Fprintf(&buf, "<%s> <%s> %s .\n", t.Subject, t.Predicate, formatObject(t.Object))
		}
	}
	return buf.Bytes()
}

// FromNTriples parses N-Triples data into a slice of Triple values.
func FromNTriples(data []byte) ([]Triple, error) {
	var triples []Triple
	scanner := bufio.NewScanner(bytes.NewReader(data))
	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		triple, err := parseNTripleLine(line)
		if err != nil {
			return nil, fmt.Errorf("rdf: line %d: %w", lineNum, err)
		}
		triples = append(triples, triple)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("rdf: scanner: %w", err)
	}
	return triples, nil
}

// ToJSONLD converts a LOGOS ontology to a JSON-LD document.
func ToJSONLD(onto *model.Ontology) ([]byte, error) {
	if onto == nil {
		return nil, fmt.Errorf("rdf: ontology is nil")
	}

	base := onto.Namespace
	if base == "" {
		base = "http://logos-project.org/ontology/" + onto.ID
	}

	doc := map[string]interface{}{
		"@context": map[string]interface{}{
			"owl":  nsOWL,
			"rdf":  nsRDF,
			"rdfs": nsRDFS,
			"xsd":  nsXSD,
		},
		"@id":   base,
		"@type": "owl:Ontology",
	}

	var graph []interface{}

	// EntityTypes as owl:Class
	for _, et := range onto.EntityTypes {
		classNode := map[string]interface{}{
			"@id":   base + "#" + et.Name,
			"@type": "owl:Class",
		}
		if et.Description != "" {
			classNode["rdfs:comment"] = et.Description
		}
		if len(et.SuperTypes) > 0 {
			var supers []map[string]string
			for _, s := range et.SuperTypes {
				supers = append(supers, map[string]string{"@id": base + "#" + s})
			}
			classNode["rdfs:subClassOf"] = supers
		}
		graph = append(graph, classNode)

		// Properties
		for _, prop := range et.Properties {
			propNode := map[string]interface{}{
				"@id":         base + "#" + prop.Name,
				"@type":       "owl:DatatypeProperty",
				"rdfs:domain": map[string]string{"@id": base + "#" + et.Name},
				"rdfs:range":  map[string]string{"@id": dataTypeToXSD(prop.DataType)},
			}
			graph = append(graph, propNode)
		}
	}

	// RelationshipTypes as owl:ObjectProperty
	for _, rt := range onto.RelTypes {
		propNode := map[string]interface{}{
			"@id":         base + "#" + rt.Name,
			"@type":       "owl:ObjectProperty",
			"rdfs:domain": map[string]string{"@id": base + "#" + rt.SourceType},
			"rdfs:range":  map[string]string{"@id": base + "#" + rt.TargetType},
		}
		graph = append(graph, propNode)
	}

	doc["@graph"] = graph

	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("rdf: json marshal: %w", err)
	}
	return data, nil
}

// FromJSONLD parses a JSON-LD document into a LOGOS ontology.
func FromJSONLD(data []byte) (*model.Ontology, error) {
	var doc map[string]interface{}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("rdf: json unmarshal: %w", err)
	}

	onto := &model.Ontology{}

	// Extract ontology IRI
	if id, ok := doc["@id"].(string); ok {
		onto.ID = iriLocalName(id)
		onto.Name = iriLocalName(id)
		onto.Namespace = id
	}

	// Parse @graph
	graphRaw, ok := doc["@graph"]
	if !ok {
		return onto, nil
	}
	graphArr, ok := graphRaw.([]interface{})
	if !ok {
		return onto, nil
	}

	// First pass: collect classes and object properties
	propDomains := make(map[string]string) // propIRI -> domainClassIRI
	propRanges := make(map[string]string)  // propIRI -> rangeIRI
	var dtPropIRIs []string
	var objPropIRIs []string

	classMap := make(map[string]*model.EntityType)

	for _, item := range graphArr {
		node, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		nodeID, _ := node["@id"].(string)
		nodeType, _ := node["@type"].(string)

		switch nodeType {
		case "owl:Class":
			et := &model.EntityType{
				ID:       iriLocalName(nodeID),
				Name:     iriLocalName(nodeID),
				PHILevel: model.PHINone,
			}
			if desc, ok := node["rdfs:comment"].(string); ok {
				et.Description = desc
			}
			if supers, ok := node["rdfs:subClassOf"]; ok {
				switch s := supers.(type) {
				case []interface{}:
					for _, si := range s {
						if sm, ok := si.(map[string]interface{}); ok {
							if sid, ok := sm["@id"].(string); ok {
								et.SuperTypes = append(et.SuperTypes, iriLocalName(sid))
							}
						}
					}
				case map[string]interface{}:
					if sid, ok := s["@id"].(string); ok {
						et.SuperTypes = append(et.SuperTypes, iriLocalName(sid))
					}
				}
			}
			classMap[nodeID] = et

		case "owl:DatatypeProperty":
			dtPropIRIs = append(dtPropIRIs, nodeID)
			if dom, ok := node["rdfs:domain"].(map[string]interface{}); ok {
				propDomains[nodeID], _ = dom["@id"].(string)
			}
			if rng, ok := node["rdfs:range"].(map[string]interface{}); ok {
				propRanges[nodeID], _ = rng["@id"].(string)
			}

		case "owl:ObjectProperty":
			objPropIRIs = append(objPropIRIs, nodeID)
			if dom, ok := node["rdfs:domain"].(map[string]interface{}); ok {
				propDomains[nodeID], _ = dom["@id"].(string)
			}
			if rng, ok := node["rdfs:range"].(map[string]interface{}); ok {
				propRanges[nodeID], _ = rng["@id"].(string)
			}
		}
	}

	// Assign datatype properties to their domain classes
	for _, pIRI := range dtPropIRIs {
		domIRI := propDomains[pIRI]
		prop := model.Property{
			ID:       iriLocalName(pIRI),
			Name:     iriLocalName(pIRI),
			DataType: xsdToDataType(propRanges[pIRI]),
		}
		if et, ok := classMap[domIRI]; ok {
			et.Properties = append(et.Properties, prop)
		}
	}

	// Build entity types slice (maintain order from graph)
	seen := make(map[string]bool)
	for _, item := range graphArr {
		node, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		nodeID, _ := node["@id"].(string)
		nodeType, _ := node["@type"].(string)
		if nodeType == "owl:Class" && !seen[nodeID] {
			seen[nodeID] = true
			onto.EntityTypes = append(onto.EntityTypes, *classMap[nodeID])
		}
	}

	// Build relationship types from object properties
	for _, pIRI := range objPropIRIs {
		rt := model.RelationshipType{
			ID:          iriLocalName(pIRI),
			Name:        iriLocalName(pIRI),
			SourceType:  iriLocalName(propDomains[pIRI]),
			TargetType:  iriLocalName(propRanges[pIRI]),
			Cardinality: model.ManyToMany,
			Traversable: true,
		}
		onto.RelTypes = append(onto.RelTypes, rt)
	}

	return onto, nil
}

// ---- Helpers ----

// formatObject wraps IRIs in angle brackets, leaves literals as-is.
func formatObject(obj string) string {
	if strings.HasPrefix(obj, "http://") || strings.HasPrefix(obj, "https://") || strings.HasPrefix(obj, "urn:") {
		return "<" + obj + ">"
	}
	// Assume literal
	if !strings.HasPrefix(obj, "\"") {
		return fmt.Sprintf("%q", obj)
	}
	return obj
}

// parseNTripleLine parses a single N-Triple/N-Quad line.
func parseNTripleLine(line string) (Triple, error) {
	line = strings.TrimSuffix(strings.TrimSpace(line), ".")
	line = strings.TrimSpace(line)

	var t Triple
	var err error

	// Parse subject
	t.Subject, line, err = parseIRI(line)
	if err != nil {
		return t, fmt.Errorf("subject: %w", err)
	}

	// Parse predicate
	t.Predicate, line, err = parseIRI(strings.TrimSpace(line))
	if err != nil {
		return t, fmt.Errorf("predicate: %w", err)
	}

	line = strings.TrimSpace(line)

	// Parse object (IRI or literal)
	if strings.HasPrefix(line, "<") {
		t.Object, line, err = parseIRI(line)
		if err != nil {
			return t, fmt.Errorf("object: %w", err)
		}
	} else if strings.HasPrefix(line, "\"") {
		t.Object, line, err = parseLiteral(line)
		if err != nil {
			return t, fmt.Errorf("object: %w", err)
		}
	} else {
		// Take until next space or end
		parts := strings.SplitN(line, " ", 2)
		t.Object = parts[0]
		if len(parts) > 1 {
			line = parts[1]
		} else {
			line = ""
		}
	}

	// Check for optional graph (N-Quads)
	line = strings.TrimSpace(line)
	if strings.HasPrefix(line, "<") {
		t.Graph, _, err = parseIRI(line)
		if err != nil {
			return t, fmt.Errorf("graph: %w", err)
		}
	}

	return t, nil
}

// parseIRI extracts an IRI from angle brackets.
func parseIRI(s string) (string, string, error) {
	if !strings.HasPrefix(s, "<") {
		return "", s, fmt.Errorf("expected '<', got %q", firstN(s, 20))
	}
	end := strings.Index(s, ">")
	if end < 0 {
		return "", s, fmt.Errorf("unterminated IRI")
	}
	return s[1:end], s[end+1:], nil
}

// parseLiteral extracts a quoted literal string.
func parseLiteral(s string) (string, string, error) {
	if !strings.HasPrefix(s, "\"") {
		return "", s, fmt.Errorf("expected '\"', got %q", firstN(s, 20))
	}
	// Find closing quote (handle escaped quotes)
	i := 1
	for i < len(s) {
		if s[i] == '\\' {
			i += 2
			continue
		}
		if s[i] == '"' {
			literal := s[1:i]
			rest := s[i+1:]
			// Skip optional language tag or datatype
			rest = strings.TrimSpace(rest)
			if strings.HasPrefix(rest, "@") {
				parts := strings.SplitN(rest, " ", 2)
				if len(parts) > 1 {
					rest = parts[1]
				} else {
					rest = ""
				}
			} else if strings.HasPrefix(rest, "^^") {
				rest = rest[2:]
				if strings.HasPrefix(rest, "<") {
					_, rest, _ = parseIRI(rest)
				}
			}
			return literal, rest, nil
		}
		i++
	}
	return "", s, fmt.Errorf("unterminated literal")
}

func firstN(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func iriLocalName(iri string) string {
	if i := strings.LastIndex(iri, "#"); i >= 0 {
		return iri[i+1:]
	}
	if i := strings.LastIndex(iri, "/"); i >= 0 {
		return iri[i+1:]
	}
	return iri
}

func dataTypeToXSD(dt model.DataType) string {
	switch dt {
	case model.DataTypeString:
		return nsXSD + "string"
	case model.DataTypeInt:
		return nsXSD + "integer"
	case model.DataTypeFloat:
		return nsXSD + "double"
	case model.DataTypeBool:
		return nsXSD + "boolean"
	case model.DataTypeDate:
		return nsXSD + "date"
	case model.DataTypeDateTime:
		return nsXSD + "dateTime"
	case model.DataTypeBinary:
		return nsXSD + "base64Binary"
	case model.DataTypeJSON:
		return nsXSD + "string"
	case model.DataTypeURI:
		return nsXSD + "anyURI"
	default:
		return nsXSD + "string"
	}
}

func xsdToDataType(xsd string) model.DataType {
	local := iriLocalName(xsd)
	switch local {
	case "string":
		return model.DataTypeString
	case "integer":
		return model.DataTypeInt
	case "double":
		return model.DataTypeFloat
	case "boolean":
		return model.DataTypeBool
	case "date":
		return model.DataTypeDate
	case "dateTime":
		return model.DataTypeDateTime
	case "base64Binary":
		return model.DataTypeBinary
	case "anyURI":
		return model.DataTypeURI
	default:
		return model.DataTypeString
	}
}
