# LOGOS Architecture Overview

This document describes the high-level architecture of LOGOS, an open-source ontology governance platform that bridges semantic knowledge graphs with physical data infrastructure.

## System Diagram

```mermaid
flowchart TB
    subgraph Clients
        CLI["logos CLI"]
        UI["React UI"]
        MCP_Client["MCP Client<br/>(Claude Desktop)"]
    end

    subgraph API_Layer["API Layer"]
        REST["REST API Server<br/>(gorilla/mux)"]
        GRPC["gRPC Server"]
        MCP_Server["MCP Server<br/>(JSON-RPC 2.0 / SSE)"]
    end

    subgraph Core_Engine["Core Engine"]
        Ontology["Ontology Manager"]
        Reasoner["Reasoner"]
        SPARQL["SPARQL Engine"]
        SHACL["SHACL Validator"]
        R2RML["R2RML Mapper"]
        Governance["Governance<br/>(RBAC, Audit, Compliance)"]
    end

    subgraph Storage_Layer["Storage Layer"]
        DeltaLake["Delta Lake<br/>(Databricks / Spark)"]
        Postgres["PostgreSQL"]
        Memory["In-Memory Store<br/>(testing)"]
    end

    CLI --> REST
    UI --> REST
    MCP_Client --> MCP_Server

    REST --> Ontology
    REST --> SPARQL
    REST --> Governance
    GRPC --> Ontology
    GRPC --> SPARQL
    MCP_Server --> Ontology
    MCP_Server --> SPARQL

    Ontology --> SHACL
    Ontology --> Reasoner
    Ontology --> R2RML
    SPARQL --> R2RML
    SPARQL --> Reasoner

    Ontology --> DeltaLake
    Ontology --> Postgres
    Ontology --> Memory
    SPARQL --> DeltaLake
    SPARQL --> Postgres
    Governance --> Postgres
```

## Component Descriptions

### API Layer

| Component | Package | Description |
|-----------|---------|-------------|
| **REST API Server** | `pkg/api/rest` | HTTP/JSON API built on gorilla/mux. Serves ontology CRUD, SPARQL execution, governance queries, and health checks under the `/api/v1` prefix. Applies request-ID tracking, structured logging, panic recovery, CORS, and content-type middleware. |
| **gRPC Server** | `pkg/api/grpc` | Protocol Buffers API defined in `api/proto/`. Provides the same operations as REST with strong typing and streaming support. Intended for service-to-service communication. |
| **MCP Server** | `pkg/mcp/server` | Implements the Model Context Protocol over JSON-RPC 2.0 with SSE transport. Exposes ontology operations as tools and ontology data as resources so that AI assistants (Claude Desktop, etc.) can interact with LOGOS natively. |

### Core Engine

| Component | Package | Description |
|-----------|---------|-------------|
| **Ontology Manager** | `pkg/ontology/model` | Central domain model. Defines `Ontology`, `EntityType`, `Property`, `RelationshipType`, `Rule`, `DataBinding`, and `Constraint` types with full validation. |
| **Reasoner** | `pkg/ontology/reasoner` | Performs inference over the ontology graph -- resolving transitive relationships, inheritance hierarchies, and rule evaluation. |
| **SPARQL Engine** | `pkg/sparql` | Parses SPARQL queries (`pkg/sparql/parser`), optimizes them (`pkg/sparql/optimizer`), and translates them to dialect-specific SQL (`pkg/sparql/translator`) targeting Spark SQL, PostgreSQL, or ANSI SQL. |
| **SHACL Validator** | `pkg/shacl` | Validates ontology instances against SHACL shapes. Parses SHACL constraint definitions and produces conformance reports. |
| **R2RML Mapper** | `pkg/r2rml` | Maps between ontology entity types and physical table schemas using the R2RML standard. Consumed by the SPARQL translator to resolve property-to-column mappings. |
| **Governance** | `pkg/governance` | Role-based access control (`governance/rbac`), audit trail (`governance/audit`), and compliance checking (`governance/compliance`). |

### Storage Layer

| Component | Package | Description |
|-----------|---------|-------------|
| **Delta Lake** | `pkg/storage/delta` | Production storage backend for Databricks environments. Reads and writes ontology definitions and instance data via Delta Lake tables with Unity Catalog integration. |
| **PostgreSQL** | `pkg/storage/postgres` | General-purpose relational backend. Stores ontology metadata, audit logs, and governance state. Suitable for standalone deployments. |
| **In-Memory** | `pkg/storage/memory` | Ephemeral store for unit tests and local development. Implements the same `storage.Store` interface as production backends. |

