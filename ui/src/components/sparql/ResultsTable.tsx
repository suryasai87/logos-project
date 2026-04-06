// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useState, useMemo } from "react";
import { motion } from "framer-motion";
import type { SPARQLResult, SPARQLValue } from "@/types/api";

interface ResultsTableProps {
  result: SPARQLResult | null;
}

const PAGE_SIZE_OPTIONS = [25, 50, 100];

function formatValue(val: SPARQLValue): string {
  if (val.type === "uri") {
    // Show compact form for common prefixes
    const prefixes: Record<string, string> = {
      "http://hl7.org/fhir/": "fhir:",
      "http://snomed.info/id/": "snomed:",
      "http://www.w3.org/1999/02/22-rdf-syntax-ns#": "rdf:",
      "http://www.w3.org/2000/01/rdf-schema#": "rdfs:",
    };
    for (const [uri, prefix] of Object.entries(prefixes)) {
      if (val.value.startsWith(uri)) {
        return prefix + val.value.slice(uri.length);
      }
    }
    return val.value;
  }
  return val.value;
}

export const ResultsTable: React.FC<ResultsTableProps> = ({ result }) => {
  const [page, setPage] = useState(0);
  const [pageSize, setPageSize] = useState(25);

  const totalRows = result?.rows.length ?? 0;
  const totalPages = Math.max(1, Math.ceil(totalRows / pageSize));

  const pagedRows = useMemo(() => {
    if (!result) return [];
    const start = page * pageSize;
    return result.rows.slice(start, start + pageSize);
  }, [result, page, pageSize]);

  if (!result) {
    return (
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        className="flex h-full items-center justify-center text-slate-500"
      >
        <div className="text-center">
          <svg
            className="mx-auto mb-3 h-12 w-12 text-slate-600"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={1.5}
              d="M3 10h18M3 14h18m-9-4v8m-7 0h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v8a2 2 0 002 2z"
            />
          </svg>
          <p className="text-sm">Execute a query to see results</p>
        </div>
      </motion.div>
    );
  }

  if (result.rows.length === 0) {
    return (
      <motion.div
        initial={{ opacity: 0 }}
        animate={{ opacity: 1 }}
        className="flex h-full items-center justify-center text-slate-500"
      >
        <div className="text-center">
          <svg
            className="mx-auto mb-3 h-12 w-12 text-slate-600"
            fill="none"
            stroke="currentColor"
            viewBox="0 0 24 24"
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              strokeWidth={1.5}
              d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4"
            />
          </svg>
          <p className="text-sm">Query returned no results</p>
          <p className="mt-1 text-xs text-slate-600">
            {result.execution_time_ms}ms
          </p>
        </div>
      </motion.div>
    );
  }

  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.3 }}
      className="flex h-full flex-col"
    >
      {/* Header */}
      <div className="flex items-center justify-between border-b border-slate-700 px-4 py-2">
        <div className="flex items-center gap-3">
          <span className="rounded-full bg-indigo-500/20 px-2 py-0.5 text-xs font-medium text-indigo-400">
            {totalRows} row{totalRows !== 1 ? "s" : ""}
          </span>
          <span className="text-xs text-slate-500">
            {result.execution_time_ms}ms
          </span>
        </div>
        <div className="flex items-center gap-2">
          <label htmlFor="page-size" className="sr-only">
            Rows per page
          </label>
          <select
            id="page-size"
            value={pageSize}
            onChange={(e) => {
              setPageSize(Number(e.target.value));
              setPage(0);
            }}
            className="rounded border border-slate-700 bg-slate-800 px-2 py-1 text-xs text-slate-300"
          >
            {PAGE_SIZE_OPTIONS.map((size) => (
              <option key={size} value={size}>
                {size} / page
              </option>
            ))}
          </select>
        </div>
      </div>

      {/* Table */}
      <div className="flex-1 overflow-auto">
        <table className="w-full text-left text-sm">
          <thead className="sticky top-0 border-b border-slate-700 bg-slate-800/90 backdrop-blur">
            <tr>
              {result.columns.map((col) => (
                <th
                  key={col}
                  className="px-4 py-2 text-xs font-semibold uppercase tracking-wider text-slate-400"
                >
                  {col}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-800">
            {pagedRows.map((row, rowIdx) => (
              <motion.tr
                key={rowIdx}
                initial={{ opacity: 0 }}
                animate={{ opacity: 1 }}
                transition={{ delay: rowIdx * 0.02 }}
                className="transition-colors hover:bg-slate-800/50"
              >
                {result.columns.map((col) => (
                  <td
                    key={col}
                    className="whitespace-nowrap px-4 py-2 font-mono text-xs text-slate-300"
                  >
                    {row[col] ? formatValue(row[col]) : "—"}
                  </td>
                ))}
              </motion.tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Pagination */}
      {totalPages > 1 && (
        <div className="flex items-center justify-between border-t border-slate-700 px-4 py-2">
          <span className="text-xs text-slate-500">
            Page {page + 1} of {totalPages}
          </span>
          <div className="flex gap-1">
            <button
              onClick={() => setPage(Math.max(0, page - 1))}
              disabled={page === 0}
              className="rounded px-2 py-1 text-xs text-slate-400 transition-colors hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-40"
            >
              Previous
            </button>
            <button
              onClick={() => setPage(Math.min(totalPages - 1, page + 1))}
              disabled={page >= totalPages - 1}
              className="rounded px-2 py-1 text-xs text-slate-400 transition-colors hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-40"
            >
              Next
            </button>
          </div>
        </div>
      )}
    </motion.div>
  );
};
