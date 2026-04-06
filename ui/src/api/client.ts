// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import type { ListParams, SPARQLResult, ComplianceReport, OntologyListResponse, AuditListResponse } from "@/types/api";
import type { Ontology } from "@/types/ontology";

const BASE = "/api/v1";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE}${path}`, {
    headers: { "Content-Type": "application/json" },
    ...init,
  });
  if (!res.ok) throw new Error(`API ${res.status}: ${res.statusText}`);
  return res.json() as Promise<T>;
}

/** Generic helpers used by dashboard / governance / settings hooks */
export const api = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body: unknown) =>
    request<T>(path, { method: "POST", body: JSON.stringify(body) }),
  put: <T>(path: string, body: unknown) =>
    request<T>(path, { method: "PUT", body: JSON.stringify(body) }),
};

/* ------------------------------------------------------------------ */
/*  Named functions consumed by useOntologies                         */
/* ------------------------------------------------------------------ */

function toQS(params?: ListParams): string {
  if (!params) return "";
  const qs = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined) qs.set(k, String(v));
  }
  const s = qs.toString();
  return s ? `?${s}` : "";
}

export function fetchOntologies(params?: ListParams) {
  return request<OntologyListResponse>(`/ontologies${toQS(params)}`);
}

export function fetchOntology(id: string) {
  return request<Ontology>(`/ontologies/${id}`);
}

export function createOntology(data: Partial<Ontology>) {
  return api.post<Ontology>("/ontologies", data);
}

export function updateOntology(id: string, data: Partial<Ontology>) {
  return api.put<Ontology>(`/ontologies/${id}`, data);
}

export function deleteOntology(id: string) {
  return request<void>(`/ontologies/${id}`, { method: "DELETE" });
}

export function executeSPARQL(ontologyId: string, query: string) {
  return api.post<SPARQLResult>(`/ontologies/${ontologyId}/sparql`, { query });
}

export function getCompliance(ontologyId: string) {
  return request<ComplianceReport>(`/ontologies/${ontologyId}/compliance`);
}

export function getAuditTrail(ontologyId: string, params?: ListParams) {
  return request<AuditListResponse>(`/ontologies/${ontologyId}/audit${toQS(params)}`);
}
