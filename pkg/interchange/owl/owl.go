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

// Package owl provides OWL 2 XML and Turtle serialization for LOGOS ontologies.
package owl

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// XML namespace constants.
const (
	nsOWL  = "http://www.w3.org/2002/07/owl#"
	nsRDF  = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
	nsRDFS = "http://www.w3.org/2000/01/rdf-schema#"
	nsXSD  = "http://www.w3.org/2001/XMLSchema#"
)

// ---- OWL 2 XML structures ----

// owlOntology is the root XML element for OWL 2 XML serialization.
type owlOntology struct {
	XMLName     xml.Name            `xml:"Ontology"`
	XMLNS       string              `xml:"xmlns,attr"`
	XMLNSOWL    string              `xml:"xmlns:owl,attr"`
	XMLNSRDF    string              `xml:"xmlns:rdf,attr"`
	XMLNSRDFS   string              `xml:"xmlns:rdfs,attr"`
	XMLNSXSD    string              `xml:"xmlns:xsd,attr"`
	OntologyIRI string              `xml:"ontologyIRI,attr"`
	Classes     []owlClass          `xml:"Declaration>Class,omitempty"`
	DatatypeProps []owlDatatypeProp `xml:"Declaration>DatatypeProperty,omitempty"`
	ObjectProps []owlObjectProp     `xml:"Declaration>ObjectProperty,omitempty"`
	SubClassOfs []owlSubClassOf     `xml:"SubClassOf,omitempty"`
	DomainAxioms  []owlPropDomain     `xml:"DatatypePropertyDomain,omitempty"`
	RangeAxioms   []owlPropRange      `xml:"DatatypePropertyRange,omitempty"`
	ObjDomainAxioms []owlObjPropDomain `xml:"ObjectPropertyDomain,omitempty"`
	ObjRangeAxioms  []owlObjPropRange  `xml:"ObjectPropertyRange,omitempty"`
	Annotations []owlAnnotation     `xml:"AnnotationAssertion,omitempty"`
}

type owlClass struct {
	IRI string `xml:"IRI,attr"`
}

type owlDatatypeProp struct {
	IRI string `xml:"IRI,attr"`
}

type owlObjectProp struct {
	IRI string `xml:"IRI,attr"`
}

// owlSubClassOf uses a slice of Class elements; first is sub, second is super.
type owlSubClassOf struct {
	XMLName xml.Name   `xml:"SubClassOf"`
	Classes []owlClass `xml:"Class"`
}

type owlPropDomain struct {
	Property owlDatatypeProp `xml:"DatatypeProperty"`
	Class    owlClass        `xml:"Class"`
}

type owlPropRange struct {
	Property  owlDatatypeProp `xml:"DatatypeProperty"`
	Datatype  owlDatatype     `xml:"Datatype"`
}

type owlObjPropDomain struct {
	Property owlObjectProp `xml:"ObjectProperty"`
	Class    owlClass      `xml:"Class"`
}

type owlObjPropRange struct {
	Property owlObjectProp `xml:"ObjectProperty"`
	Class    owlClass      `xml:"Class"`
}

type owlDatatype struct {
	IRI string `xml:"IRI,attr"`
}

type owlAnnotation struct {
	Property owlAnnotationProp `xml:"AnnotationProperty"`
	Subject  owlIRI            `xml:"IRI"`
	Value    string            `xml:"Literal"`
}

type owlAnnotationProp struct {
	IRI string `xml:"IRI,attr"`
}

type owlIRI struct {
	IRI string `xml:"IRI,attr"`
}

// ---- Public API ----

