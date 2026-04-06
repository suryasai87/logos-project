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

package r2rml

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/logos-project/logos/pkg/ontology/model"
)

// ParseMapping parses an R2RML mapping document from JSON bytes.
// The returned Mapping is validated before being returned.
func ParseMapping(data []byte) (*Mapping, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty mapping data")
	}

	var mapping Mapping

	if err := json.Unmarshal(data, &mapping); err != nil {
		return nil, fmt.Errorf("failed to parse mapping: %w", err)
	}

	if err := mapping.Validate(); err != nil {
		return nil, fmt.Errorf("invalid mapping: %w", err)
	}

	return &mapping, nil
}

// xsdTypeForDataType maps LOGOS DataType values to XSD data type IRIs
// used in R2RML object maps.
var xsdTypeForDataType = map[model.DataType]string{
	model.DataTypeString:   "xsd:string",
	model.DataTypeInt:      "xsd:integer",
	model.DataTypeFloat:    "xsd:double",
	model.DataTypeBool:     "xsd:boolean",
	model.DataTypeDate:     "xsd:date",
	model.DataTypeDateTime: "xsd:dateTime",
	model.DataTypeBinary:   "xsd:base64Binary",
	model.DataTypeJSON:     "xsd:string",
	model.DataTypeURI:      "",
}

// GenerateFromBindings auto-generates an R2RML Mapping from LOGOS DataBindings
// and an Ontology. Each DataBinding produces one TriplesMap. The ontology is
// used to resolve entity type metadata (class IRIs, property data types) so
// that the generated mapping is semantically correct.
//
// For each DataBinding:
//   - A TriplesMap is created with the binding's ID.
//   - The LogicalTable references the binding's fully-qualified table name
//     (catalog.schema.table).
//   - The SubjectMap generates IRIs using the ontology namespace and entity type
//     name, with the first column mapping used as the identifier.
//   - Each ColumnMapping produces a PredicateObjectMap with the property ID as
//     the predicate and the column as the object source.
func GenerateFromBindings(bindings []*model.DataBinding, onto *model.Ontology) *Mapping {
	if len(bindings) == 0 {
		return &Mapping{}
	}

	// Build lookup maps from the ontology.
	entityTypesByID := make(map[string]*model.EntityType)
	for i := range onto.EntityTypes {
		entityTypesByID[onto.EntityTypes[i].ID] = &onto.EntityTypes[i]
	}

	propertyTypesByID := make(map[string]*model.Property)
	for i := range onto.EntityTypes {
		for j := range onto.EntityTypes[i].Properties {
			p := &onto.EntityTypes[i].Properties[j]
			propertyTypesByID[p.ID] = p
		}
	}

	namespace := onto.Namespace
	if !strings.HasSuffix(namespace, "/") && !strings.HasSuffix(namespace, "#") {
		namespace += "/"
	}

	var triplesMaps []TriplesMap

	for _, binding := range bindings {
		et := entityTypesByID[binding.EntityTypeID]
		className := binding.EntityTypeID
		if et != nil {
			className = et.Name
		}

		// Determine the identifier column (first column mapping).
		idColumn := "id"
		if len(binding.ColumnMappings) > 0 {
			idColumn = binding.ColumnMappings[0].ColumnName
		}

		// Build the fully-qualified table name.
		fqTable := fmt.Sprintf("%s.%s.%s", binding.CatalogName, binding.SchemaName, binding.TableName)

		tm := TriplesMap{
			ID: binding.ID,
			LogicalTable: LogicalTable{
				TableName: fqTable,
			},
			SubjectMap: SubjectMap{
				Template: fmt.Sprintf("%s%s/{%s}", namespace, strings.ToLower(className), idColumn),
				Class:    namespace + className,
				TermType: IRI,
			},
		}

		// Generate predicate-object maps from column mappings.
		for _, cm := range binding.ColumnMappings {
			predicateIRI := namespace + cm.PropertyID

			om := ObjectMap{
				Column: cm.ColumnName,
			}

			// Look up the property to set the XSD data type.
			if prop, ok := propertyTypesByID[cm.PropertyID]; ok {
				if xsd, found := xsdTypeForDataType[prop.DataType]; found && xsd != "" {
					om.DataType = xsd
				}
				// URI-typed properties generate IRIs, not literals.
				if prop.DataType == model.DataTypeURI {
					om.TermType = IRI
				}
			}

			tm.PredicateObjectMaps = append(tm.PredicateObjectMaps, PredicateObjectMap{
				PredicateMaps: []PredicateMap{{Constant: predicateIRI}},
				ObjectMaps:    []ObjectMap{om},
			})
		}

		triplesMaps = append(triplesMaps, tm)
	}

	return &Mapping{TriplesMaps: triplesMaps}
}
