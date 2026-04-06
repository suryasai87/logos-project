// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useState, useCallback, useRef, useEffect } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { PageHeader, Button, Badge, Card } from "@/components/common";
import { BindingCard } from "@/components/bindings/BindingCard";
import { ColumnMappingTable } from "@/components/bindings/ColumnMappingTable";
import { BindingEditor } from "@/components/bindings/BindingEditor";
import type { EntityType } from "@/types";
import type { BindingData, BindingStatus } from "@/components/bindings/BindingCard";

// ---------------------------------------------------------------------------
// Demo data
// ---------------------------------------------------------------------------
const DEMO_ENTITIES: EntityType[] = [
  {
    id: "e-patient",
    name: "Patient",
    role: "entity",
    properties: [
      { name: "patientId", dataType: "string", required: true, unique: true },
      { name: "name", dataType: "string", required: true },
      { name: "dateOfBirth", dataType: "date" },
      { name: "mrn", dataType: "string", unique: true, sensitive: true },
    ],
    position: { x: 0, y: 0 },
  },
  {
    id: "e-encounter",
    name: "Encounter",
    role: "event",
    properties: [
      { name: "encounterId", dataType: "string", required: true },
      { name: "patientId", dataType: "string", required: true },
      { name: "admitDate", dataType: "datetime" },
      { name: "dischargeDate", dataType: "datetime" },
    ],
    position: { x: 0, y: 0 },
  },
  {
    id: "e-medication",
    name: "Medication",
    role: "resource",
    properties: [
      { name: "rxId", dataType: "string", required: true },
      { name: "drugName", dataType: "string" },
      { name: "dosage", dataType: "string" },
    ],
    position: { x: 0, y: 0 },
  },
  {
    id: "e-provider",
    name: "Provider",
    role: "agent",
    properties: [
      { name: "npi", dataType: "string", required: true, unique: true },
      { name: "fullName", dataType: "string" },
      { name: "specialty", dataType: "string" },
    ],
    position: { x: 0, y: 0 },
  },
];

const DEMO_BINDINGS: BindingData[] = [
  {
    id: "b-1",
    entityTypeId: "e-patient",
    entityTypeName: "Patient",
    entityRole: "entity",
    catalog: "hls_catalog",
    schema: "clinical",
    table: "dim_patient",
    refreshPolicy: "daily",
    status: "active",
    lastSynced: new Date(Date.now() - 3600000).toISOString(),
    columnMappings: [
      { propertyName: "patientId", columnName: "patient_id", compatible: true },
      { propertyName: "name", columnName: "full_name", compatible: true },
      { propertyName: "dateOfBirth", columnName: "dob", transform: "CAST(dob AS DATE)", compatible: true },
      { propertyName: "mrn", columnName: "medical_record_number", compatible: true },
    ],
  },
  {
    id: "b-2",
    entityTypeId: "e-encounter",
    entityTypeName: "Encounter",
    entityRole: "event",
    catalog: "hls_catalog",
    schema: "clinical",
    table: "fact_encounter",
    refreshPolicy: "hourly",
    status: "stale",
    lastSynced: new Date(Date.now() - 86400000).toISOString(),
    columnMappings: [
      { propertyName: "encounterId", columnName: "encounter_id", compatible: true },
      { propertyName: "patientId", columnName: "patient_id", compatible: true },
      { propertyName: "admitDate", columnName: "admit_ts", transform: "TO_DATE(admit_ts)", compatible: false },
      { propertyName: "dischargeDate", columnName: "discharge_ts", compatible: true },
    ],
  },
  {
    id: "b-3",
    entityTypeId: "e-medication",
    entityTypeName: "Medication",
    entityRole: "resource",
    catalog: "hls_catalog",
    schema: "pharmacy",
    table: "dim_medication",
    refreshPolicy: "manual",
    status: "error",
    lastSynced: new Date(Date.now() - 172800000).toISOString(),
    columnMappings: [
      { propertyName: "rxId", columnName: "rx_id", compatible: true },
      { propertyName: "drugName", columnName: "drug_nm", compatible: true },
      { propertyName: "dosage", columnName: "dose_str", compatible: false },
    ],
  },
];

