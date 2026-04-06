// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";
import { motion } from "framer-motion";
import { Badge, Button, StatusDot } from "@/components/common";

export type BindingStatus = "active" | "stale" | "error";
export type RefreshPolicy = "manual" | "hourly" | "daily" | "realtime";

export interface ColumnMapping {
  propertyName: string;
  columnName: string;
  transform?: string;
  compatible: boolean;
}

export interface BindingData {
  id: string;
  entityTypeId: string;
  entityTypeName: string;
  entityRole: "entity" | "event" | "resource" | "agent";
  catalog: string;
  schema: string;
  table: string;
  columnMappings: ColumnMapping[];
  refreshPolicy: RefreshPolicy;
  status: BindingStatus;
  lastSynced?: string;
}

interface BindingCardProps {
  binding: BindingData;
  onEdit: (id: string) => void;
  onDelete: (id: string) => void;
  onExpand: (id: string) => void;
  expanded: boolean;
}

const statusMap: Record<BindingStatus, { variant: "passing" | "warning" | "failing"; label: string; dotStatus: "active" | "warning" | "error" }> = {
  active: { variant: "passing", label: "Active", dotStatus: "active" },
  stale:  { variant: "warning", label: "Stale",  dotStatus: "warning" },
  error:  { variant: "failing", label: "Error",  dotStatus: "error" },
};

const roleIcons: Record<string, string> = {
  entity:   "\u25C6",
  event:    "\u26A1",
  resource: "\u25A0",
  agent:    "\u25CF",
};

const policyLabels: Record<RefreshPolicy, string> = {
  manual:   "Manual",
  hourly:   "Every hour",
  daily:    "Daily",
  realtime: "Realtime",
};

function formatTimestamp(iso: string): string {
  return new Date(iso).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

export function BindingCard({
  binding,
  onEdit,
  onDelete,
  onExpand,
  expanded,
}: BindingCardProps) {
  const sts = statusMap[binding.status];
  const tableRef = `${binding.catalog}.${binding.schema}.${binding.table}`;

  return (
    <motion.div
      layout
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, y: -8 }}
      transition={{ duration: 0.2, ease: "easeOut" }}
      className="rounded-xl border border-dark-700 bg-dark-800/60 p-4 transition-colors hover:border-dark-600"
    >
      {/* Header row */}
      <div className="flex items-center justify-between gap-3">
        {/* Entity side */}
        <div className="flex items-center gap-3 min-w-0">
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-primary-600/20 text-primary-400 text-lg">
            {roleIcons[binding.entityRole] ?? roleIcons.entity}
          </span>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold text-dark-100">
              {binding.entityTypeName}
            </p>
            <p className="text-xs text-dark-500 capitalize">{binding.entityRole}</p>
          </div>
        </div>

        {/* Arrow */}
        <div className="flex items-center gap-2 shrink-0">
          <motion.div
            initial={{ scaleX: 0 }}
            animate={{ scaleX: 1 }}
            transition={{ delay: 0.15, duration: 0.3 }}
            className="hidden sm:block"
          >
            <svg width="48" height="16" viewBox="0 0 48 16" className="text-dark-500">
              <line x1="0" y1="8" x2="40" y2="8" stroke="currentColor" strokeWidth="1.5" strokeDasharray="4 3" />
              <polygon points="40,4 48,8 40,12" fill="currentColor" />
            </svg>
          </motion.div>
        </div>

        {/* Table side */}
        <div className="flex items-center gap-3 min-w-0">
          <div className="min-w-0 text-right sm:text-left">
            <p className="truncate text-sm font-mono text-secondary-300" title={tableRef}>
              {tableRef}
            </p>
            <div className="mt-1 flex items-center gap-2 justify-end sm:justify-start">
              <Badge variant="blue">{binding.columnMappings.length} mappings</Badge>
              <Badge variant="neutral">{policyLabels[binding.refreshPolicy]}</Badge>
            </div>
          </div>
        </div>
      </div>

      {/* Footer row */}
      <div className="mt-3 flex items-center justify-between border-t border-dark-700/60 pt-3">
        <div className="flex items-center gap-3 text-xs text-dark-400">
          <span className="flex items-center gap-1.5">
            <StatusDot status={sts.dotStatus} pulse={binding.status === "active"} />
            <Badge variant={sts.variant}>{sts.label}</Badge>
          </span>
          {binding.lastSynced && (
            <span>Synced {formatTimestamp(binding.lastSynced)}</span>
          )}
        </div>
        <div className="flex items-center gap-1">
          <Button variant="ghost" size="sm" onClick={() => onExpand(binding.id)}>
            {expanded ? "Collapse" : "Columns"}
          </Button>
          <Button variant="ghost" size="sm" onClick={() => onEdit(binding.id)}>
            Edit
          </Button>
          <Button variant="danger" size="sm" onClick={() => onDelete(binding.id)}>
            Delete
          </Button>
        </div>
      </div>
    </motion.div>
  );
}
