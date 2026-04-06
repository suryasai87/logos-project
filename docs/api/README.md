# LOGOS REST API Reference

Base URL: `http://localhost:8080` (development) or your configured deployment endpoint.

All API endpoints are prefixed with `/api/v1` unless otherwise noted.

## Authentication

All endpoints (except health checks) require an OAuth 2.0 bearer token in the `Authorization` header:

```
Authorization: Bearer <token>
```

Tokens are validated against the configured identity provider. See the [Security Model](../architecture/README.md#security-model) for details on RBAC and PHI-level access control.

## Common Headers

| Header | Required | Description |
|--------|----------|-------------|
| `Authorization` | Yes | `Bearer <token>` |
| `Content-Type` | Yes (for POST/PUT) | `application/json` |
| `X-Request-ID` | No | Client-supplied request ID for tracing. Auto-generated if omitted. |

## Error Format

All errors return a consistent JSON structure:

```json
{
  "error": {
    "code": "ONTOLOGY_NOT_FOUND",
    "message": "Ontology with id 'abc-123' not found",
    "request_id": "req-550e8400-e29b"
  }
}
```

### Error Codes

| HTTP Status | Code | Description |
|-------------|------|-------------|
| 400 | `INVALID_REQUEST` | Malformed request body or missing required fields |
| 400 | `VALIDATION_ERROR` | Ontology or entity validation failed |
| 401 | `UNAUTHORIZED` | Missing or invalid bearer token |
| 403 | `FORBIDDEN` | Insufficient permissions for the requested operation |
| 404 | `ONTOLOGY_NOT_FOUND` | Ontology with the specified ID does not exist |
| 409 | `CONFLICT` | Version conflict or duplicate resource |
| 422 | `SPARQL_PARSE_ERROR` | SPARQL query syntax is invalid |
| 422 | `SPARQL_TRANSLATION_ERROR` | SPARQL query could not be translated to SQL |
| 429 | `RATE_LIMITED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Unexpected server error |

## Rate Limiting

The API enforces rate limits per authenticated user:

| Tier | Requests/min | Burst |
|------|-------------|-------|
| Default | 60 | 10 |
| Elevated | 300 | 50 |
| Admin | 1000 | 100 |

Rate limit headers are included in every response:

```
X-RateLimit-Limit: 60
X-RateLimit-Remaining: 42
X-RateLimit-Reset: 1704067200
```

---

## Health Endpoints

These endpoints do not require authentication.

### GET /health

Liveness check. Returns 200 if the server process is running.

```bash
curl http://localhost:8080/health
```

```json
{
  "status": "ok"
}
```

### GET /health/ready

Readiness check. Returns 200 if the server is ready to accept traffic (storage backends are connected).

```bash
curl http://localhost:8080/health/ready
```

```json
{
  "status": "ready",
  "checks": {
    "storage": "ok",
    "governance": "ok"
  }
}
```

---

## Ontology Endpoints

### GET /api/v1/ontologies

List all ontologies. Supports optional filtering by namespace.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `namespace` | string | Filter by namespace prefix |

**Example:**

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/ontologies?namespace=healthcare"
```

**Response (200):**

```json
{
  "ontologies": [
    {
      "id": "ont-healthcare-hls",
      "name": "HLS Patient Ontology",
      "namespace": "healthcare.hls_amer",
      "version": {"major": 1, "minor": 2, "patch": 0},
      "description": "Patient-centered ontology for HLS AMER catalog",
      "created_at": "2024-06-15T10:30:00Z",
      "updated_at": "2024-09-01T14:22:00Z",
      "created_by": "user@example.com"
    }
  ]
}
```

### POST /api/v1/ontologies

Create a new ontology. The request body must include entity types, relationship types, and optionally rules and data bindings.

**Example:**

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  "http://localhost:8080/api/v1/ontologies" \
  -d '{
    "name": "HLS Patient Ontology",
    "namespace": "healthcare.hls_amer",
    "version": {"major": 1, "minor": 0, "patch": 0},
    "description": "Patient-centered ontology for HLS AMER catalog",
    "entity_types": [
      {
        "id": "patient",
        "name": "Patient",
        "description": "A healthcare patient",
        "properties": [
          {
            "id": "patient_id",
            "name": "Patient ID",
            "data_type": "String",
            "required": true,
            "unique": true,
            "indexed": true,
            "sensitive": false
          },
          {
            "id": "patient_name",
            "name": "Patient Name",
            "data_type": "String",
            "required": true,
            "unique": false,
            "indexed": true,
            "sensitive": true
          },
          {
            "id": "date_of_birth",
            "name": "Date of Birth",
            "data_type": "Date",
            "required": true,
            "unique": false,
            "indexed": false,
            "sensitive": true
          }
        ]
      }
    ],
    "rel_types": [],
    "rules": []
  }'