// ---------------------------------------------------------------------------
// Connection line SVG drawn between entity list and binding cards
// ---------------------------------------------------------------------------
interface ConnectionLine {
  id: string;
  status: BindingStatus;
}

const statusColor: Record<BindingStatus, string> = {
  active: "#10b981",
  stale: "#f59e0b",
  error: "#ef4444",
};

function ConnectionLines({ lines }: { lines: ConnectionLine[] }) {
  return (
    <svg className="pointer-events-none absolute inset-0 h-full w-full" preserveAspectRatio="none">
      <defs>
        {lines.map((l) => (
          <linearGradient key={`grad-${l.id}`} id={`grad-${l.id}`} x1="0" y1="0" x2="1" y2="0">
            <stop offset="0%" stopColor={statusColor[l.status]} stopOpacity="0.6" />
            <stop offset="100%" stopColor={statusColor[l.status]} stopOpacity="0.15" />
          </linearGradient>
        ))}
      </defs>
      {lines.map((l, idx) => {
        const yPct = ((idx + 1) / (lines.length + 1)) * 100;
        return (
          <motion.line
            key={l.id}
            x1="0%"
            y1={`${yPct}%`}
            x2="100%"
            y2={`${yPct}%`}
            stroke={`url(#grad-${l.id})`}
            strokeWidth="1.5"
            strokeDasharray="6 4"
            initial={{ pathLength: 0, opacity: 0 }}
            animate={{ pathLength: 1, opacity: 1 }}
            transition={{ delay: idx * 0.1, duration: 0.6, ease: "easeOut" }}
          />
        );
      })}
    </svg>
  );
}

