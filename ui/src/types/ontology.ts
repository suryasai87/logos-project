// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

/** Core ontology model matching the Go backend types */

export interface Ontology {
  id: string;
  name: string;
  namespace: string;
  version: string;
  description: string;
  entity_types: EntityType[];
  relationship_types: RelationshipType[];
  rules: Rule[];
  data_bindings: DataBinding[];
  status: OntologyStatus;
  created_at: string;
  updated_at: string;
  created_by: string;
}

export type OntologyStatus = "draft" | "active" | "deprecated" | "archived";

export interface EntityType {
  name: string;
  description: string;
  properties: Property[];
  constraints: Constraint[];
  tags: Record<string, string>;
}

export interface Property {
  name: string;
  type: PropertyType;
  required: boolean;
  description: string;
  default_value?: string;
  validation?: string;
  indexed: boolean;
}

export type PropertyType =
  | "string"
  | "integer"
  | "float"
  | "boolean"
  | "datetime"
  | "uri"
  | "json"
  | "binary";

export interface Constraint {
  type: ConstraintType;
  expression: string;
  message: string;
}

export type ConstraintType =
  | "unique"
  | "not_null"
  | "range"
  | "pattern"
  | "custom";

export interface RelationshipType {
  name: string;
  description: string;
  source_entity: string;
  target_entity: string;
  cardinality: Cardinality;
  properties: Property[];
  inverse_name?: string;
}

export type Cardinality =
  | "one_to_one"
  | "one_to_many"
  | "many_to_one"
  | "many_to_many";

export interface Rule {
  id: string;
  name: string;
  description: string;
  type: RuleType;
  expression: string;
  severity: Severity;
  enabled: boolean;
}

export type RuleType =
  | "validation"
  | "derivation"
  | "constraint"
  | "trigger"
  | "policy";

export type Severity = "error" | "warning" | "info";

export interface DataBinding {
  id: string;
  entity_type: string;
  source_type: SourceType;
  connection_string: string;
  query: string;
  sync_mode: SyncMode;
  schedule?: string;
  last_sync?: string;
  status: BindingStatus;
}

export type SourceType =
  | "postgresql"
  | "mysql"
  | "sparql_endpoint"
  | "rest_api"
  | "csv"
  | "json";

export type SyncMode = "full" | "incremental" | "streaming";

export type BindingStatus = "active" | "paused" | "error" | "initializing";

export interface AuditEntry {
  id: string;
  ontology_id: string;
  action: string;
  user: string;
  timestamp: string;
  changes: Record<string, unknown>;
}
