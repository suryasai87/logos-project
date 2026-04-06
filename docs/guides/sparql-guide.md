# LOGOS SPARQL Guide

LOGOS implements a subset of SPARQL 1.1 and translates queries to SQL for execution against physical data sources. This guide covers supported features, the translation process, and practical examples using a healthcare ontology.

## How SPARQL-to-SQL Translation Works

```mermaid
flowchart LR
    SPARQL["SPARQL Query"] --> Parser["Parser<br/>(pkg/sparql/parser)"]
    Parser --> AST["Query AST"]
    AST --> Optimizer["Optimizer<br/>(pkg/sparql/optimizer)"]
    Optimizer --> OptAST["Optimized AST"]
    OptAST --> Translator["Translator<br/>(pkg/sparql/translator)"]
    Bindings["Data Bindings<br/>(R2RML)"] --> Translator
    Translator --> SQL["Dialect-Specific SQL"]
```

1. **Parse** -- The SPARQL string is parsed into an abstract syntax tree (AST).
2. **Optimize** -- The optimizer rewrites the AST to push filters down, eliminate redundant patterns, and reorder joins.
3. **Translate** -- The translator walks the AST and resolves each triple pattern against data bindings to produce SQL. Entity types map to tables; properties map to columns via `ColumnMapping` definitions.

### Supported SQL Dialects

