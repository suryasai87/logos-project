// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";
import { motion } from "framer-motion";

export type SQLDialect = "sparksql" | "postgresql" | "ansi";

interface DialectSelectorProps {
  value: SQLDialect;
  onChange: (dialect: SQLDialect) => void;
}

const dialectLabels: Record<SQLDialect, string> = {
  sparksql: "SparkSQL",
  postgresql: "PostgreSQL",
  ansi: "ANSI SQL",
};

export const DialectSelector: React.FC<DialectSelectorProps> = ({
  value,
  onChange,
}) => {
  return (
    <motion.div
      initial={{ opacity: 0, y: -4 }}
      animate={{ opacity: 1, y: 0 }}
      className="relative"
    >
      <label
        htmlFor="dialect-select"
        className="sr-only"
      >
        SQL Dialect
      </label>
      <select
        id="dialect-select"
        value={value}
        onChange={(e) => onChange(e.target.value as SQLDialect)}
        className="appearance-none rounded-lg border border-slate-600 bg-slate-800 px-4 py-2 pr-8 text-sm text-slate-200 transition-colors hover:border-indigo-500 focus:border-indigo-500 focus:outline-none focus:ring-1 focus:ring-indigo-500"
      >
        {(Object.keys(dialectLabels) as SQLDialect[]).map((dialect) => (
          <option key={dialect} value={dialect}>
            {dialectLabels[dialect]}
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
    </motion.div>
  );
};
