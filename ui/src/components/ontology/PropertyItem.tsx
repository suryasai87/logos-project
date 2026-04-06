// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import type { OntologyProperty } from "@/types";

const typeColorMap: Record<string, string> = {
  string: "bg-blue-500/20 text-blue-300",
  integer: "bg-purple-500/20 text-purple-300",
  boolean: "bg-emerald-500/20 text-emerald-300",
  date: "bg-amber-500/20 text-amber-300",
  datetime: "bg-amber-500/20 text-amber-300",
  float: "bg-cyan-500/20 text-cyan-300",
  decimal: "bg-cyan-500/20 text-cyan-300",
  uuid: "bg-pink-500/20 text-pink-300",
};

function typeBadgeClass(dataType: string): string {
  const key = dataType.toLowerCase();
  return typeColorMap[key] ?? "bg-dark-600 text-dark-300";
}

interface PropertyItemProps {
  property: OntologyProperty;
}

export default function PropertyItem({ property }: PropertyItemProps) {
  const isSensitive = property.sensitive === true;

  return (
    <div
      className={`flex items-center justify-between rounded-lg px-3 py-2 text-sm transition-colors ${
        isSensitive
          ? "border border-red-500/30 bg-red-500/5"
          : "border border-transparent bg-dark-800/60 hover:bg-dark-700/60"
      }`}
    >
      <div className="flex items-center gap-2 min-w-0">
        <span className="truncate font-mono text-dark-200">
          {property.name}
        </span>

        <span
          className={`inline-flex shrink-0 items-center rounded px-1.5 py-0.5 text-xs font-medium ${typeBadgeClass(property.dataType)}`}
        >
          {property.dataType}
        </span>
      </div>

      <div className="flex shrink-0 items-center gap-1.5 ml-2">
        {property.required && (
          <span className="rounded bg-primary-500/20 px-1.5 py-0.5 text-xs text-primary-300">
            req
          </span>
        )}
        {property.unique && (
          <span className="rounded bg-secondary-500/20 px-1.5 py-0.5 text-xs text-secondary-300">
            uniq
          </span>
        )}
        {property.indexed && (
          <span className="rounded bg-accent-500/20 px-1.5 py-0.5 text-xs text-accent-300">
            idx
          </span>
        )}
        {isSensitive && (
          <span className="flex items-center gap-0.5 rounded bg-red-500/20 px-1.5 py-0.5 text-xs font-semibold text-red-400">
            <svg className="h-3 w-3" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={2}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M12 9v2m0 4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            PHI
          </span>
        )}
      </div>
    </div>
  );
}
