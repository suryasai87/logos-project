// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";
import { motion } from "framer-motion";
import { ROLE_COLORS } from "./GraphNode";

interface GraphLegendProps {
  roles: string[];
  relationshipTypes: string[];
}

export function GraphLegend({ roles, relationshipTypes }: GraphLegendProps) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      className="pointer-events-auto rounded-xl border border-dark-600 bg-dark-900/90 px-4 py-3 backdrop-blur"
    >
      <div className="flex flex-wrap items-center gap-x-6 gap-y-2">
        {/* Entity type colors */}
        <span className="text-[10px] font-medium uppercase tracking-wider text-dark-500">
          Entities
        </span>
        {roles.map((role) => {
          const palette = ROLE_COLORS[role] ?? ROLE_COLORS.default;
          return (
            <div key={role} className="flex items-center gap-1.5">
              <span
                className="inline-block h-3 w-3 rounded-full"
                style={{ backgroundColor: palette.fill }}
              />
              <span className="text-xs capitalize text-dark-300">{role}</span>
            </div>
          );
        })}

        {relationshipTypes.length > 0 && (
          <>
            <span className="mx-1 text-dark-700">|</span>
            <span className="text-[10px] font-medium uppercase tracking-wider text-dark-500">
              Relationships
            </span>
            {relationshipTypes.map((rel) => (
              <div key={rel} className="flex items-center gap-1.5">
                <svg width={20} height={8} className="shrink-0">
                  <line
                    x1={0}
                    y1={4}
                    x2={16}
                    y2={4}
                    stroke="#475569"
                    strokeWidth={1.5}
                  />
                  <polygon points="16,1 20,4 16,7" fill="#475569" />
                </svg>
                <span className="text-xs text-dark-300">{rel}</span>
              </div>
            ))}
          </>
        )}
      </div>
    </motion.div>
  );
}