| Dialect | Identifier Quoting | Table Reference | Use Case |
|---------|-------------------|-----------------|----------|
| `SparkSQL` | Backticks (`` ` ``) | `catalog.schema.table` | Databricks / Spark |
| `PostgreSQL` | Double quotes (`"`) | `schema.table` | PostgreSQL |
| `ANSISQL` | Double quotes (`"`) | `table` | Generic SQL |

## Supported SPARQL Features

### Query Forms

| Feature | Supported | Notes |
|---------|-----------|-------|
| `SELECT` | Yes | With `DISTINCT`, aliases |
| `ASK` | Yes | Returns boolean |
| `CONSTRUCT` | No | Not applicable to SQL translation |
| `DESCRIBE` | No | Not applicable to SQL translation |

### Graph Patterns

| Feature | Supported | Example |
|---------|-----------|---------|
| Basic Triple Patterns | Yes | `?p a :Patient` |
| Property Paths | Partial | Single-step paths only |
| `OPTIONAL` | Yes | Translates to `LEFT JOIN` |
| `UNION` | Yes | Translates to `UNION ALL` |
| `FILTER` | Yes | See filter functions below |
| `FILTER NOT EXISTS` | Yes | Translates to `NOT EXISTS` subquery |
| `FILTER EXISTS` | Yes | Translates to `EXISTS` subquery |
| `BIND` | Yes | Translates to column alias |
| `VALUES` | Yes | Translates to inline table |
| Nested Subqueries | Yes | Translates to SQL subqueries |

### Filter Functions and Operators

| Category | Functions |
|----------|-----------|
| Comparison | `=`, `!=`, `<`, `>`, `<=`, `>=` |
| Logical | `&&`, `||`, `!` |
| String | `CONTAINS`, `STRSTARTS`, `STRENDS`, `STRLEN`, `UCASE`, `LCASE`, `REGEX` |
| Numeric | `ABS`, `ROUND`, `CEIL`, `FLOOR` |
| Date/Time | `YEAR`, `MONTH`, `DAY`, `NOW` |
| Type checking | `isURI`, `isLiteral`, `BOUND` |
| Conditional | `IF`, `COALESCE` |

### Aggregation

| Feature | Supported | SQL Equivalent |
|---------|-----------|---------------|
| `COUNT` | Yes | `COUNT(*)` or `COUNT(col)` |
| `SUM` | Yes | `SUM(col)` |
| `AVG` | Yes | `AVG(col)` |
| `MIN` | Yes | `MIN(col)` |
| `MAX` | Yes | `MAX(col)` |
| `GROUP BY` | Yes | `GROUP BY` |
| `HAVING` | Yes | `HAVING` |

### Solution Modifiers

| Feature | Supported | SQL Equivalent |
|---------|-----------|---------------|
| `ORDER BY` | Yes | `ORDER BY` |
| `LIMIT` | Yes | `LIMIT` |
| `OFFSET` | Yes | `OFFSET` |
| `DISTINCT` | Yes | `SELECT DISTINCT` |

## Examples with Healthcare Ontology

The following examples assume a healthcare ontology with these entity types and data bindings:

- **Patient** -> `hls_catalog.gold.patients`
- **Encounter** -> `hls_catalog.gold.encounters`
- **Condition** -> `hls_catalog.gold.conditions`

### Basic: List All Patients

**SPARQL:**

```sparql
SELECT ?name ?mrn
WHERE {
  ?p a :Patient .
  ?p :name ?name .
  ?p :mrn ?mrn
}
ORDER BY ?name
LIMIT 100
```

**Generated Spark SQL:**

```sql
SELECT `full_name` AS `name`, `medical_record_number` AS `mrn`
FROM `hls_catalog`.`gold`.`patients`
ORDER BY `full_name`
LIMIT 100
```

### Filtering: Patients Born After 1990

**SPARQL:**

```sparql
SELECT ?name ?dob
WHERE {
  ?p a :Patient .
  ?p :name ?name .
  ?p :date_of_birth ?dob .
  FILTER (?dob > "1990-01-01"^^xsd:date)
}
```

**Generated Spark SQL:**

```sql
SELECT `full_name` AS `name`, `dob` AS `dob`
FROM `hls_catalog`.`gold`.`patients`
WHERE `dob` > '1990-01-01'
```

### Joins: Patient Encounters

**SPARQL:**

```sparql
SELECT ?patient_name ?encounter_date ?encounter_type
WHERE {
  ?p a :Patient .
  ?p :name ?patient_name .
  ?p :hasEncounter ?e .
  ?e :encounter_date ?encounter_date .
  ?e :encounter_type ?encounter_type
}
ORDER BY ?encounter_date DESC
LIMIT 50
```

**Generated Spark SQL:**

```sql
SELECT p.`full_name` AS `patient_name`,
       e.`encounter_date` AS `encounter_date`,
       e.`encounter_type` AS `encounter_type`
FROM `hls_catalog`.`gold`.`patients` p
JOIN `hls_catalog`.`gold`.`encounters` e
  ON p.`id` = e.`patient_id`
ORDER BY e.`encounter_date` DESC
LIMIT 50
```

### Optional Patterns: Patients with Optional Diagnosis

**SPARQL:**

```sparql
SELECT ?patient_name ?icd10_code ?condition_desc
WHERE {
  ?p a :Patient .
  ?p :name ?patient_name .
  OPTIONAL {
    ?p :hasEncounter ?e .
    ?e :hasDiagnosis ?c .
    ?c :icd10_code ?icd10_code .
    ?c :description ?condition_desc
  }
}
```

**Generated Spark SQL:**

```sql
SELECT p.`full_name` AS `patient_name`,
       c.`icd10_code` AS `icd10_code`,
       c.`description` AS `condition_desc`
FROM `hls_catalog`.`gold`.`patients` p
LEFT JOIN `hls_catalog`.`gold`.`encounters` e
  ON p.`id` = e.`patient_id`
LEFT JOIN `hls_catalog`.`gold`.`conditions` c
  ON e.`encounter_id` = c.`encounter_id`
```

### Aggregation: Encounter Counts by Patient

**SPARQL:**

```sparql
SELECT ?patient_name (COUNT(?e) AS ?encounter_count)
WHERE {
  ?p a :Patient .
  ?p :name ?patient_name .
  ?p :hasEncounter ?e
}
GROUP BY ?patient_name
HAVING (COUNT(?e) > 5)
ORDER BY DESC(?encounter_count)
```

**Generated Spark SQL:**

```sql
SELECT p.`full_name` AS `patient_name`,
       COUNT(e.`encounter_id`) AS `encounter_count`
FROM `hls_catalog`.`gold`.`patients` p
JOIN `hls_catalog`.`gold`.`encounters` e
  ON p.`id` = e.`patient_id`
GROUP BY p.`full_name`
HAVING COUNT(e.`encounter_id`) > 5
ORDER BY `encounter_count` DESC
```

### Subquery: Patients with Recent Emergency Encounters

**SPARQL:**

```sparql
SELECT ?patient_name ?mrn
WHERE {
  ?p a :Patient .
  ?p :name ?patient_name .
  ?p :mrn ?mrn .
  FILTER EXISTS {
    ?p :hasEncounter ?e .
    ?e :encounter_type "Emergency" .
    ?e :encounter_date ?edate .
    FILTER (?edate > "2024-01-01"^^xsd:date)
  }
}
```

**Generated Spark SQL:**

```sql
SELECT p.`full_name` AS `patient_name`,
       p.`medical_record_number` AS `mrn`
FROM `hls_catalog`.`gold`.`patients` p
WHERE EXISTS (
  SELECT 1 FROM `hls_catalog`.`gold`.`encounters` e
  WHERE e.`patient_id` = p.`id`
    AND e.`encounter_type` = 'Emergency'
    AND e.`encounter_date` > '2024-01-01'
)
```

### String Functions: Case-Insensitive Search

**SPARQL:**

```sparql
SELECT ?name ?icd10_code
WHERE {
  ?c a :Condition .
  ?c :description ?name .
  ?c :icd10_code ?icd10_code .
  FILTER (CONTAINS(LCASE(?name), "diabetes"))
}
```

**Generated Spark SQL:**

```sql
SELECT `description` AS `name`, `icd10_code`
FROM `hls_catalog`.`gold`.`conditions`
WHERE LOWER(`description`) LIKE '%diabetes%'
```

## Optimization Tips

### 1. Filter Early

Place `FILTER` clauses as close to their related triple patterns as possible. The optimizer pushes filters down, but explicit placement helps.

```sparql
-- Good: filter close to pattern
SELECT ?name WHERE {
  ?p a :Patient .
  ?p :date_of_birth ?dob .
  FILTER (?dob > "1990-01-01"^^xsd:date)
  ?p :name ?name
}

-- Avoid: filter far from pattern
SELECT ?name WHERE {
  ?p a :Patient .
  ?p :name ?name .
  ?p :date_of_birth ?dob .
  ?p :hasEncounter ?e .
  ?e :encounter_type ?type .
  FILTER (?dob > "1990-01-01"^^xsd:date)
}
```

### 2. Use LIMIT for Exploration

Always add `LIMIT` when exploring data to avoid full table scans:

```sparql
SELECT ?name WHERE { ?p a :Patient . ?p :name ?name } LIMIT 10
```

### 3. Project Only Needed Variables

Select only the variables you need rather than using `SELECT *`:

```sparql
-- Good: specific projections
SELECT ?name ?mrn WHERE { ?p a :Patient . ?p :name ?name . ?p :mrn ?mrn }

-- Avoid: selecting everything
SELECT * WHERE { ?p a :Patient . ?p :name ?name . ?p :mrn ?mrn . ?p :date_of_birth ?dob }
```

### 4. Prefer FILTER EXISTS over Counting

Use `FILTER EXISTS` to check for the existence of related entities rather than counting and filtering:

```sparql
-- Good: existence check
SELECT ?name WHERE {
  ?p a :Patient . ?p :name ?name .
  FILTER EXISTS { ?p :hasEncounter ?e }
}

-- Slower: count and filter
SELECT ?name WHERE {
  ?p a :Patient . ?p :name ?name .
  ?p :hasEncounter ?e
}
GROUP BY ?name
HAVING (COUNT(?e) > 0)
```

### 5. Use the Explain Flag

Always set `"explain": true` in development to inspect the generated SQL and verify the translation:

```bash
curl -X POST http://localhost:8080/api/v1/sparql \
  -H "Content-Type: application/json" \
  -d '{"query": "SELECT ...", "explain": true}'
```

### 6. Index Frequently Filtered Properties

Mark properties as `"indexed": true` in the ontology definition if they appear frequently in `FILTER` or `ORDER BY` clauses. This helps the underlying storage engine optimize query execution.
