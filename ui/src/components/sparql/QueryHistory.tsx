// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useState, useEffect, useCallback } from "react";
import { motion, AnimatePresence } from "framer-motion";

interface HistoryEntry {
  id: string;
  query: string;
  timestamp: string;
  dialect: string;
}

interface QueryHistoryProps {
  onSelect: (query: string) => void;
}

const STORAGE_KEY = "logos-sparql-history";
const MAX_ENTRIES = 50;

/** Read history from localStorage */
function loadHistory(): HistoryEntry[] {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return [];
    return JSON.parse(raw) as HistoryEntry[];
  } catch {
    return [];
  }
}

/** Persist history to localStorage */
function saveHistory(entries: HistoryEntry[]): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(entries.slice(0, MAX_ENTRIES)));
}

/** Add a query to history (exported for use by parent view) */
export function addToHistory(query: string, dialect: string): void {
  const entries = loadHistory();
  const entry: HistoryEntry = {
    id: crypto.randomUUID(),
    query: query.trim(),
    timestamp: new Date().toISOString(),
    dialect,
  };
  // Deduplicate by query text
  const filtered = entries.filter((e) => e.query !== entry.query);
  saveHistory([entry, ...filtered]);
}

/** Truncate query text for display */
function truncate(text: string, maxLen: number): string {
  const oneLine = text.replace(/\n/g, " ").replace(/\s+/g, " ").trim();
  if (oneLine.length <= maxLen) return oneLine;
  return oneLine.slice(0, maxLen) + "...";
}

function formatTime(iso: string): string {
  const d = new Date(iso);
  const now = new Date();
  const diff = now.getTime() - d.getTime();

  if (diff < 60_000) return "just now";
  if (diff < 3_600_000) return `${Math.floor(diff / 60_000)}m ago`;
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)}h ago`;
  return d.toLocaleDateString();
}

export const QueryHistory: React.FC<QueryHistoryProps> = ({ onSelect }) => {
  const [entries, setEntries] = useState<HistoryEntry[]>([]);
  const [isOpen, setIsOpen] = useState(false);

  useEffect(() => {
    setEntries(loadHistory());
  }, [isOpen]);

  const handleClear = useCallback(() => {
    localStorage.removeItem(STORAGE_KEY);
    setEntries([]);
  }, []);

  return (
    <div className="relative">
      <button
        onClick={() => setIsOpen(!isOpen)}
        className="flex items-center gap-1.5 rounded-lg border border-slate-600 bg-slate-800 px-3 py-2 text-sm text-slate-300 transition-colors hover:border-slate-500 hover:text-slate-100"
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
            d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z"
          />
        </svg>
        History
      </button>

      <AnimatePresence>
        {isOpen && (
          <motion.div
            initial={{ opacity: 0, y: -8, scale: 0.96 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: -8, scale: 0.96 }}
            transition={{ duration: 0.15 }}
            className="absolute right-0 top-full z-50 mt-2 w-96 overflow-hidden rounded-xl border border-slate-700 bg-slate-800 shadow-2xl"
          >
            {/* Header */}
            <div className="flex items-center justify-between border-b border-slate-700 px-4 py-3">
              <h3 className="text-sm font-medium text-slate-200">
                Query History
              </h3>
              {entries.length > 0 && (
                <button
                  onClick={handleClear}
                  className="text-xs text-slate-500 transition-colors hover:text-red-400"
                >
                  Clear all
                </button>
              )}
            </div>

            {/* Entries */}
            <div className="max-h-80 overflow-y-auto">
              {entries.length === 0 ? (
                <div className="px-4 py-8 text-center text-xs text-slate-500">
                  No queries in history
                </div>
              ) : (
                entries.map((entry) => (
                  <motion.button
                    key={entry.id}
                    whileHover={{ backgroundColor: "rgba(51, 65, 85, 0.5)" }}
                    onClick={() => {
                      onSelect(entry.query);
                      setIsOpen(false);
                    }}
                    className="w-full border-b border-slate-700/50 px-4 py-3 text-left transition-colors last:border-b-0"
                  >
                    <div className="flex items-center justify-between">
                      <span className="rounded bg-slate-700 px-1.5 py-0.5 text-[10px] uppercase text-slate-400">
                        {entry.dialect}
                      </span>
                      <span className="text-[10px] text-slate-500">
                        {formatTime(entry.timestamp)}
                      </span>
                    </div>
                    <p className="mt-1 font-mono text-xs text-slate-300">
                      {truncate(entry.query, 120)}
                    </p>
                  </motion.button>
                ))
              )}
            </div>
          </motion.div>
        )}
      </AnimatePresence>
    </div>
  );
};
