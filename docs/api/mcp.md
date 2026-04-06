# LOGOS MCP Server

LOGOS exposes an [MCP (Model Context Protocol)](https://modelcontextprotocol.io/) server that enables AI assistants to interact with ontologies, execute SPARQL queries, and check governance compliance through natural language.

## Transport

The LOGOS MCP server uses **SSE (Server-Sent Events)** transport over HTTP. The default endpoint is:

```
http://localhost:8080/mcp/sse
```

The server implements the MCP protocol version `2024-11-05` over JSON-RPC 2.0.

## Available Tools

### logos_ontology_list

List ontologies in the LOGOS catalog with optional filtering.

**Input Schema:**

```json
{
  "type": "object",
  "properties": {
    "catalog": {
      "type": "string",
      "description": "Filter ontologies by catalog namespace."
    },
    "schema": {
      "type": "string",
      "description": "Filter ontologies by schema tag."
    }
  }
}
```

**Example Call:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "logos_ontology_list",
    "arguments": {
      "catalog": "healthcare"
    }
  }
}
```

**Example Response:**

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "[{\"id\":\"ont-abc123\",\"name\":\"HLS Patient Ontology\",\"namespace\":\"healthcare.hls_amer\"}]"
      }
    ]
  }
}
```

### logos_ontology_get

Retrieve a single ontology by ID, including all entity types, relationships, and rules.

**Input Schema:**

```json
{
  "type": "object",
  "properties": {
    "id": {
      "type": "string",
      "description": "The ontology ID to retrieve."
    }
  },
  "required": ["id"]
}
```

### logos_entity_search

Search for entity types across ontologies by name, description, or property.

**Input Schema:**

```json
{
  "type": "object",
  "properties": {
    "query": {
      "type": "string",
      "description": "Search term to match against entity type names and descriptions."
    },
    "ontology_id": {
      "type": "string",
      "description": "Limit search to a specific ontology."
    }
  },
  "required": ["query"]
}
```

### logos_sparql_query

Execute a SPARQL query against the LOGOS knowledge graph.

**Input Schema:**

```json
{
  "type": "object",
  "properties": {
    "query": {
      "type": "string",
      "description": "The SPARQL query to execute."
    },
    "ontology_id": {
      "type": "string",
      "description": "The ontology context for resolving entity types and bindings."
    },
    "explain": {
      "type": "boolean",
      "description": "If true, include the generated SQL in the response."
    }
  },
  "required": ["query"]
}
```

**Example Call:**

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "logos_sparql_query",
    "arguments": {
      "query": "SELECT ?name WHERE { ?p a :Patient . ?p :patient_name ?name }",
      "explain": true
    }
  }
}
```

### logos_graph_traverse

Traverse the ontology graph from a starting entity, following relationship edges.

**Input Schema:**

```json
{
  "type": "object",
  "properties": {
    "start_entity": {
      "type": "string",
      "description": "The entity type ID to start traversal from."
    },
    "relationship": {
      "type": "string",
      "description": "The relationship type to follow."
    },
    "depth": {
      "type": "integer",
      "description": "Maximum traversal depth (default: 3)."
    },
    "ontology_id": {
      "type": "string",
      "description": "The ontology to traverse."
    }
  },
  "required": ["start_entity", "ontology_id"]
}
```

### logos_lineage

Retrieve data lineage information for an entity type, showing upstream and downstream dependencies.

**Input Schema:**

```json
{
  "type": "object",
  "properties": {
    "entity_type_id": {
      "type": "string",
      "description": "The entity type to trace lineage for."
    },
    "direction": {
      "type": "string",
      "enum": ["upstream", "downstream", "both"],
      "description": "Direction of lineage traversal (default: both)."
    },
    "ontology_id": {
      "type": "string",
      "description": "The ontology context."
    }
  },
  "required": ["entity_type_id", "ontology_id"]
}
```

### logos_compliance_check

Run a compliance check on an ontology and return violations.

**Input Schema:**

```json
{
  "type": "object",
  "properties": {
    "ontology_id": {
      "type": "string",
      "description": "The ontology ID to check."
    }
  },
  "required": ["ontology_id"]
}
```

## Available Resources

MCP resources provide read-only access to ontology data through URI templates.

### Ontology Resource

| Property | Value |
|----------|-------|
| **URI Template** | `logos://ontology/{ontology_id}` |
| **Name** | `LOGOS Ontology` |
| **Description** | Full ontology definition including entity types, relationships, and rules |
| **MIME Type** | `application/json` |

### Entity Types Resource

| Property | Value |
|----------|-------|
| **URI Template** | `logos://ontology/{ontology_id}/entities` |
| **Name** | `Entity Types` |
| **Description** | All entity types within an ontology |
| **MIME Type** | `application/json` |

### Relationships Resource

| Property | Value |
|----------|-------|
| **URI Template** | `logos://ontology/{ontology_id}/relationships` |
| **Name** | `Relationship Types` |
| **Description** | All relationship types within an ontology |
| **MIME Type** | `application/json` |

### Governance Report Resource

| Property | Value |
|----------|-------|
| **URI Template** | `logos://governance/{ontology_id}/report` |
| **Name** | `Governance Report` |
| **Description** | Compliance report for an ontology |
| **MIME Type** | `application/json` |

## Integration with Claude Desktop

### Configuration

Add the following to your Claude Desktop MCP configuration file (`~/.claude/mcp.json` on macOS):

```json
{
  "mcpServers": {
    "logos": {
      "command": "logos-server",
      "args": ["mcp", "--transport", "sse"],
      "env": {
        "LOGOS_STORAGE_BACKEND": "postgres",
        "LOGOS_DATABASE_URL": "postgres://localhost:5432/logos",
        "LOGOS_AUTH_TOKEN": "your-token-here"
      }
    }
  }
}
```

Alternatively, connect to a running LOGOS server:

```json
{
  "mcpServers": {
    "logos": {
      "url": "http://localhost:8080/mcp/sse"
    }
  }
}
```

### Usage Examples

Once configured, you can interact with LOGOS through natural language in Claude Desktop:

- "List all healthcare ontologies in LOGOS"
- "Show me the entity types in the HLS Patient Ontology"
- "Run a SPARQL query to find all patients with encounters in the last 30 days"
- "Check compliance for the patient ontology"
- "What is the lineage of the Encounter entity type?"
- "Traverse the graph from Patient following hasDiagnosis relationships"

## Protocol Details

### Initialize Handshake

On connection, the client sends an `initialize` request:

```json
{
  "jsonrpc": "2.0",
  "id": 0,
  "method": "initialize",
  "params": {
    "protocolVersion": "2024-11-05",
    "capabilities": {
      "roots": {"listChanged": true}
    },
    "clientInfo": {
      "name": "claude-desktop",
      "version": "1.0.0"
    }
  }
}
```

The server responds with its capabilities:

```json
{
  "jsonrpc": "2.0",
  "id": 0,
  "result": {
    "protocolVersion": "2024-11-05",
    "capabilities": {
      "tools": {"listChanged": false},
      "resources": {"subscribe": false, "listChanged": false}
    },
    "serverInfo": {
      "name": "logos-mcp",
      "version": "0.1.0"
    }
  }
}
```

### Error Handling

MCP errors follow JSON-RPC 2.0 conventions:

| Code | Name | Description |
|------|------|-------------|
| -32700 | Parse Error | Invalid JSON |
| -32600 | Invalid Request | Malformed JSON-RPC request |
| -32601 | Method Not Found | Unknown method |
| -32602 | Invalid Params | Invalid tool arguments |
| -32603 | Internal Error | Server-side error |
