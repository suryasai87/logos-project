// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";
import { motion } from "framer-motion";

/** Color palette keyed by EntityType.role */
export const ROLE_COLORS: Record<string, { fill: string; stroke: string; text: string }> = {
  entity:   { fill: "#6366f1", stroke: "#818cf8", text: "#c7d2fe" },
  event:    { fill: "#f59e0b", stroke: "#fbbf24", text: "#fef3c7" },
  resource: { fill: "#10b981", stroke: "#34d399", text: "#d1fae5" },
  agent:    { fill: "#ef4444", stroke: "#f87171", text: "#fee2e2" },
  default:  { fill: "#64748b", stroke: "#94a3b8", text: "#e2e8f0" },
};

export interface GraphNodeData {
  id: string;
  label: string;
  role: string;
  x: number;
  y: number;
  description?: string;
}

interface GraphNodeProps {
  node: GraphNodeData;
  selected?: boolean;
  showLabel?: boolean;
  onSelect?: (id: string) => void;
  onHover?: (id: string | null) => void;
}

const NODE_RADIUS = 28;

export function GraphNode({
  node,
  selected = false,
  showLabel = true,
  onSelect,
  onHover,
}: GraphNodeProps) {
  const palette = ROLE_COLORS[node.role] ?? ROLE_COLORS.default;
  const initial = node.label.charAt(0).toUpperCase();

  return (
    <motion.g
      initial={{ scale: 0, opacity: 0 }}
      animate={{ scale: 1, opacity: 1 }}
      exit={{ scale: 0, opacity: 0 }}
      whileHover={{ scale: 1.15 }}
      transition={{ type: "spring", stiffness: 300, damping: 20 }}
      style={{ cursor: "pointer", originX: `${node.x}px`, originY: `${node.y}px` }}
      onClick={() => onSelect?.(node.id)}
      onMouseEnter={() => onHover?.(node.id)}
      onMouseLeave={() => onHover?.(null)}
    >
      {/* Glow ring when selected */}
      {selected && (
        <circle
          cx={node.x}
          cy={node.y}
          r={NODE_RADIUS + 6}
          fill="none"
          stroke={palette.stroke}
          strokeWidth={2}
          opacity={0.5}
          className="animate-pulse"
        />
      )}

      {/* Main circle */}
      <circle
        cx={node.x}
        cy={node.y}
        r={NODE_RADIUS}
        fill={palette.fill}
        stroke={selected ? palette.stroke : "rgba(255,255,255,0.1)"}
        strokeWidth={selected ? 2.5 : 1.5}
        style={{ filter: "drop-shadow(0 2px 6px rgba(0,0,0,0.4))" }}
      />

      {/* Initial letter */}
      <text
        x={node.x}
        y={node.y}
        dy="0.35em"
        textAnchor="middle"
        fontSize={16}
        fontWeight={700}
        fill={palette.text}
        pointerEvents="none"
      >
        {initial}
      </text>

      {/* Label below node */}
      {showLabel && (
        <text
          x={node.x}
          y={node.y + NODE_RADIUS + 14}
          textAnchor="middle"
          fontSize={11}
          fill="#cbd5e1"
          pointerEvents="none"
          className="select-none"
        >
          {node.label}
        </text>
      )}
    </motion.g>
  );
}