### Frontend

| Component | Path | Description |
|-----------|------|-------------|
| **React UI** | `ui/` | Single-page application built with React, TypeScript, Vite, and Tailwind CSS. Provides a visual ontology editor, SPARQL query console, and governance dashboard. |

## Data Flow

### Ontology Creation

1. Client sends a `POST /api/v1/ontologies` request with the ontology definition (JSON or YAML).
2. The REST server deserializes the payload into a `model.Ontology` and calls `Ontology.Validate()`.
3. SHACL validation runs against any declared shapes.
4. The ontology is persisted to the configured storage backend.
5. An audit entry is recorded via the governance audit subsystem.

### SPARQL Query Execution

1. Client sends a `POST /api/v1/sparql` request containing the SPARQL query string.
2. The SPARQL parser produces an AST (`pkg/sparql/parser`).
3. The optimizer rewrites the AST for efficient execution.
4. The translator resolves entity types and properties through R2RML data bindings, then generates dialect-specific SQL (Spark SQL, PostgreSQL, or ANSI SQL).
5. The generated SQL executes against the storage backend.
6. Results are serialized as JSON and returned.

### MCP Tool Invocation

1. An AI assistant (e.g., Claude Desktop) connects to the MCP server via SSE.
2. The client sends a `tools/call` JSON-RPC request specifying the tool name and arguments.
3. The MCP server dispatches to the appropriate tool implementation (e.g., `logos_sparql_query`).
4. The tool executes against the core engine and returns structured results.

## Security Model

### Authentication

- **OAuth 2.0 Bearer Tokens** -- All REST and gRPC endpoints require a valid bearer token in the `Authorization` header.
- **MCP Authentication** -- The MCP server validates tokens during the `initialize` handshake.

### Authorization

- **Role-Based Access Control (RBAC)** -- Defined in `pkg/governance/rbac`. Roles include `admin`, `editor`, `viewer`, and `auditor`. Permissions are scoped to individual ontologies.
- **Property-Level Sensitivity** -- Each property declares a `PHILevel` (None, Low, Medium, High, Restricted). The API enforces redaction or access denial based on the caller's clearance level.

### Audit

- Every mutating operation produces an `AuditEntry` with timestamp, user, action, resource, and details.
- Audit logs are queryable via `GET /api/v1/audit` with time-range and user filters.

### Encryption

- **In Transit** -- TLS 1.3 for all API endpoints.
- **At Rest** -- Delegated to the storage backend (Delta Lake encryption, PostgreSQL TDE, etc.).
- **Field-Level** -- The `internal/crypto` package provides field-level encryption for properties marked as sensitive.

## Technology Rationale

| Choice | Rationale |
|--------|-----------|
| **Go** | Strong concurrency model, single-binary deployment, excellent performance for graph traversal and query translation. Apache-licensed ecosystem. |
| **React + TypeScript + Vite** | Industry-standard frontend stack with type safety. Vite provides fast development iteration. Tailwind CSS keeps styling consistent without heavy dependencies. |
| **gorilla/mux** | Mature, well-tested HTTP router with middleware support. Lightweight and easy to extend. |
| **gRPC + Protocol Buffers** | Efficient binary serialization for service-to-service communication. Code generation ensures API contracts stay in sync. |
| **Delta Lake** | ACID transactions, time travel, and Unity Catalog integration make it ideal for governed data environments on Databricks. |
| **PostgreSQL** | Battle-tested relational database for standalone deployments. Rich indexing and JSON support for ontology metadata. |
| **SPARQL** | W3C standard for querying RDF-like graphs. Familiar to knowledge-graph practitioners. Translating to SQL enables execution on existing data infrastructure. |
| **R2RML** | W3C standard for mapping relational data to RDF. Provides a declarative, portable way to bind ontology concepts to physical tables. |
| **SHACL** | W3C standard for validating RDF graphs against shape constraints. Ensures ontology instances conform to declared schemas. |
| **MCP (Model Context Protocol)** | Enables AI assistants to interact with LOGOS natively, making ontology governance accessible through natural language. |
