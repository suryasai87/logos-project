// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

// Re-export existing domain types (selective to avoid conflicts)
export type {
  OntologyProperty,
  OntologyConstraint,
  DataBinding,
  EntityType,
  Relationship,
  Ontology,
  AuditEntry,
} from "./ontology";

export type {
  ListResponse,
  ErrorResponse,
  SPARQLResult,
  SPARQLValue,
  ComplianceReport,
  ComplianceCheck,
  ComplianceViolation,
  ListParams,
  OntologyListResponse,
  AuditListResponse,
} from "./api";

/* ------------------------------------------------------------------ */
/*  Dashboard                                                         */
/* ------------------------------------------------------------------ */

export interface StatItem {
  label: string;
  value: number;
  change: number;
  icon: string;
  color: string;
}

export interface OntologyHealth {
  id: string;
  name: string;
  score: number;
  entityCount: number;
  lastUpdated: string;
}

export interface ComplianceScore {
  standard: string;
  score: number;
  status: "passing" | "warning" | "failing";
}

export interface ActivityEntry {
  id: string;
  timestamp: string;
  user: string;
  action: string;
  resource: string;
}

/* ------------------------------------------------------------------ */
/*  Governance                                                        */
/* ------------------------------------------------------------------ */

export interface ChecklistItem {
  id: string;
  label: string;
  completed: boolean;
}

export interface ComplianceCardData {
  title: string;
  description: string;
  score: number;
  items: ChecklistItem[];
}

/** Governance-specific audit entry (includes resource field) */
export interface GovernanceAuditEntry {
  id: string;
  timestamp: string;
  user: string;
  action: string;
  resource: string;
}

/* ------------------------------------------------------------------ */
/*  Settings                                                          */
/* ------------------------------------------------------------------ */

export type StorageBackend = "memory" | "delta_lake" | "postgresql";

export interface ServerConfig {
  catalog: string;
  schema: string;
  endpoint: string;
  storageBackend: StorageBackend;
  oauthIssuer: string;
  oauthAudience: string;
  mcpConnected: boolean;
}
