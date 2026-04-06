# LOGOS Example Ontologies

This directory contains sample ontology definitions demonstrating how to model
real-world domains using LOGOS. Each example is a self-contained dataset that can
be loaded into a LOGOS instance for testing, development, or reference.

## Directory Structure

```
examples/
├── healthcare/          # HIPAA-compliant FHIR R4 healthcare ontology
│   ├── ontology.json    # Entity types, relationships, rules, metadata
│   ├── bindings.json    # Unity Catalog table mappings (DataBinding[])
│   ├── shapes.json      # SHACL validation shapes (Shape[])
│   └── queries.sparql   # Sample SPARQL queries
├── financial/           # Financial services ontology (SOX/AML/KYC)
│   └── ontology.json    # Accounts, transactions, customers, products, risk
└── supply-chain/        # Supply chain management ontology
    └── ontology.json    # Suppliers, products, orders, shipments, warehouses
```

## Healthcare Example

The most complete example, featuring:

- **5 entity types**: Patient (12 PHI-tagged properties), Encounter, Diagnosis,
  Provider, and Medication
- **5 relationship types**: Including 1:N, N:1, and M:N cardinalities with edge
  properties on the prescription relationship
- **3 governance rules**: PHI access audit, encounter validation, ICD-10 code
  format enforcement
- **SHACL shapes**: Declarative validation for required fields, data type
  constraints, regex patterns, and enumerated value lists
- **Data bindings**: Column-level mappings to Unity Catalog tables with refresh
  policies and SQL expressions
- **SPARQL queries**: Five queries demonstrating joins, aggregations, date
  filtering, M:N traversal, and PHI-aware access patterns

### Loading the Healthcare Example

```bash
# Load ontology
logos ontology load --file examples/healthcare/ontology.json

# Load data bindings
logos binding load --file examples/healthcare/bindings.json

# Load SHACL shapes and validate
logos shacl load --file examples/healthcare/shapes.json
logos shacl validate --ontology healthcare-fhir-ontology

# Execute a sample query
logos sparql query --file examples/healthcare/queries.sparql --query 1
```

## Financial Example

Demonstrates financial services modeling with regulatory compliance:

- **5 entity types**: Account, Transaction, Customer, Product, Risk
- **4 relationship types**: Customer-account ownership, account transactions,
  product associations, and risk scoring
- **2 governance rules**: AML suspicious transaction alerting, KYC expiry checks
- **Compliance tags**: SOX, AML, KYC, Basel III metadata

### Loading the Financial Example

```bash
logos ontology load --file examples/financial/ontology.json
```

## Supply Chain Example

Models end-to-end supply chain visibility:

- **5 entity types**: Supplier, Product, Order, Shipment, Warehouse
- **4 relationship types**: All M:N with edge properties for pricing, quantities,
  and inventory levels
- **2 governance rules**: Low inventory alerts, shipment delay detection

### Loading the Supply Chain Example

```bash
logos ontology load --file examples/supply-chain/ontology.json
```

## JSON Schema Compliance

All JSON files conform to the LOGOS Go model types defined in
`pkg/ontology/model/`. Key type mappings:

| Go Type            | JSON Field            | Notes                                      |
|--------------------|-----------------------|--------------------------------------------|
| `Ontology`         | Top-level object      | `entity_types`, `rel_types`, `rules`       |
| `EntityType`       | `entity_types[*]`     | `phi_level` required (use `"None"` if N/A) |
| `Property`         | `properties[*]`       | `data_type` uses PascalCase enum values    |
| `RelationshipType` | `rel_types[*]`        | `cardinality`: OneToOne/OneToMany/etc.     |
| `Rule`             | `rules[*]`            | `action.type`: Alert/Transform/Validate/Notify |
| `DataBinding`      | Array in bindings.json| `refresh_policy.mode`: full/incremental    |
| `Shape`            | Array in shapes.json  | SHACL `severity`: Violation/Warning/Info   |
| `Constraint`       | `constraints[*]`      | `type`: Required/Unique/Range/Pattern/Custom/ForeignKey |

## Data Types

Supported `data_type` values: `String`, `Int`, `Float`, `Bool`, `Date`,
`DateTime`, `Binary`, `JSON`, `URI`.

## PHI Levels

Supported `phi_level` values: `None`, `Low`, `Medium`, `High`, `Restricted`.

## Adding New Examples

1. Create a new directory under `examples/`
2. Add an `ontology.json` file conforming to the `Ontology` struct
3. Optionally add `bindings.json`, `shapes.json`, and `queries.sparql`
4. Validate with `logos ontology validate --file <path>`
