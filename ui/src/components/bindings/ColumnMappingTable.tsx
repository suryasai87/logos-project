// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";
import { motion, AnimatePresence } from "framer-motion";
import { Button } from "@/components/common";
import type { ColumnMapping } from "./BindingCard";

interface ColumnMappingTableProps {
  mappings: ColumnMapping[];
  onAddMapping?: () => void;
  readOnly?: boolean;
}

export function ColumnMappingTable({
  mappings,
  onAddMapping,
  readOnly = false,
}: ColumnMappingTableProps) {
  return (
    <motion.div
      initial={{ opacity: 0, height: 0 }}
      animate={{ opacity: 1, height: "auto" }}
      exit={{ opacity: 0, height: 0 }}
      transition={{ duration: 0.25, ease: "easeInOut" }}
      className="overflow-hidden"
    >
      <div className="mt-3 rounded-lg border border-dark-700/60 bg-dark-900/40 overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead>
            <tr className="border-b border-dark-700 text-xs uppercase text-dark-400">
              <th className="px-3 py-2">Property</th>
              <th className="px-3 py-2">Column</th>
              <th className="px-3 py-2">Transform</th>
              <th className="px-3 py-2 text-center">Type Check</th>
            </tr>
          </thead>
          <tbody>
            <AnimatePresence>
              {mappings.map((m, idx) => (
                <motion.tr
                  key={`${m.propertyName}-${m.columnName}`}
                  initial={{ opacity: 0, x: -10 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: 10 }}
                  transition={{ delay: idx * 0.04 }}
                  className="border-b border-dark-700/30 hover:bg-dark-700/20"
                >
                  <td className="px-3 py-2 font-mono text-xs text-dark-200">
                    {m.propertyName}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-secondary-300">
                    {m.columnName}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-dark-400">
                    {m.transform ?? "\u2014"}
                  </td>
                  <td className="px-3 py-2 text-center">
                    {m.compatible ? (
                      <svg className="mx-auto h-4 w-4 text-emerald-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                      </svg>
                    ) : (
                      <svg className="mx-auto h-4 w-4 text-red-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 9v2m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                      </svg>
                    )}
                  </td>
                </motion.tr>
              ))}
            </AnimatePresence>
          </tbody>
        </table>

        {!readOnly && onAddMapping && (
          <div className="border-t border-dark-700/30 px-3 py-2">
            <Button variant="ghost" size="sm" onClick={onAddMapping}>
              + Add mapping row
            </Button>
          </div>
        )}
      </div>
    </motion.div>
  );
}
