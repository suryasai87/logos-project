// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useMemo, useState, useCallback } from "react";
import { motion, AnimatePresence } from "framer-motion";

interface SQLOutputProps {
  sql: string;
  dialect: string;
  optimized?: boolean;
  explanation?: string;
}

const SQL_KEYWORDS = [
  "SELECT", "FROM", "WHERE", "JOIN", "LEFT", "RIGHT", "INNER", "OUTER",
  "FULL", "CROSS", "ON", "AND", "OR", "NOT", "IN", "EXISTS", "BETWEEN",
  "LIKE", "IS", "NULL", "AS", "ORDER", "BY", "GROUP", "HAVING", "LIMIT",
  "OFFSET", "UNION", "ALL", "DISTINCT", "INSERT", "INTO", "VALUES",
  "UPDATE", "SET", "DELETE", "CREATE", "TABLE", "DROP", "ALTER", "INDEX",
  "VIEW", "WITH", "CASE", "WHEN", "THEN", "ELSE", "END", "CAST",
  "COALESCE", "COUNT", "SUM", "AVG", "MIN", "MAX", "ASC", "DESC",
];

function highlightSQL(code: string): string {
  let html = code
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");

  // Comments
  html = html.replace(/(--[^\n]*)/g, '<span class="sql-comment">$1</span>');

  // Strings
  html = html.replace(
    /('[^']*')/g,
    '<span class="sql-string">$1</span>',
  );

  // Numbers
  html = html.replace(
    /\b(\d+(?:\.\d+)?)\b/g,
    '<span class="sql-number">$1</span>',
  );

  // Keywords
  const kwPattern = new RegExp(
    `\\b(${SQL_KEYWORDS.join("|")})\\b`,
    "gi",
  );
  html = html.replace(kwPattern, '<span class="sql-keyword">$1</span>');

  return html;
}

export const SQLOutput: React.FC<SQLOutputProps> = ({
  sql,
  dialect,
  optimized = false,
  explanation,
}) => {
  const [copied, setCopied] = useState(false);
  const [showExplanation, setShowExplanation] = useState(false);

  const highlighted = useMemo(() => highlightSQL(sql), [sql]);

  const handleCopy = useCallback(async () => {
    await navigator.clipboard.writeText(sql);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  }, [sql]);

  if (!sql) {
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
              d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4"
            />
          </svg>
          <p className="text-sm">Execute a SPARQL query to see generated SQL</p>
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
      {/* Header bar */}
      <div className="flex items-center justify-between border-b border-slate-700 px-4 py-2">
        <div className="flex items-center gap-2">
          <span className="text-xs font-medium uppercase tracking-wider text-slate-400">
            {dialect}
          </span>
          {optimized && (
            <motion.span
              initial={{ scale: 0.8 }}
              animate={{ scale: 1 }}
              className="rounded-full bg-emerald-500/20 px-2 py-0.5 text-xs font-medium text-emerald-400"
            >
              Optimized
            </motion.span>
          )}
        </div>
        <button
          onClick={handleCopy}
          className="rounded-md px-3 py-1 text-xs text-slate-400 transition-colors hover:bg-slate-700 hover:text-slate-200"
        >
          {copied ? "Copied!" : "Copy"}
        </button>
      </div>

      {/* SQL code */}
      <div className="flex-1 overflow-auto p-4">
        <pre className="font-mono text-sm leading-6">
          <code dangerouslySetInnerHTML={{ __html: highlighted }} />
        </pre>
      </div>

      {/* Explanation (collapsible) */}
      {explanation && (
        <div className="border-t border-slate-700">
          <button
            onClick={() => setShowExplanation(!showExplanation)}
            className="flex w-full items-center justify-between px-4 py-2 text-xs text-slate-400 transition-colors hover:text-slate-200"
          >
            <span>Explain</span>
            <motion.svg
              animate={{ rotate: showExplanation ? 180 : 0 }}
              className="h-4 w-4"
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
            </motion.svg>
          </button>
          <AnimatePresence>
            {showExplanation && (
              <motion.div
                initial={{ height: 0, opacity: 0 }}
                animate={{ height: "auto", opacity: 1 }}
                exit={{ height: 0, opacity: 0 }}
                transition={{ duration: 0.2 }}
                className="overflow-hidden"
              >
                <p className="px-4 pb-3 text-xs leading-5 text-slate-400">
                  {explanation}
                </p>
              </motion.div>
            )}
          </AnimatePresence>
        </div>
      )}
    </motion.div>
  );
};
