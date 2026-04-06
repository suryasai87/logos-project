# LOGOS Quickstart Guide

Get LOGOS running locally and create your first ontology in under 10 minutes.

## Prerequisites

| Requirement | Minimum Version | Check |
|-------------|----------------|-------|
| Go | 1.22+ | `go version` |
| Node.js | 20+ | `node --version` |
| PostgreSQL | 14+ (optional) | `psql --version` |
| Databricks CLI | 0.200+ (optional, for deployment) | `databricks --version` |

## 1. Clone and Build

```bash
# Clone the repository
git clone https://github.com/logos-project/logos.git
cd logos

# Build the CLI and server
make build

# Verify the build
./bin/logos version
./bin/logos-server version
```

This produces two binaries in `./bin/`:
- **`logos`** -- CLI for interacting with a LOGOS server
- **`logos-server`** -- The API server (REST, gRPC, MCP)

## 2. Start the Server

### Option A: In-Memory (quickest, no database needed)

```bash
./bin/logos-server start --storage memory --port 8080
```

This uses an ephemeral in-memory store. Data is lost when the server stops. Ideal for exploration and testing.

### Option B: PostgreSQL (persistent)

```bash
# Create the database
createdb logos

# Start with PostgreSQL storage
export LOGOS_DATABASE_URL="postgres://localhost:5432/logos?sslmode=disable"
./bin/logos-server start --storage postgres --port 8080
```

The server runs database migrations automatically on first start.

### Verify the Server

```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl http://localhost:8080/health/ready
# {"status":"ready","checks":{"storage":"ok","governance":"ok"}}
```

## 3. Create Your First Ontology

Create a healthcare ontology with Patient, Encounter, and Condition entity types.

Save the following as `healthcare-ontology.json`:

```json
{
  "name": "Healthcare Demo",
  "namespace": "healthcare.demo",
  "version": {"major": 1, "minor": 0, "patch": 0},
  "description": "A demonstration healthcare ontology with patients, encounters, and conditions.",
  "entity_types": [
    {
      "id": "patient",
      "name": "Patient",
      "description": "A person receiving healthcare services",
      "properties": [
        {"id": "patient_id", "name": "Patient ID", "data_type": "String", "required": true, "unique": true, "indexed": true, "sensitive": false},
        {"id": "name", "name": "Full Name", "data_type": "String", "required": true, "unique": false, "indexed": true, "sensitive": true},
        {"id": "date_of_birth", "name": "Date of Birth", "data_type": "Date", "required": true, "unique": false, "indexed": false, "sensitive": true},
        {"id": "mrn", "name": "Medical Record Number", "data_type": "String", "required": true, "unique": true, "indexed": true, "sensitive": true}
      ]
    },
    {
      "id": "encounter",
      "name": "Encounter",
      "description": "A clinical encounter between a patient and a provider",
      "properties": [
        {"id": "encounter_id", "name": "Encounter ID", "data_type": "String", "required": true, "unique": true, "indexed": true, "sensitive": false},
        {"id": "encounter_date", "name": "Encounter Date", "data_type": "DateTime", "required": true, "unique": false, "indexed": true, "sensitive": false},
        {"id": "encounter_type", "name": "Type", "data_type": "String", "required": true, "unique": false, "indexed": false, "sensitive": false},
        {"id": "notes", "name": "Clinical Notes", "data_type": "String", "required": false, "unique": false, "indexed": false, "sensitive": true}
      ]
    },
    {
      "id": "condition",
      "name": "Condition",
      "description": "A diagnosed medical condition",
      "properties": [
        {"id": "condition_id", "name": "Condition ID", "data_type": "String", "required": true, "unique": true, "indexed": true, "sensitive": false},
        {"id": "icd10_code", "name": "ICD-10 Code", "data_type": "String", "required": true, "unique": false, "indexed": true, "sensitive": false},
        {"id": "description", "name": "Description", "data_type": "String", "required": true, "unique": false, "indexed": false, "sensitive": false},
        {"id": "onset_date", "name": "Onset Date", "data_type": "Date", "required": false, "unique": false, "indexed": false, "sensitive": false}
      ]
    }
  ],
  "rel_types": [
    {
      "id": "has_encounter",
      "name": "hasEncounter",
      "description": "Links a patient to their clinical encounters",
      "source_type": "patient",
      "target_type": "encounter",
      "cardinality": "OneToMany",
      "inverse": "forPatient",
      "traversable": true
    },
    {
      "id": "has_diagnosis",
      "name": "hasDiagnosis",
      "description": "Links an encounter to diagnosed conditions",
      "source_type": "encounter",
      "target_type": "condition",
      "cardinality": "ManyToMany",
      "inverse": "diagnosedIn",
      "traversable": true
    }
  ],
  "rules": [
    {
      "id": "rule-phi-check",
      "name": "PHI Completeness",
      "description": "Alert when sensitive properties lack PHI classification",
      "condition": "?p :sensitive true . FILTER NOT EXISTS { ?p :phi_level ?level }",
      "action": {"type": "Alert", "config": {"severity": "warning"}},
      "enabled": true
    }
  ]
}
```

Submit the ontology:

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/ontologies \
  -d @healthcare-ontology.json
```

Verify it was created:

```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/ontologies
```

## 4. Run a SPARQL Query

Query the ontology structure using SPARQL:

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/sparql \
  -d '{
    "query": "SELECT ?entity ?property ?type WHERE { ?entity a :EntityType . ?entity :hasProperty ?prop . ?prop :name ?property . ?prop :data_type ?type }",
    "explain": true
  }'
```

To query data bound to physical tables, first create a data binding:

```bash
curl -X PUT \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/ontologies/<ontology-id>" \
  -d '{ ... ontology with data bindings ... }'
```

Then query the actual data:

```bash
curl -X POST \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/sparql \
  -d '{
    "query": "SELECT ?name ?dob WHERE { ?p a :Patient . ?p :name ?name . ?p :date_of_birth ?dob }",
    "explain": true
  }'
```

The `explain` flag shows the generated SQL so you can verify the translation.

## 5. Launch the UI

```bash
cd ui
npm install
npm run dev
```

Open http://localhost:5173 in your browser. The UI connects to the API server at `http://localhost:8080` by default.

## 6. Deploy to Databricks

LOGOS includes deployment configurations for Databricks environments.

### Using Databricks Asset Bundles

```bash
cd deploy/databricks

# Configure your Databricks workspace
databricks configure --profile logos

# Deploy the server as a Databricks App
databricks bundle deploy --profile logos
```

### Using Docker

```bash
cd deploy/docker
docker build -t logos-server .
docker run -p 8080:8080 \
  -e LOGOS_STORAGE_BACKEND=delta \
  -e LOGOS_DATABRICKS_HOST=https://your-workspace.cloud.databricks.com \
  -e LOGOS_DATABRICKS_TOKEN=$DATABRICKS_TOKEN \
  logos-server
```

### Using Terraform

```bash
cd deploy/terraform
terraform init
terraform plan -var="databricks_host=https://your-workspace.cloud.databricks.com"
terraform apply
```

## Next Steps

- [SPARQL Guide](sparql-guide.md) -- Learn how SPARQL queries translate to SQL
- [Data Model](../architecture/data-model.md) -- Understand the ontology data model in depth
- [REST API Reference](../api/README.md) -- Complete API documentation
- [MCP Integration](../api/mcp.md) -- Connect LOGOS to Claude Desktop
- [Architecture Overview](../architecture/README.md) -- System design and component details
