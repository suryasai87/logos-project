# LOGOS — Linked Ontology Governance Open Standard

> **Define meaning once. Reason everywhere. Govern always.**

[![License](https://img.shields.io/badge/License-Apache_2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8.svg)](https://go.dev)
[![React](https://img.shields.io/badge/React-18-61DAFB.svg)](https://react.dev)

LOGOS is an open-source ontology engine for the lakehouse era. It provides
semantic modeling, OWL 2 QL reasoning, SPARQL-to-SQL translation, SHACL
validation, and compliance governance — all in a single Go binary with an
embedded React UI.

## Architecture

```mermaid
graph TB
    CLI[CLI / REST API] --> Engine
    MCP[MCP Server] --> Engine
    UI[React UI] --> API[REST API]
    Engine --> Reasoner[OWL 2 QL Reasoner]
    Engine --> SPARQL[SPARQL Parser + Translator]
    Engine --> SHACL[SHACL Validator]
    Engine --> Gov[Governance Engine]
    Gov --> HIPAA
    Gov --> SOC2[SOC 2]
    Gov --> GDPR
    SPARQL --> SparkSQL[Spark SQL]
    SPARQL --> PostgreSQL
    Engine --> Storage
    Storage --> Memory
    Storage --> Delta[Delta Lake]
    Storage --> PG[PostgreSQL / Lakebase]
```

## Features

- **Ontology Modeling** — Entity types, relationships, properties, constraints
- **OWL 2 QL Reasoning** — Transitive closure, inference, consistency checking
- **SPARQL 1.1** — Parse SPARQL, translate to Spark SQL or PostgreSQL
- **SHACL Validation** — Shape-based constraint validation
- **Compliance** — HIPAA PHI detection, SOC 2, GDPR, FIPS 140-2
- **MCP Server** — Model Context Protocol for AI agent integration
- **Multi-Platform** — Databricks Apps, Docker, Kubernetes, Terraform

## Quick Start

```bash
# Build
make build

# Run server
./bin/logos serve --addr :8080

# Validate an ontology
./bin/logos validate --file examples/healthcare/ontology.json

# Execute SPARQL
./bin/logos query --ontology healthcare --sparql "SELECT ?p WHERE { ?p a :Patient }"
```

## Deploy to Databricks

```bash
cd deploy/databricks
databricks bundle deploy
databricks apps deploy logos
```

## Project Structure

```
logos/
├── cmd/              # CLI and server entry points
├── pkg/
│   ├── ontology/     # Model types, reasoner, validator
│   ├── sparql/       # Parser, translator, optimizer
│   ├── shacl/        # SHACL validation engine
│   ├── r2rml/        # R2RML data mapping
│   ├── governance/   # RBAC, audit, compliance (HIPAA/SOC2/GDPR)
│   ├── storage/      # Memory, Delta Lake, PostgreSQL backends
│   ├── api/          # REST and gRPC handlers
│   ├── mcp/          # Model Context Protocol server
│   └── interchange/  # OWL, RDF, OSI format support
├── ui/               # React 18 + TypeScript + Tailwind
├── deploy/           # Databricks, Docker, K8s, Terraform
├── examples/         # Sample ontologies (healthcare, finance, supply chain)
└── docs/             # Architecture, API, guides
```

## License

Apache License 2.0 — See [LICENSE](LICENSE) for details.