// Export serializes a LOGOS ontology to OWL 2 XML format.
func Export(onto *model.Ontology) ([]byte, error) {
	if onto == nil {
		return nil, fmt.Errorf("owl: ontology is nil")
	}

	base := onto.Namespace
	if base == "" {
		base = "http://logos-project.org/ontology/" + onto.ID
	}

	doc := owlOntology{
		XMLNS:       nsOWL,
		XMLNSOWL:    nsOWL,
		XMLNSRDF:    nsRDF,
		XMLNSRDFS:   nsRDFS,
		XMLNSXSD:    nsXSD,
		OntologyIRI: base,
	}

	// Map EntityTypes -> owl:Class, Properties -> owl:DatatypeProperty
	for _, et := range onto.EntityTypes {
		classIRI := base + "#" + et.Name
		doc.Classes = append(doc.Classes, owlClass{IRI: classIRI})

		// SuperTypes -> rdfs:subClassOf
		for _, sup := range et.SuperTypes {
			doc.SubClassOfs = append(doc.SubClassOfs, owlSubClassOf{
				Classes: []owlClass{
					{IRI: classIRI},
					{IRI: base + "#" + sup},
				},
			})
		}

		// Properties -> owl:DatatypeProperty with domain and range
		for _, prop := range et.Properties {
			propIRI := base + "#" + prop.Name
			doc.DatatypeProps = append(doc.DatatypeProps, owlDatatypeProp{IRI: propIRI})
			doc.DomainAxioms = append(doc.DomainAxioms, owlPropDomain{
				Property: owlDatatypeProp{IRI: propIRI},
				Class:    owlClass{IRI: classIRI},
			})
			doc.RangeAxioms = append(doc.RangeAxioms, owlPropRange{
				Property: owlDatatypeProp{IRI: propIRI},
				Datatype: owlDatatype{IRI: dataTypeToXSD(prop.DataType)},
			})
		}

		// Description as rdfs:comment annotation
		if et.Description != "" {
			doc.Annotations = append(doc.Annotations, owlAnnotation{
				Property: owlAnnotationProp{IRI: nsRDFS + "comment"},
				Subject:  owlIRI{IRI: classIRI},
				Value:    et.Description,
			})
		}
	}

	// RelationshipTypes -> owl:ObjectProperty
	for _, rt := range onto.RelTypes {
		propIRI := base + "#" + rt.Name
		doc.ObjectProps = append(doc.ObjectProps, owlObjectProp{IRI: propIRI})
		doc.ObjDomainAxioms = append(doc.ObjDomainAxioms, owlObjPropDomain{
			Property: owlObjectProp{IRI: propIRI},
			Class:    owlClass{IRI: base + "#" + rt.SourceType},
		})
		doc.ObjRangeAxioms = append(doc.ObjRangeAxioms, owlObjPropRange{
			Property: owlObjectProp{IRI: propIRI},
			Class:    owlClass{IRI: base + "#" + rt.TargetType},
		})
	}

	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	enc := xml.NewEncoder(&buf)
	enc.Indent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("owl: xml encode: %w", err)
	}
	return buf.Bytes(), nil
}

// Import parses OWL 2 XML data into a LOGOS ontology.
func Import(data []byte) (*model.Ontology, error) {
	var doc owlOntology
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("owl: xml unmarshal: %w", err)
	}

	base := doc.OntologyIRI

	onto := &model.Ontology{
		ID:        iriLocalName(base),
		Name:      iriLocalName(base),
		Namespace: base,
	}

	// Build class set
	classNames := make(map[string]bool)
	for _, c := range doc.Classes {
		classNames[c.IRI] = true
	}

	// Build supertype map from SubClassOf axioms (Classes[0]=sub, Classes[1]=super)
	superMap := make(map[string][]string)
	for _, sc := range doc.SubClassOfs {
		if len(sc.Classes) >= 2 {
			superMap[sc.Classes[0].IRI] = append(superMap[sc.Classes[0].IRI], sc.Classes[1].IRI)
		}
	}

	// Build property domain/range maps
	propDomains := make(map[string]string)
	propRanges := make(map[string]string)
	for _, d := range doc.DomainAxioms {
		propDomains[d.Property.IRI] = d.Class.IRI
	}
	for _, r := range doc.RangeAxioms {
		propRanges[r.Property.IRI] = r.Datatype.IRI
	}

	// Build annotation map (IRI -> description)
	descMap := make(map[string]string)
	for _, a := range doc.Annotations {
		if strings.HasSuffix(a.Property.IRI, "comment") {
			descMap[a.Subject.IRI] = a.Value
		}
	}

	// Group datatype properties by domain class
	classPropMap := make(map[string][]model.Property)
	for _, dp := range doc.DatatypeProps {
		domainIRI := propDomains[dp.IRI]
		rangeIRI := propRanges[dp.IRI]
		prop := model.Property{
			ID:       iriLocalName(dp.IRI),
			Name:     iriLocalName(dp.IRI),
			DataType: xsdToDataType(rangeIRI),
		}
		classPropMap[domainIRI] = append(classPropMap[domainIRI], prop)
	}

	// Build EntityTypes from classes
	for _, c := range doc.Classes {
		et := model.EntityType{
			ID:          iriLocalName(c.IRI),
			Name:        iriLocalName(c.IRI),
			Description: descMap[c.IRI],
			Properties:  classPropMap[c.IRI],
			PHILevel:    model.PHINone,
		}
		for _, supIRI := range superMap[c.IRI] {
			et.SuperTypes = append(et.SuperTypes, iriLocalName(supIRI))
		}
		onto.EntityTypes = append(onto.EntityTypes, et)
	}

	// Build object property domain/range maps
	objDomains := make(map[string]string)
	objRanges := make(map[string]string)
	for _, d := range doc.ObjDomainAxioms {
		objDomains[d.Property.IRI] = d.Class.IRI
	}
	for _, r := range doc.ObjRangeAxioms {
		objRanges[r.Property.IRI] = r.Class.IRI
	}

	// Build RelationshipTypes from object properties
	for _, op := range doc.ObjectProps {
		rt := model.RelationshipType{
			ID:          iriLocalName(op.IRI),
			Name:        iriLocalName(op.IRI),
			SourceType:  iriLocalName(objDomains[op.IRI]),
			TargetType:  iriLocalName(objRanges[op.IRI]),
			Cardinality: model.ManyToMany,
			Traversable: true,
		}
		onto.RelTypes = append(onto.RelTypes, rt)
	}

	return onto, nil
}

