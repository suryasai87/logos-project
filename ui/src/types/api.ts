// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import type { Ontology, AuditEntry } from "./ontology";

/** API response wrapper for list endpoints */
export interface ListResponse<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

/** Standard error response from the API */
export interface ErrorResponse {
  error: string;
  code: string;
  details?: Record<string, unknown>;
}

/** SPARQL query result */
export interface SPARQLResult {
  columns: string[];
  rows: Record<string, SPARQLValue>[];
  execution_time_ms: number;
}

export interface SPARQLValue {
  type: "uri" | "literal" | "bnode";
  value: string;
  datatype?: string;
  lang?: string;
}

/** Compliance report for an ontology */
export interface ComplianceReport {
  ontology_id: string;
  ontology_name: string;
  timestamp: string;
  overall_score: number;
  checks: ComplianceCheck[];
  violations: ComplianceViolation[];
}

export interface ComplianceCheck {
  name: string;
  status: "pass" | "fail" | "warning" | "skipped";
  message: string;
  category: string;
}

export interface ComplianceViolation {
  rule_id: string;
  rule_name: string;
  severity: "error" | "warning" | "info";
  entity: string;
  property?: string;
  message: string;
  suggestion?: string;
}

/** API query parameters */
export interface ListParams {
  page?: number;
  page_size?: number;
  search?: string;
  status?: string;
  sort_by?: string;
  sort_order?: "asc" | "desc";
}

/** Type aliases for common responses */
export type OntologyListResponse = ListResponse<Ontology>;
export type AuditListResponse = ListResponse<AuditEntry>;
