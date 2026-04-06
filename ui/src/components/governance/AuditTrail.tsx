// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Input, Select, Badge } from "@/components/common";
import type { GovernanceAuditEntry } from "@/types";

const ACTION_OPTIONS = [
  { value: "", label: "All actions" },
  { value: "policy.update", label: "Policy Update" },
  { value: "policy.create", label: "Policy Create" },
  { value: "access.grant", label: "Access Grant" },
  { value: "access.revoke", label: "Access Revoke" },
  { value: "audit.export", label: "Audit Export" },
  { value: "schema.migrate", label: "Schema Migrate" },
];

const USER_OPTIONS = [
  { value: "", label: "All users" },
  { value: "alice", label: "alice" },
  { value: "bob", label: "bob" },
  { value: "carol", label: "carol" },
  { value: "dave", label: "dave" },
];

function formatTimestamp(iso: string): string {
  return new Date(iso).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

interface Props {
  entries: GovernanceAuditEntry[];
  onFilterChange?: (filters: {
    dateFrom: string;
    dateTo: string;
    user: string;
    action: string;
  }) => void;
}

export function AuditTrail({ entries, onFilterChange }: Props) {
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [user, setUser] = useState("");
  const [action, setAction] = useState("");

  const notify = (patch: Record<string, string>) => {
    const next = { dateFrom, dateTo, user, action, ...patch };
    onFilterChange?.(next);
  };

  return (
    <div className="rounded-xl border border-dark-700 bg-dark-800/50 p-5">
      <h3 className="mb-4 text-lg font-semibold text-dark-100">
        Audit Trail
      </h3>

      {/* Filter bar */}
      <div className="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-4">
        <Input
          type="date"
          label="From"
          value={dateFrom}
          onChange={(e: React.ChangeEvent<HTMLInputElement>) => {
            setDateFrom(e.target.value);
            notify({ dateFrom: e.target.value });
          }}
        />
        <Input
          type="date"
          label="To"
          value={dateTo}
          onChange={(e: React.ChangeEvent<HTMLInputElement>) => {
            setDateTo(e.target.value);
            notify({ dateTo: e.target.value });
          }}
        />
        <Select
          label="User"
          options={USER_OPTIONS}
          value={user}
          onChange={(e: React.ChangeEvent<HTMLSelectElement>) => {
            setUser(e.target.value);
            notify({ user: e.target.value });
          }}
        />
        <Select
          label="Action"
          options={ACTION_OPTIONS}
          value={action}
          onChange={(e: React.ChangeEvent<HTMLSelectElement>) => {
            setAction(e.target.value);
            notify({ action: e.target.value });
          }}
        />
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-dark-700 text-xs uppercase text-dark-400">
              <th className="px-3 py-2">Time</th>
              <th className="px-3 py-2">User</th>
              <th className="px-3 py-2">Action</th>
              <th className="px-3 py-2">Resource</th>
            </tr>
          </thead>
          <tbody>
            <AnimatePresence>
              {entries.map((entry) => (
                <motion.tr
                  key={entry.id}
                  initial={{ opacity: 0 }}
                  animate={{ opacity: 1 }}
                  exit={{ opacity: 0 }}
                  className="border-b border-dark-700/50 hover:bg-dark-700/30"
                >
                  <td className="whitespace-nowrap px-3 py-2.5 text-dark-400">
                    {formatTimestamp(entry.timestamp)}
                  </td>
                  <td className="px-3 py-2.5">
                    <Badge variant="blue">{entry.user}</Badge>
                  </td>
                  <td className="px-3 py-2.5 font-mono text-xs text-dark-300">
                    {entry.action}
                  </td>
                  <td className="px-3 py-2.5 text-dark-200">
                    {entry.resource}
                  </td>
                </motion.tr>
              ))}
            </AnimatePresence>
          </tbody>
        </table>
      </div>
    </div>
  );
}