// ExportTurtle serializes the ontology to Turtle/RDF format.
func ExportTurtle(onto *model.Ontology) ([]byte, error) {
	if onto == nil {
		return nil, fmt.Errorf("owl: ontology is nil")
	}

	base := onto.Namespace
	if base == "" {
		base = "http://logos-project.org/ontology/" + onto.ID
	}

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "@prefix owl: <%s> .\n", nsOWL)
	fmt.Fprintf(&buf, "@prefix rdf: <%s> .\n", nsRDF)
	fmt.Fprintf(&buf, "@prefix rdfs: <%s> .\n", nsRDFS)
	fmt.Fprintf(&buf, "@prefix xsd: <%s> .\n", nsXSD)
	fmt.Fprintf(&buf, "@prefix : <%s#> .\n\n", base)

	// Ontology declaration
	fmt.Fprintf(&buf, "<%s> a owl:Ontology .\n\n", base)

	for _, et := range onto.EntityTypes {
		fmt.Fprintf(&buf, ":%s a owl:Class", et.Name)
		if et.Description != "" {
			fmt.Fprintf(&buf, " ;\n    rdfs:comment %q", et.Description)
		}
		for _, sup := range et.SuperTypes {
			fmt.Fprintf(&buf, " ;\n    rdfs:subClassOf :%s", sup)
		}
		buf.WriteString(" .\n\n")

		for _, prop := range et.Properties {
			fmt.Fprintf(&buf, ":%s a owl:DatatypeProperty ;\n", prop.Name)
			fmt.Fprintf(&buf, "    rdfs:domain :%s ;\n", et.Name)
			fmt.Fprintf(&buf, "    rdfs:range %s .\n\n", xsdPrefixed(prop.DataType))
		}
	}

	for _, rt := range onto.RelTypes {
		fmt.Fprintf(&buf, ":%s a owl:ObjectProperty ;\n", rt.Name)
		fmt.Fprintf(&buf, "    rdfs:domain :%s ;\n", rt.SourceType)
		fmt.Fprintf(&buf, "    rdfs:range :%s .\n\n", rt.TargetType)
	}

	return buf.Bytes(), nil
}

// ---- Helpers ----

// iriLocalName extracts the fragment or last path segment from an IRI.
func iriLocalName(iri string) string {
	if i := strings.LastIndex(iri, "#"); i >= 0 {
		return iri[i+1:]
	}
	if i := strings.LastIndex(iri, "/"); i >= 0 {
		return iri[i+1:]
	}
	return iri
}

// dataTypeToXSD maps LOGOS DataType to XSD IRI.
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

// xsdToDataType maps XSD IRI back to LOGOS DataType.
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

// xsdPrefixed returns the Turtle-prefixed XSD type string.
func xsdPrefixed(dt model.DataType) string {
	switch dt {
	case model.DataTypeString:
		return "xsd:string"
	case model.DataTypeInt:
		return "xsd:integer"
	case model.DataTypeFloat:
		return "xsd:double"
	case model.DataTypeBool:
		return "xsd:boolean"
	case model.DataTypeDate:
		return "xsd:date"
	case model.DataTypeDateTime:
		return "xsd:dateTime"
	case model.DataTypeBinary:
		return "xsd:base64Binary"
	case model.DataTypeJSON:
		return "xsd:string"
	case model.DataTypeURI:
		return "xsd:anyURI"
	default:
		return "xsd:string"
	}
}
