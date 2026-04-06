// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

interface RelationshipLineProps {
  sourceX: number;
  sourceY: number;
  targetX: number;
  targetY: number;
  label: string;
}

export default function RelationshipLine({
  sourceX,
  sourceY,
  targetX,
  targetY,
  label,
}: RelationshipLineProps) {
  // Bezier control points: offset vertically for a gentle curve
  const dx = targetX - sourceX;
  const dy = targetY - sourceY;
  const cx1 = sourceX + dx * 0.4;
  const cy1 = sourceY + dy * 0.1;
  const cx2 = sourceX + dx * 0.6;
  const cy2 = targetY - dy * 0.1;

  const pathD = `M ${sourceX} ${sourceY} C ${cx1} ${cy1}, ${cx2} ${cy2}, ${targetX} ${targetY}`;

  // Midpoint for label
  const midX = (sourceX + targetX) / 2;
  const midY = (sourceY + targetY) / 2;

  // Arrow angle at target
  const angle = Math.atan2(targetY - cy2, targetX - cx2);
  const arrowLen = 10;
  const arrowAngle = Math.PI / 6;
  const ax1 = targetX - arrowLen * Math.cos(angle - arrowAngle);
  const ay1 = targetY - arrowLen * Math.sin(angle - arrowAngle);
  const ax2 = targetX - arrowLen * Math.cos(angle + arrowAngle);
  const ay2 = targetY - arrowLen * Math.sin(angle + arrowAngle);

  return (
    <g>
      {/* Dashed bezier curve */}
      <path
        d={pathD}
        fill="none"
        stroke="#475569"
        strokeWidth={1.5}
        strokeDasharray="6 4"
      />

      {/* Arrow head */}
      <polygon
        points={`${targetX},${targetY} ${ax1},${ay1} ${ax2},${ay2}`}
        fill="#475569"
      />

      {/* Label badge at midpoint */}
      <rect
        x={midX - 36}
        y={midY - 12}
        width={72}
        height={24}
        rx={6}
        fill="#1e293b"
        stroke="#334155"
        strokeWidth={1}
      />
      <text
        x={midX}
        y={midY + 4}
        textAnchor="middle"
        fill="#94a3b8"
        fontSize={10}
        fontWeight={500}
        fontFamily="Inter, system-ui, sans-serif"
      >
        {label}
      </text>
    </g>
  );
}
