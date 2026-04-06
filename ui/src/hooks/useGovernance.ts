// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { useQuery } from "@tanstack/react-query";
import { api } from "@/api/client";
import type { ComplianceCardData, GovernanceAuditEntry } from "@/types";

export function useComplianceCards() {
  return useQuery<ComplianceCardData[]>({
    queryKey: ["governance", "compliance-cards"],
    queryFn: () => api.get("/governance/compliance"),
    placeholderData: [
      {
        title: "HIPAA",
        description: "Health Insurance Portability and Accountability Act compliance controls",
        score: 96,
        items: [
          { id: "h1", label: "PHI encryption at rest", completed: true },
          { id: "h2", label: "Access audit logging enabled", completed: true },
          { id: "h3", label: "Minimum necessary access controls", completed: true },
          { id: "h4", label: "BAA agreements on file", completed: false },
        ],
      },
      {
        title: "Security",
        description: "SOC 2 Type II security controls and best practices",
        score: 89,
        items: [
          { id: "s1", label: "MFA enforced for all users", completed: true },
          { id: "s2", label: "TLS 1.3 for data in transit", completed: true },
          { id: "s3", label: "Vulnerability scan passed", completed: false },
          { id: "s4", label: "Incident response plan reviewed", completed: true },
        ],
      },
      {
        title: "Supply Chain",
        description: "SBOM tracking, dependency auditing, and provenance verification",
        score: 74,
        items: [
          { id: "sc1", label: "SBOM generated for all artifacts", completed: true },
          { id: "sc2", label: "No critical CVEs in dependencies", completed: false },
          { id: "sc3", label: "Signed container images", completed: true },
          { id: "sc4", label: "Provenance attestations verified", completed: false },
        ],
      },
    ],
  });
}

export function useAuditTrail(filters?: {
  dateRange?: [string, string];
  user?: string;
  action?: string;
}) {
  return useQuery<GovernanceAuditEntry[]>({
    queryKey: ["governance", "audit", filters],
    queryFn: () => {
      const params = new URLSearchParams();
      if (filters?.dateRange) {
        params.set("from", filters.dateRange[0]);
        params.set("to", filters.dateRange[1]);
      }
      if (filters?.user) params.set("user", filters.user);
      if (filters?.action) params.set("action", filters.action);
      const qs = params.toString();
      return api.get(`/governance/audit${qs ? `?${qs}` : ""}`);
    },
    placeholderData: [
      { id: "a1", timestamp: "2024-12-02T14:32:00Z", user: "alice", action: "policy.update", resource: "HIPAA encryption rule" },
      { id: "a2", timestamp: "2024-12-02T13:15:00Z", user: "bob", action: "access.grant", resource: "Supply Chain ontology" },
      { id: "a3", timestamp: "2024-12-02T11:48:00Z", user: "carol", action: "audit.export", resource: "SOC 2 evidence pack" },
      { id: "a4", timestamp: "2024-12-02T10:05:00Z", user: "dave", action: "schema.migrate", resource: "Financial Services v3" },
      { id: "a5", timestamp: "2024-12-01T18:22:00Z", user: "alice", action: "policy.create", resource: "GDPR right-to-erasure" },
      { id: "a6", timestamp: "2024-12-01T16:00:00Z", user: "bob", action: "access.revoke", resource: "IoT Telemetry" },
    ],
  });
}
