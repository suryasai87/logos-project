# LOGOS Data Model

This document describes the ontology data model, property system, data binding layer, and versioning strategy used by LOGOS.

## Ontology Structure

An ontology in LOGOS is a self-contained, versioned container that defines entity types, relationships, rules, and their bindings to physical data sources.

```mermaid
erDiagram
    Ontology ||--|{ EntityType : contains
    Ontology ||--|{ RelationshipType : contains
    Ontology ||--|{ Rule : contains
    EntityType ||--|{ Property : has
    EntityType ||--o{ DataBinding : bound_to
    EntityType ||--|{ Constraint : validated_by
    RelationshipType ||--|{ Property : has
    RelationshipType }o--|| EntityType : source_type
    RelationshipType }o--|| EntityType : target_type
    DataBinding ||--|{ ColumnMapping : maps
    Rule ||--|| RuleAction : triggers
```

### Ontology

The top-level container. Every ontology is uniquely identified and versioned.

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique identifier (UUID) |
| `name` | string | Human-readable name |
| `namespace` | string | Catalog namespace for scoping (e.g., `healthcare.hls_amer`) |
| `version` | SemanticVersion | MAJOR.MINOR.PATCH version |
| `description` | string | Purpose and scope of the ontology |
| `created_at` | datetime | Creation timestamp |
| `updated_at` | datetime | Last modification timestamp |
| `created_by` | string | Identity of the creator |
| `entity_types` | EntityType[] | Entity type definitions |
| `rel_types` | RelationshipType[] | Relationship type definitions |
| `rules` | Rule[] | Condition-action rules |
| `metadata` | map[string]string | Arbitrary key-value metadata |

### Entity Types

Entity types define the classes of objects within the ontology (e.g., `Patient`, `Encounter`, `Medication`).

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique identifier within the ontology |
| `name` | string | Human-readable name |
| `description` | string | What this entity type represents |
| `properties` | Property[] | Fields belonging to this entity type |
| `constraints` | Constraint[] | Validation constraints on the entity |

### Relationship Types

Relationship types define directed edges between entity types (e.g., `Patient --hasDiagnosis--> Condition`).

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique identifier within the ontology |
| `name` | string | Human-readable name (e.g., `hasDiagnosis`) |
| `description` | string | What this relationship represents |
| `source_type` | string | Entity type ID for the source node |
| `target_type` | string | Entity type ID for the target node |
| `cardinality` | Cardinality | `OneToOne`, `OneToMany`, `ManyToOne`, or `ManyToMany` |
| `inverse` | string | Name of the inverse relationship (optional) |
| `properties` | Property[] | Edge properties (optional) |
| `traversable` | bool | Whether this edge can be traversed in graph queries |

### Rules

Rules define condition-action pairs evaluated against the ontology graph.

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique identifier |
| `name` | string | Human-readable name |
| `description` | string | What this rule enforces |
| `condition` | string | SPARQL WHERE clause defining the trigger condition |
| `action` | RuleAction | What happens when the condition is met |
| `enabled` | bool | Whether the rule is active |
| `schedule` | string | Cron expression for periodic evaluation (optional) |

**Rule Action Types:**

| Type | Description |
|------|-------------|
| `Alert` | Emit an alert to the governance dashboard |
| `Transform` | Apply a data transformation |
| `Validate` | Enforce a validation constraint |
| `Notify` | Send a notification (webhook, email, etc.) |

## Property System

Properties describe the fields on entity types and relationship types.

### Property Definition

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique identifier within the parent type |
| `name` | string | Human-readable name |
| `data_type` | DataType | One of the supported data types (see below) |
| `required` | bool | Whether this property must be present |
| `unique` | bool | Whether values must be unique across instances |
| `indexed` | bool | Whether to create an index for this property |
| `sensitive` | bool | Whether this property contains sensitive data |
| `description` | string | What this property represents |
| `constraints` | Constraint[] | Validation constraints |
| `default_expr` | string | Default value expression |

### Supported Data Types

| DataType | Description | Example |
|----------|-------------|---------|
| `String` | Unicode text | `"John Doe"` |
| `Int` | 64-bit integer | `42` |
| `Float` | 64-bit floating point | `3.14` |
| `Bool` | Boolean | `true` |
| `Date` | Calendar date (YYYY-MM-DD) | `"2024-01-15"` |
| `DateTime` | Timestamp with timezone | `"2024-01-15T10:30:00Z"` |
| `Binary` | Raw bytes (base64 encoded in JSON) | `"dGVzdA=="` |
| `JSON` | Arbitrary JSON structure | `{"key": "value"}` |
| `URI` | URI reference | `"https://example.org/patient/123"` |

### Constraint Types

Constraints enforce validation rules on properties and entities.

| Type | Expression Format | Example |
|------|-------------------|---------|
| `Required` | (none -- presence check) | Property must have a value |
| `Unique` | (none -- uniqueness check) | Values must be unique across instances |
| `Range` | `min..max` | `"0..150"` for age |
| `Pattern` | Regular expression | `"^[A-Z]{2}\\d{6}$"` for medical record numbers |
| `ForeignKey` | `entity_type.property` | `"Encounter.patient_id"` |
| `Custom` | SPARQL expression | Custom validation logic |

Each constraint carries a `Severity` (`Error`, `Warning`, or `Info`) that determines how violations are reported.

