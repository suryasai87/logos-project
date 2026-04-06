// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { useState } from "react";
import { ComplianceCard } from "@/components/governance/ComplianceCard";
import { AuditTrail } from "@/components/governance/AuditTrail";
import { useComplianceCards, useAuditTrail } from "@/hooks/useGovernance";

export default function GovernanceCenter() {
  const { data: cards = [] } = useComplianceCards();

  const [filters, setFilters] = useState<{
    dateRange?: [string, string];
    user?: string;
    action?: string;
  }>({});

  const { data: auditEntries = [] } = useAuditTrail(filters);

  const handleFilterChange = (f: {
    dateFrom: string;
    dateTo: string;
    user: string;
    action: string;
  }) => {
    setFilters({
      dateRange:
        f.dateFrom && f.dateTo ? [f.dateFrom, f.dateTo] : undefined,
      user: f.user || undefined,
      action: f.action || undefined,
    });
  };

  return (
    <div className="space-y-8 p-6">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-bold text-dark-100">
          Governance Center
        </h1>
        <p className="mt-1 text-sm text-dark-400">
          Compliance standards, audit trail, and policy controls
        </p>
      </div>

      {/* Compliance cards - 3-column grid */}
      <div className="grid grid-cols-1 gap-5 md:grid-cols-3">
        {cards.map((card, i) => (
          <ComplianceCard key={card.title} card={card} index={i} />
        ))}
      </div>

      {/* Audit trail with filters */}
      <AuditTrail entries={auditEntries} onFilterChange={handleFilterChange} />
    </div>
  );
}
