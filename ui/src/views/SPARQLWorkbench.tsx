// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useState, useCallback } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { SPARQLEditor, SAMPLE_QUERY } from "@/components/sparql/SPARQLEditor";
import { SQLOutput } from "@/components/sparql/SQLOutput";
import { ResultsTable } from "@/components/sparql/ResultsTable";
import { QueryHistory, addToHistory } from "@/components/sparql/QueryHistory";
import {
  DialectSelector,
  type SQLDialect,
} from "@/components/sparql/DialectSelector";
import type { SPARQLResult } from "@/types/api";

type RightTab = "sql" | "results";

interface GeneratedSQL {
  sql: string;
  dialect: string;
  optimized: boolean;
  explanation?: string;
}

export const SPARQLWorkbench: React.FC = () => {
  const [query, setQuery] = useState(SAMPLE_QUERY);
  const [ontologyId, setOntologyId] = useState("healthcare-fhir");
  const [dialect, setDialect] = useState<SQLDialect>("sparksql");
  const [activeTab, setActiveTab] = useState<RightTab>("sql");
  const [isExecuting, setIsExecuting] = useState(false);
  const [generatedSQL, setGeneratedSQL] = useState<GeneratedSQL | null>(null);
  const [results, setResults] = useState<SPARQLResult | null>(null);
  const [error, setError] = useState<string | null>(null);

  // Placeholder ontology list - would come from API
  const ontologies = [
    { id: "healthcare-fhir", name: "Healthcare (FHIR)" },
    { id: "financial-fibo", name: "Financial (FIBO)" },
    { id: "supply-chain", name: "Supply Chain" },
    { id: "iot-ssn", name: "IoT Sensors (SSN)" },
  ];

  const handleExecute = useCallback(async () => {
    if (!query.trim()) return;

    setIsExecuting(true);
    setError(null);
    addToHistory(query, dialect);

    try {
      const response = await fetch("/api/v1/sparql/translate", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          query: query.trim(),
          ontology_id: ontologyId,
          dialect,
        }),
      });

      if (!response.ok) {
        const err = await response.json();
        throw new Error(err.error || `Translation failed (${response.status})`);
      }

      const data = await response.json();
      setGeneratedSQL({
        sql: data.sql,
        dialect: data.dialect,
        optimized: data.optimized ?? false,
        explanation: data.explanation,
      });
      setActiveTab("sql");

      // If the backend also ran the query and returned results
      if (data.results) {
        setResults(data.results);
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "An error occurred");
    } finally {
      setIsExecuting(false);
    }
  }, [query, ontologyId, dialect]);

  const handleFormat = useCallback(() => {
    // Basic SPARQL formatting: normalize whitespace and indent clauses
    const formatted = query
      .replace(/\r\n/g, "\n")
      .replace(/\t/g, "  ")
      .replace(/\n{3,}/g, "\n\n");
    setQuery(formatted);
  }, [query]);

  const tabs: { key: RightTab; label: string }[] = [
    { key: "sql", label: "Generated SQL" },
    { key: "results", label: "Results" },
  ];

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.4 }}
      className="flex h-full flex-col bg-slate-900"
    >
      {/* Top bar */}
      <div className="flex items-center justify-between border-b border-slate-700 px-4 py-3">
        <div className="flex items-center gap-3">
          <h1 className="text-lg font-semibold text-slate-100">
            SPARQL Workbench
          </h1>

          {/* Ontology selector */}
          <div className="relative">
            <label htmlFor="ontology-select" className="sr-only">
              Ontology
            </label>
            <select
              id="ontology-select"
              value={ontologyId}
              onChange={(e) => setOntologyId(e.target.value)}
              className="appearance-none rounded-lg border border-slate-600 bg-slate-800 px-3 py-2 pr-8 text-sm text-slate-200 transition-colors hover:border-indigo-500 focus:border-indigo-500 focus:outline-none focus:ring-1 focus:ring-indigo-500"
            >
              {ontologies.map((o) => (
                <option key={o.id} value={o.id}>
                  {o.name}
                </option>
              ))}
            </select>
            <div className="pointer-events-none absolute inset-y-0 right-0 flex items-center pr-2">
              <svg
                className="h-4 w-4 text-slate-400"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M19 9l-7 7-7-7"
                />
              </svg>
            </div>
          </div>

          <DialectSelector value={dialect} onChange={setDialect} />
        </div>

        <div className="flex items-center gap-2">
          <QueryHistory onSelect={setQuery} />

          <button
            onClick={handleFormat}
            className="rounded-lg border border-slate-600 bg-slate-800 px-4 py-2 text-sm text-slate-300 transition-colors hover:border-slate-500 hover:text-slate-100"
          >
            Format
          </button>

          <motion.button
            whileHover={{ scale: 1.02 }}
            whileTap={{ scale: 0.98 }}
            onClick={handleExecute}
            disabled={isExecuting || !query.trim()}
            className="flex items-center gap-2 rounded-lg bg-indigo-600 px-5 py-2 text-sm font-medium text-white transition-colors hover:bg-indigo-500 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {isExecuting ? (
              <>
                <svg
                  className="h-4 w-4 animate-spin"
                  fill="none"
                  viewBox="0 0 24 24"
                >
                  <circle
                    className="opacity-25"
                    cx="12"
                    cy="12"
                    r="10"
                    stroke="currentColor"
                    strokeWidth="4"
                  />
                  <path
                    className="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z"
                  />
                </svg>
                Executing...
              </>
            ) : (
              <>
                <svg
                  className="h-4 w-4"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z"
                  />
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z"
                  />
                </svg>
                Execute
              </>
            )}
          </motion.button>
        </div>
      </div>

      {/* Error banner */}
      <AnimatePresence>
        {error && (
          <motion.div
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: "auto", opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            className="overflow-hidden border-b border-red-500/30 bg-red-500/10"
          >
            <div className="flex items-center justify-between px-4 py-2">
              <p className="text-sm text-red-400">{error}</p>
              <button
                onClick={() => setError(null)}
                className="text-red-400 hover:text-red-300"
              >
                <svg
                  className="h-4 w-4"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M6 18L18 6M6 6l12 12"
                  />
                </svg>
              </button>
            </div>
          </motion.div>
        )}
      </AnimatePresence>

      {/* Split panels */}
      <div className="flex flex-1 overflow-hidden">
        {/* Left: SPARQL Editor */}
        <motion.div
          initial={{ x: -20, opacity: 0 }}
          animate={{ x: 0, opacity: 1 }}
          transition={{ duration: 0.3, delay: 0.1 }}
          className="flex w-1/2 flex-col border-r border-slate-700"
        >
          <div className="flex items-center border-b border-slate-700 px-4 py-2">
            <span className="text-xs font-medium uppercase tracking-wider text-slate-400">
              SPARQL Query
            </span>
          </div>
          <div className="flex-1 p-2">
            <SPARQLEditor value={query} onChange={setQuery} />
          </div>
        </motion.div>

        {/* Right: SQL Output / Results */}
        <motion.div
          initial={{ x: 20, opacity: 0 }}
          animate={{ x: 0, opacity: 1 }}
          transition={{ duration: 0.3, delay: 0.2 }}
          className="flex w-1/2 flex-col"
        >
          {/* Tabs */}
          <div className="flex border-b border-slate-700">
            {tabs.map((tab) => (
              <button
                key={tab.key}
                onClick={() => setActiveTab(tab.key)}
                className={`relative px-4 py-2 text-sm font-medium transition-colors ${
                  activeTab === tab.key
                    ? "text-indigo-400"
                    : "text-slate-500 hover:text-slate-300"
                }`}
              >
                {tab.label}
                {activeTab === tab.key && (
                  <motion.div
                    layoutId="sparql-tab-indicator"
                    className="absolute bottom-0 left-0 right-0 h-0.5 bg-indigo-500"
                  />
                )}
              </button>
            ))}
          </div>

          {/* Tab content */}
          <div className="flex-1 overflow-hidden">
            <AnimatePresence mode="wait">
              {activeTab === "sql" ? (
                <motion.div
                  key="sql"
                  initial={{ opacity: 0, x: 10 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: -10 }}
                  transition={{ duration: 0.2 }}
                  className="h-full"
                >
                  <SQLOutput
                    sql={generatedSQL?.sql ?? ""}
                    dialect={generatedSQL?.dialect ?? dialect}
                    optimized={generatedSQL?.optimized}
                    explanation={generatedSQL?.explanation}
                  />
                </motion.div>
              ) : (
                <motion.div
                  key="results"
                  initial={{ opacity: 0, x: 10 }}
                  animate={{ opacity: 1, x: 0 }}
                  exit={{ opacity: 0, x: -10 }}
                  transition={{ duration: 0.2 }}
                  className="h-full"
                >
                  <ResultsTable result={results} />
                </motion.div>
              )}
            </AnimatePresence>
          </div>
        </motion.div>
      </div>
    </motion.div>
  );
};