### PHI Levels

Properties that contain Protected Health Information are classified by sensitivity level:

| Level | Description | Access Control |
|-------|-------------|---------------|
| `None` | Not sensitive | No restrictions |
| `Low` | Indirectly identifying | Standard access |
| `Medium` | Potentially identifying | Role-based access required |
| `High` | Directly identifying (name, SSN, MRN) | Explicit clearance required |
| `Restricted` | Highly sensitive (genetic data, mental health) | Named-user access only, field-level encryption |

## Data Binding Model

Data bindings connect abstract ontology entity types to physical tables in a data catalog. This separation lets a single ontology map to different physical schemas across environments.

### Binding Structure

```mermaid
flowchart LR
    ET["EntityType<br/>(Patient)"] --> DB["DataBinding"]
    DB --> Table["catalog.schema.table<br/>(hls_amer.gold.patients)"]
    DB --> CM1["ColumnMapping<br/>patient_id -> id"]
    DB --> CM2["ColumnMapping<br/>patient_name -> full_name"]
    DB --> CM3["ColumnMapping<br/>date_of_birth -> dob"]
```

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique binding identifier |
| `entity_type_id` | string | The ontology entity type being bound |
| `catalog_name` | string | Unity Catalog catalog name |
| `schema_name` | string | Schema within the catalog |
| `table_name` | string | Physical table name |
| `column_mappings` | ColumnMapping[] | Property-to-column mappings |
| `filter_expr` | string | Optional SQL WHERE clause to filter rows |
| `refresh_policy` | RefreshPolicy | How the binding stays in sync |

### Column Mapping

Each column mapping connects an ontology property to a physical column, with an optional transformation expression.

| Field | Type | Description |
|-------|------|-------------|
| `property_id` | string | The ontology property ID |
| `column_name` | string | The physical column name |
| `expression` | string | Optional SQL expression for transformation (e.g., `UPPER(column_name)`) |

### Refresh Policy

| Field | Type | Description |
|-------|------|-------------|
| `schedule` | string | Cron expression for refresh timing |
| `mode` | string | `"full"` (complete reload) or `"incremental"` (CDC-based) |

### Example Binding

```yaml
id: "binding-patient-gold"
entity_type_id: "patient"
catalog_name: "hls_amer_catalog"
schema_name: "gold"
table_name: "patients"
column_mappings:
  - property_id: "patient_id"
    column_name: "id"
  - property_id: "patient_name"
    column_name: "full_name"
  - property_id: "date_of_birth"
    column_name: "dob"
  - property_id: "mrn"
    column_name: "medical_record_number"
    expression: "UPPER(medical_record_number)"
filter_expr: "status = 'active'"
refresh_policy:
  schedule: "0 */6 * * *"
  mode: "incremental"
```

## R2RML Mapping Approach

LOGOS uses the W3C R2RML (RDB to RDF Mapping Language) standard to define how relational data maps to ontology concepts. The `pkg/r2rml` package parses R2RML definitions and produces `DataBinding` objects consumed by the SPARQL translator.

### How It Works

1. **Define R2RML mappings** that describe triples maps connecting SQL tables to RDF classes and predicates.
2. **Parse** the R2RML document into an internal representation (`pkg/r2rml/parser.go`).
3. **Generate DataBindings** that the SPARQL translator uses to resolve entity types and property-to-column mappings.
4. **Execute SPARQL** queries that are transparently translated to SQL through these bindings.

### R2RML to DataBinding Translation

| R2RML Concept | LOGOS Concept |
|---------------|---------------|
| Triples Map | DataBinding |
| Logical Table | `catalog_name.schema_name.table_name` |
| Subject Map | Entity type resolution |
| Predicate-Object Map | ColumnMapping |
| SQL View | `filter_expr` on DataBinding |

This approach preserves compatibility with standard R2RML tooling while adapting the mapping model to work with Unity Catalog's three-level namespace.

## Versioning Strategy

### Ontology Versioning

Every ontology carries a `SemanticVersion` (MAJOR.MINOR.PATCH):

| Change Type | Version Bump | Example |
|-------------|-------------|---------|
| Add optional property | PATCH | 1.0.0 -> 1.0.1 |
| Add entity type | MINOR | 1.0.1 -> 1.1.0 |
| Remove or rename entity type | MAJOR | 1.1.0 -> 2.0.0 |
| Change property data type | MAJOR | 1.1.0 -> 2.0.0 |
| Change relationship cardinality | MAJOR | 1.1.0 -> 2.0.0 |
| Add rule | PATCH | 1.1.0 -> 1.1.1 |
| Modify data binding | PATCH | 1.1.1 -> 1.1.2 |

### Immutability

Published ontology versions are immutable. To make changes, create a new version. The storage layer retains all versions, enabling:

- **Time Travel** -- Query the ontology as it existed at any point in time.
- **Diff** -- Compare two versions to see what changed.
- **Rollback** -- Revert to a previous version if a new version introduces issues.

### Compatibility Checking

Before publishing a new version, LOGOS validates backward compatibility:

- **Backward Compatible**: New optional properties, new entity types, new rules.
- **Breaking**: Removed properties, changed data types, renamed entities, changed cardinalities.

Breaking changes require a MAJOR version bump and produce a compatibility report explaining what consumers need to update.