```

**Response (201):**

```json
{
  "id": "ont-abc123",
  "name": "HLS Patient Ontology",
  "namespace": "healthcare.hls_amer",
  "version": {"major": 1, "minor": 0, "patch": 0},
  "created_at": "2024-06-15T10:30:00Z",
  "created_by": "user@example.com"
}
```

### GET /api/v1/ontologies/{id}

Retrieve a single ontology by ID, including all entity types, relationships, and rules.

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/ontologies/ont-abc123"
```

**Response (200):** Full ontology object (same schema as the POST request body, plus `id`, `created_at`, `updated_at`, and `created_by`).

### PUT /api/v1/ontologies/{id}

Update an existing ontology. The request body replaces the full ontology definition. The version must be incremented appropriately.

```bash
curl -X PUT \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  "http://localhost:8080/api/v1/ontologies/ont-abc123" \
  -d '{ ... updated ontology ... }'
```

**Response (200):** Updated ontology object.

### DELETE /api/v1/ontologies/{id}

Delete an ontology. This is a soft delete -- the ontology is marked as deleted but retained for audit purposes.

```bash
curl -X DELETE \
  -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/ontologies/ont-abc123"
```

**Response (204):** No content.

### GET /api/v1/ontologies/{id}/entities

List all entity types within an ontology.

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/ontologies/ont-abc123/entities"
```

**Response (200):**

```json
{
  "entity_types": [
    {
      "id": "patient",
      "name": "Patient",
      "description": "A healthcare patient",
      "properties": [ ... ]
    }
  ]
}
```

### GET /api/v1/ontologies/{id}/relationships

List all relationship types within an ontology.

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/ontologies/ont-abc123/relationships"
```

**Response (200):**

```json
{
  "rel_types": [
    {
      "id": "has_diagnosis",
      "name": "hasDiagnosis",
      "source_type": "patient",
      "target_type": "condition",
      "cardinality": "OneToMany",
      "traversable": true
    }
  ]
}
```

---

## SPARQL Endpoint

### POST /api/v1/sparql

Execute a SPARQL query. The query is parsed, optimized, translated to SQL using data bindings, and executed against the storage backend.

**Request Body:**

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `query` | string | Yes | SPARQL query string |
| `dialect` | string | No | Target SQL dialect: `SparkSQL`, `PostgreSQL`, or `ANSISQL`. Default: auto-detected from storage config. |
| `explain` | bool | No | If true, include the generated SQL and translation explanation in the response. |

**Example:**

```bash
curl -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  "http://localhost:8080/api/v1/sparql" \
  -d '{
    "query": "SELECT ?name ?dob WHERE { ?p a :Patient . ?p :patient_name ?name . ?p :date_of_birth ?dob }",
    "explain": true
  }'
```

**Response (200):**

```json
{
  "columns": ["name", "dob"],
  "rows": [
    ["John Doe", "1985-03-15"],
    ["Jane Smith", "1990-07-22"]
  ],
  "row_count": 2,
  "explain": {
    "sql": "SELECT `full_name` AS `name`, `dob` AS `dob` FROM `hls_amer_catalog`.`gold`.`patients`",
    "dialect": "SparkSQL",
    "explanation": "Resolved :Patient to data binding 'binding-patient-gold' (hls_amer_catalog.gold.patients)"
  }
}
```

---

## Governance Endpoints

### GET /api/v1/compliance/{ontology_id}

Run a compliance check on an ontology. Returns violations, warnings, and a compliance score.

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/compliance/ont-abc123"
```

**Response (200):**

```json
{
  "ontology_id": "ont-abc123",
  "compliant": false,
  "score": 0.85,
  "violations": [
    {
      "severity": "Error",
      "entity_type": "patient",
      "property": "ssn",
      "message": "Property marked sensitive but PHI level is not set"
    }
  ],
  "checked_at": "2024-09-15T10:30:00Z"
}
```

### GET /api/v1/audit

Query the audit trail. All parameters are optional filters.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `start_time` | string (RFC 3339) | Start of time range |
| `end_time` | string (RFC 3339) | End of time range |
| `user` | string | Filter by user identity |
| `action` | string | Filter by action type (`create`, `update`, `delete`, `query`) |

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/audit?user=admin@example.com&action=create&start_time=2024-09-01T00:00:00Z"
```

**Response (200):**

```json
{
  "entries": [
    {
      "id": "audit-001",
      "timestamp": "2024-09-15T10:30:00Z",
      "user": "admin@example.com",
      "action": "create",
      "resource": "ontologies/ont-abc123",
      "details": "Created ontology 'HLS Patient Ontology' v1.0.0"
    }
  ]
}
```

### GET /api/v1/governance/summary

Get a high-level governance summary across all ontologies.

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/governance/summary"
```

**Response (200):**

```json
{
  "total_ontologies": 12,
  "compliant_ontologies": 10,
  "total_entity_types": 87,
  "sensitive_properties": 34,
  "active_rules": 156,
  "audit_entries_30d": 2841,
  "compliance_score": 0.92
}
```
