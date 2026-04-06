// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useState, useCallback } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Modal, Input, Select, Button } from "@/components/common";
import type { BindingData, ColumnMapping, RefreshPolicy } from "./BindingCard";
import type { EntityType } from "@/types";

interface MappingRowState {
  propertyName: string;
  columnName: string;
  transform: string;
}

interface BindingEditorProps {
  open: boolean;
  onClose: () => void;
  onSave: (binding: Partial<BindingData>) => void;
  entityTypes: EntityType[];
  initial?: BindingData | null;
}

const REFRESH_OPTIONS: { value: RefreshPolicy; label: string }[] = [
  { value: "manual",   label: "Manual" },
  { value: "hourly",   label: "Hourly" },
  { value: "daily",    label: "Daily" },
  { value: "realtime", label: "Realtime" },
];

const emptyRow = (): MappingRowState => ({
  propertyName: "",
  columnName: "",
  transform: "",
});

export function BindingEditor({
  open,
  onClose,
  onSave,
  entityTypes,
  initial,
}: BindingEditorProps) {
  const [entityTypeId, setEntityTypeId] = useState(initial?.entityTypeId ?? "");
  const [catalog, setCatalog] = useState(initial?.catalog ?? "");
  const [schema, setSchema] = useState(initial?.schema ?? "");
  const [table, setTable] = useState(initial?.table ?? "");
  const [refreshPolicy, setRefreshPolicy] = useState<RefreshPolicy>(
    initial?.refreshPolicy ?? "manual",
  );
  const [filterExpression, setFilterExpression] = useState("");
  const [mappings, setMappings] = useState<MappingRowState[]>(
    initial?.columnMappings.map((m) => ({
      propertyName: m.propertyName,
      columnName: m.columnName,
      transform: m.transform ?? "",
    })) ?? [emptyRow()],
  );

  const entityOptions = [
    { value: "", label: "Select entity type..." },
    ...entityTypes.map((e) => ({ value: e.id, label: e.name })),
  ];

  const addMappingRow = useCallback(() => {
    setMappings((prev) => [...prev, emptyRow()]);
  }, []);

  const removeMappingRow = useCallback((idx: number) => {
    setMappings((prev) => prev.filter((_, i) => i !== idx));
  }, []);

  const updateMapping = useCallback(
    (idx: number, field: keyof MappingRowState, value: string) => {
      setMappings((prev) =>
        prev.map((row, i) => (i === idx ? { ...row, [field]: value } : row)),
      );
    },
    [],
  );

  const handleSave = () => {
    const selectedEntity = entityTypes.find((e) => e.id === entityTypeId);
    onSave({
      id: initial?.id,
      entityTypeId,
      entityTypeName: selectedEntity?.name ?? "",
      entityRole: selectedEntity?.role ?? "entity",
      catalog,
      schema,
      table,
      refreshPolicy,
      status: initial?.status ?? "active",
      columnMappings: mappings
        .filter((m) => m.propertyName && m.columnName)
        .map((m) => ({
          propertyName: m.propertyName,
          columnName: m.columnName,
          transform: m.transform || undefined,
          compatible: true,
        })),
    });
    onClose();
  };

  const isValid = entityTypeId && catalog && schema && table;

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={initial ? "Edit Data Binding" : "Create Data Binding"}
      size="lg"
    >
      <div className="flex flex-col gap-4">
        {/* Entity type selector */}
        <Select
          label="Entity Type"
          options={entityOptions}
          value={entityTypeId}
          onChange={(e) => setEntityTypeId(e.target.value)}
        />

        {/* Table reference */}
        <div className="grid grid-cols-3 gap-3">
          <Input
            label="Catalog"
            placeholder="hive_metastore"
            value={catalog}
            onChange={(e) => setCatalog(e.target.value)}
          />
          <Input
            label="Schema"
            placeholder="clinical"
            value={schema}
            onChange={(e) => setSchema(e.target.value)}
          />
          <Input
            label="Table"
            placeholder="patients"
            value={table}
            onChange={(e) => setTable(e.target.value)}
          />
        </div>

        {/* Column mappings */}
        <div>
          <div className="mb-2 flex items-center justify-between">
            <label className="text-sm font-medium text-dark-300">
              Column Mappings
            </label>
            <Button variant="ghost" size="sm" onClick={addMappingRow}>
              + Add Row
            </Button>
          </div>

          <div className="space-y-2">
            <AnimatePresence>
              {mappings.map((row, idx) => (
                <motion.div
                  key={idx}
                  initial={{ opacity: 0, height: 0 }}
                  animate={{ opacity: 1, height: "auto" }}
                  exit={{ opacity: 0, height: 0 }}
                  transition={{ duration: 0.15 }}
                  className="grid grid-cols-[1fr_1fr_1fr_auto] gap-2 items-end"
                >
                  <Input
                    placeholder="Property name"
                    value={row.propertyName}
                    onChange={(e) =>
                      updateMapping(idx, "propertyName", e.target.value)
                    }
                  />
                  <Input
                    placeholder="Column name"
                    value={row.columnName}
                    onChange={(e) =>
                      updateMapping(idx, "columnName", e.target.value)
                    }
                  />
                  <Input
                    placeholder="Transform (optional)"
                    value={row.transform}
                    onChange={(e) =>
                      updateMapping(idx, "transform", e.target.value)
                    }
                  />
                  <Button
                    variant="danger"
                    size="sm"
                    onClick={() => removeMappingRow(idx)}
                    disabled={mappings.length <= 1}
                  >
                    &times;
                  </Button>
                </motion.div>
              ))}
            </AnimatePresence>
          </div>
        </div>

        {/* Refresh policy */}
        <Select
          label="Refresh Policy"
          options={REFRESH_OPTIONS}
          value={refreshPolicy}
          onChange={(e) =>
            setRefreshPolicy(e.target.value as RefreshPolicy)
          }
        />

        {/* Filter expression */}
        <Input
          label="Filter Expression"
          placeholder="e.g. status = 'active' AND deleted_at IS NULL"
          hint="Optional SQL WHERE clause applied during sync"
          value={filterExpression}
          onChange={(e) => setFilterExpression(e.target.value)}
        />

        {/* Actions */}
        <div className="mt-2 flex items-center justify-end gap-3 border-t border-dark-700 pt-4">
          <Button variant="ghost" onClick={onClose}>
            Cancel
          </Button>
          <Button variant="primary" onClick={handleSave} disabled={!isValid}>
            {initial ? "Update Binding" : "Create Binding"}
          </Button>
        </div>
      </div>
    </Modal>
  );
}
