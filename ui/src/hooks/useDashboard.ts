// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { useQuery } from "@tanstack/react-query";
import { api } from "@/api/client";
import type {
  StatItem,
  OntologyHealth,
  ComplianceScore,
  ActivityEntry,
} from "@/types";

export function useStats() {
  return useQuery<StatItem[]>({
    queryKey: ["dashboard", "stats"],
    queryFn: () => api.get("/dashboard/stats"),
    placeholderData: [
      { label: "Ontologies", value: 12, change: 8, icon: "🧬", color: "blue" },
      { label: "Entity Types", value: 248, change: 12, icon: "🔷", color: "indigo" },
      { label: "Relationships", value: 1024, change: -3, icon: "🔗", color: "emerald" },
      { label: "SPARQL Queries", value: 56, change: 24, icon: "🔍", color: "amber" },
    ],
  });
}

export function useOntologyHealth() {
  return useQuery<OntologyHealth[]>({
    queryKey: ["dashboard", "ontology-health"],
    queryFn: () => api.get("/dashboard/ontology-health"),
    placeholderData: [
      { id: "1", name: "Healthcare FHIR", score: 94, entityCount: 187, lastUpdated: "2024-12-01T10:30:00Z" },
      { id: "2", name: "Supply Chain", score: 78, entityCount: 132, lastUpdated: "2024-11-28T15:45:00Z" },
      { id: "3", name: "Financial Services", score: 88, entityCount: 95, lastUpdated: "2024-12-02T08:00:00Z" },
      { id: "4", name: "IoT Telemetry", score: 65, entityCount: 64, lastUpdated: "2024-11-25T12:00:00Z" },
    ],
  });
}

export function useComplianceScores() {
  return useQuery<ComplianceScore[]>({
    queryKey: ["dashboard", "compliance"],
    queryFn: () => api.get("/dashboard/compliance"),
    placeholderData: [
      { standard: "HIPAA", score: 96, status: "passing" },
      { standard: "SOC 2", score: 89, status: "passing" },
      { standard: "GDPR", score: 74, status: "warning" },
      { standard: "FIPS", score: 92, status: "passing" },
    ],
  });
}

export function useRecentActivity() {
  return useQuery<ActivityEntry[]>({
    queryKey: ["dashboard", "activity"],
    queryFn: () => api.get("/dashboard/activity"),
    placeholderData: [
      { id: "1", timestamp: "2024-12-02T14:32:00Z", user: "alice", action: "Created ontology", resource: "Healthcare FHIR v2" },
      { id: "2", timestamp: "2024-12-02T13:15:00Z", user: "bob", action: "Ran SPARQL query", resource: "supply-chain-audit" },
      { id: "3", timestamp: "2024-12-02T11:48:00Z", user: "carol", action: "Updated entity type", resource: "Patient" },
      { id: "4", timestamp: "2024-12-02T10:05:00Z", user: "dave", action: "Exported graph", resource: "Financial Services" },
      { id: "5", timestamp: "2024-12-01T18:22:00Z", user: "alice", action: "Deleted relationship", resource: "HAS_DIAGNOSIS" },
    ],
  });
}
