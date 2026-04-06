// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useState } from "react";

export interface GraphEdgeData {
  id: string;
  label: string;
  sourceX: number;
  sourceY: number;
  targetX: number;
  targetY: number;
}

interface GraphEdgeProps {
  edge: GraphEdgeData;
  showLabel?: boolean;
}

const MARKER_ID = "logos-arrowhead";
const MARKER_HOVER_ID = "logos-arrowhead-hover";

/** Shared SVG <defs> for arrow markers -- render once at the top of the SVG. */
export function GraphEdgeMarkers() {
  return (
    <defs>
      <marker
        id={MARKER_ID}
        viewBox="0 0 10 7"
        refX={10}
        refY={3.5}
        markerWidth={8}
        markerHeight={6}
        orient="auto-start-reverse"
      >
        <path d="M0 0 L10 3.5 L0 7 Z" fill="#475569" />
      </marker>
      <marker
        id={MARKER_HOVER_ID}
        viewBox="0 0 10 7"
        refX={10}
        refY={3.5}
        markerWidth={8}
        markerHeight={6}
        orient="auto-start-reverse"
      >
        <path d="M0 0 L10 3.5 L0 7 Z" fill="#818cf8" />
      </marker>
    </defs>
  );
}

/** Shorten a line so the arrow stops at the node circle edge. */
function shorten(
  sx: number,
  sy: number,
  tx: number,
  ty: number,
  pad: number,
): [number, number, number, number] {
  const dx = tx - sx;
  const dy = ty - sy;
  const len = Math.sqrt(dx * dx + dy * dy) || 1;
  const ux = dx / len;
  const uy = dy / len;
  return [sx + ux * pad, sy + uy * pad, tx - ux * pad, ty - uy * pad];
}

export function GraphEdge({ edge, showLabel = true }: GraphEdgeProps) {
  const [hovered, setHovered] = useState(false);
  const [sx, sy, tx, ty] = shorten(
    edge.sourceX,
    edge.sourceY,
    edge.targetX,
    edge.targetY,
    30,
  );
  const mx = (sx + tx) / 2;
  const my = (sy + ty) / 2;

  return (
    <g
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
    >
      {/* Invisible wider hit area */}
      <line
        x1={sx}
        y1={sy}
        x2={tx}
        y2={ty}
        stroke="transparent"
        strokeWidth={14}
      />

      {/* Visible line */}
      <line
        x1={sx}
        y1={sy}
        x2={tx}
        y2={ty}
        stroke={hovered ? "#818cf8" : "#475569"}
        strokeWidth={hovered ? 2 : 1.5}
        markerEnd={`url(#${hovered ? MARKER_HOVER_ID : MARKER_ID})`}
        style={{ transition: "stroke 0.15s, stroke-width 0.15s" }}
      />

      {/* Label at midpoint */}
      {showLabel && (
        <g>
          <rect
            x={mx - (edge.label.length * 3.5 + 6)}
            y={my - 9}
            width={edge.label.length * 7 + 12}
            height={18}
            rx={4}
            fill={hovered ? "#1e293b" : "#0f172a"}
            stroke={hovered ? "#818cf8" : "#334155"}
            strokeWidth={1}
            opacity={0.9}
          />
          <text
            x={mx}
            y={my}
            dy="0.35em"
            textAnchor="middle"
            fontSize={10}
            fill={hovered ? "#c7d2fe" : "#94a3b8"}
            pointerEvents="none"
            className="select-none"
          >
            {edge.label}
          </text>
        </g>
      )}
    </g>
  );
}
