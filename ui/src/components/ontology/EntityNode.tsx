// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import type { EntityType } from "@/types";

const roleColors: Record<string, { fill: string; stroke: string; text: string }> = {
  entity:   { fill: "#6366f133", stroke: "#6366f1", text: "#a5b4fc" },
  event:    { fill: "#f59e0b33", stroke: "#f59e0b", text: "#fcd34d" },
  resource: { fill: "#10b98133", stroke: "#10b981", text: "#6ee7b7" },
  agent:    { fill: "#ec489933", stroke: "#ec4899", text: "#f9a8d4" },
};

const DEFAULT_ROLE_COLOR = { fill: "#47556933", stroke: "#475569", text: "#94a3b8" };

interface EntityNodeProps {
  entity: EntityType;
  selected: boolean;
  onClick: (id: string) => void;
}

export default function EntityNode({ entity, selected, onClick }: EntityNodeProps) {
  const colors = roleColors[entity.role ?? "entity"] ?? DEFAULT_ROLE_COLOR;

  const width = 180;
  const height = 64;
  const rx = 12;

  return (
    <g
      transform={`translate(${entity.position.x}, ${entity.position.y})`}
      onClick={() => onClick(entity.id)}
      className="cursor-pointer"
    >
      {/* Glow filter for selected state */}
      {selected && (
        <rect
          x={-4}
          y={-4}
          width={width + 8}
          height={height + 8}
          rx={rx + 4}
          fill="none"
          stroke={colors.stroke}
          strokeWidth={2}
          opacity={0.6}
          className="animate-pulse"
        />
      )}

      {/* Main rect */}
      <rect
        x={0}
        y={0}
        width={width}
        height={height}
        rx={rx}
        fill={selected ? colors.fill.replace("33", "66") : colors.fill}
        stroke={colors.stroke}
        strokeWidth={selected ? 2 : 1}
      />

      {/* Entity name */}
      <text
        x={width / 2}
        y={26}
        textAnchor="middle"
        fill={colors.text}
        fontSize={14}
        fontWeight={600}
        fontFamily="Inter, system-ui, sans-serif"
      >
        {entity.name}
      </text>

      {/* Property count */}
      <text
        x={width / 2}
        y={48}
        textAnchor="middle"
        fill="#94a3b8"
        fontSize={11}
        fontFamily="Inter, system-ui, sans-serif"
      >
        {entity.properties.length} properties
      </text>
    </g>
  );
}