// ---------------------------------------------------------------------------
// Main view
// ---------------------------------------------------------------------------
export default function DataBindings() {
  const [bindings, setBindings] = useState<BindingData[]>(DEMO_BINDINGS);
  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [editorOpen, setEditorOpen] = useState(false);
  const [editingBinding, setEditingBinding] = useState<BindingData | null>(null);
  const [filter, setFilter] = useState<"all" | BindingStatus>("all");

  // Unbound entities
  const boundEntityIds = new Set(bindings.map((b) => b.entityTypeId));
  const unboundEntities = DEMO_ENTITIES.filter((e) => !boundEntityIds.has(e.id));

  const filtered =
    filter === "all"
      ? bindings
      : bindings.filter((b) => b.status === filter);

  const handleExpand = useCallback(
    (id: string) => setExpandedId((prev) => (prev === id ? null : id)),
    [],
  );

  const handleEdit = useCallback(
    (id: string) => {
      const b = bindings.find((x) => x.id === id) ?? null;
      setEditingBinding(b);
      setEditorOpen(true);
    },
    [bindings],
  );

  const handleDelete = useCallback(
    (id: string) => setBindings((prev) => prev.filter((b) => b.id !== id)),
    [],
  );

  const handleSave = useCallback(
    (partial: Partial<BindingData>) => {
      setBindings((prev) => {
        if (partial.id) {
          return prev.map((b) => (b.id === partial.id ? { ...b, ...partial } as BindingData : b));
        }
        const newBinding: BindingData = {
          ...partial,
          id: `b-${Date.now()}`,
          status: "active",
          lastSynced: new Date().toISOString(),
        } as BindingData;
        return [...prev, newBinding];
      });
    },
    [],
  );

  const openCreate = () => {
    setEditingBinding(null);
    setEditorOpen(true);
  };

  const connectionLines: ConnectionLine[] = filtered.map((b) => ({
    id: b.id,
    status: b.status,
  }));

  const statusCounts = {
    all: bindings.length,
    active: bindings.filter((b) => b.status === "active").length,
    stale: bindings.filter((b) => b.status === "stale").length,
    error: bindings.filter((b) => b.status === "error").length,
  };

  return (
    <div className="flex flex-col gap-6 p-6">
      <PageHeader
        title="Data Bindings"
        subtitle="Map ontology entity types to physical Unity Catalog tables"
        actions={
          <Button variant="primary" onClick={openCreate}>
            + New Binding
          </Button>
        }
      />

      {/* Status filter pills */}
      <div className="flex items-center gap-2">
        {(["all", "active", "stale", "error"] as const).map((key) => {
          const isActive = filter === key;
          const variant =
            key === "active"
              ? "passing"
              : key === "stale"
                ? "warning"
                : key === "error"
                  ? "failing"
                  : "neutral";
          return (
            <button
              key={key}
              onClick={() => setFilter(key)}
              className={`rounded-full border px-3 py-1 text-xs font-medium transition-colors ${
                isActive
                  ? "border-primary-500/40 bg-primary-600/20 text-primary-300"
                  : "border-dark-700 bg-dark-800 text-dark-400 hover:text-dark-200"
              }`}
            >
              {key.charAt(0).toUpperCase() + key.slice(1)}{" "}
              <span className="ml-1 opacity-60">{statusCounts[key]}</span>
            </button>
          );
        })}
      </div>

      {/* Two-column layout */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-[280px_1fr]">
        {/* Left: Entity types list */}
        <div className="flex flex-col gap-3">
          <h3 className="text-xs font-semibold uppercase tracking-wider text-dark-400">
            Entity Types
          </h3>
          <AnimatePresence>
            {DEMO_ENTITIES.map((entity, idx) => {
              const bound = boundEntityIds.has(entity.id);
              return (
                <motion.div
                  key={entity.id}
                  initial={{ opacity: 0, x: -12 }}
                  animate={{ opacity: 1, x: 0 }}
                  transition={{ delay: idx * 0.06 }}
                  className={`flex items-center gap-3 rounded-lg border px-3 py-2.5 text-sm transition-colors ${
                    bound
                      ? "border-secondary-500/30 bg-secondary-600/10 text-secondary-300"
                      : "border-dark-700 bg-dark-800/40 text-dark-400"
                  }`}
                >
                  <span className="text-base">
                    {entity.role === "entity"
                      ? "\u25C6"
                      : entity.role === "event"
                        ? "\u26A1"
                        : entity.role === "resource"
                          ? "\u25A0"
                          : "\u25CF"}
                  </span>
                  <span className="flex-1 truncate font-medium">{entity.name}</span>
                  {bound ? (
                    <Badge variant="passing">Bound</Badge>
                  ) : (
                    <Badge variant="neutral">Unbound</Badge>
                  )}
                </motion.div>
              );
            })}
          </AnimatePresence>

          {unboundEntities.length > 0 && (
            <p className="mt-1 text-xs text-dark-500">
              {unboundEntities.length} entity type{unboundEntities.length > 1 ? "s" : ""} not yet bound
            </p>
          )}
        </div>

        {/* Right: Binding cards with connection lines */}
        <div className="relative flex flex-col gap-4">
          {/* Connection lines background */}
          <div className="pointer-events-none absolute -left-6 top-0 hidden h-full w-6 lg:block">
            <ConnectionLines lines={connectionLines} />
          </div>

          <h3 className="text-xs font-semibold uppercase tracking-wider text-dark-400">
            Table Bindings
          </h3>

          <AnimatePresence mode="popLayout">
            {filtered.length === 0 ? (
              <motion.div
                key="empty"
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                className="flex flex-col items-center justify-center rounded-xl border border-dashed border-dark-700 py-16 text-dark-500"
              >
                <p className="text-sm">No bindings match the current filter.</p>
                <Button variant="ghost" size="sm" className="mt-3" onClick={() => setFilter("all")}>
                  Show all
                </Button>
              </motion.div>
            ) : (
              filtered.map((binding) => (
                <div key={binding.id}>
                  <BindingCard
                    binding={binding}
                    onEdit={handleEdit}
                    onDelete={handleDelete}
                    onExpand={handleExpand}
                    expanded={expandedId === binding.id}
                  />
                  <AnimatePresence>
                    {expandedId === binding.id && (
                      <ColumnMappingTable
                        mappings={binding.columnMappings}
                        onAddMapping={() => {}}
                      />
                    )}
                  </AnimatePresence>
                </div>
              ))
            )}
          </AnimatePresence>
        </div>
      </div>

      {/* Binding editor modal */}
      <BindingEditor
        open={editorOpen}
        onClose={() => setEditorOpen(false)}
        onSave={handleSave}
        entityTypes={DEMO_ENTITIES}
        initial={editingBinding}
      />
    </div>
  );
}
