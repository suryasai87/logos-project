// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";
import { motion } from "framer-motion";

interface GraphControlsProps {
  zoom: number;
  onZoomIn: () => void;
  onZoomOut: () => void;
  onFitView: () => void;
  showLabels: boolean;
  onToggleLabels: () => void;
  depth: number;
  onDepthChange: (d: number) => void;
  entityRoles: string[];
  visibleRoles: Set<string>;
  onToggleRole: (role: string) => void;
}

function ControlButton({
  children,
  onClick,
  title,
  active,
}: {
  children: React.ReactNode;
  onClick: () => void;
  title: string;
  active?: boolean;
}) {
  return (
    <motion.button
      whileHover={{ scale: 1.05 }}
      whileTap={{ scale: 0.95 }}
      onClick={onClick}
      title={title}
      className={`flex h-8 w-8 items-center justify-center rounded-lg border text-sm font-medium transition-colors ${
        active
          ? "border-primary-500/40 bg-primary-600/20 text-primary-300"
          : "border-dark-600 bg-dark-800 text-dark-300 hover:bg-dark-700 hover:text-dark-100"
      }`}
    >
      {children}
    </motion.button>
  );
}

const ROLE_DOT_COLORS: Record<string, string> = {
  entity: "bg-indigo-500",
  event: "bg-amber-500",
  resource: "bg-emerald-500",
  agent: "bg-red-500",
  default: "bg-slate-500",
};

export function GraphControls({
  zoom,
  onZoomIn,
  onZoomOut,
  onFitView,
  showLabels,
  onToggleLabels,
  depth,
  onDepthChange,
  entityRoles,
  visibleRoles,
  onToggleRole,
}: GraphControlsProps) {
  return (
    <motion.div
      initial={{ opacity: 0, x: -12 }}
      animate={{ opacity: 1, x: 0 }}
      className="pointer-events-auto flex flex-col gap-4"
    >
      {/* Zoom controls */}
      <div className="flex flex-col gap-1 rounded-xl border border-dark-600 bg-dark-900/90 p-2 backdrop-blur">
        <ControlButton onClick={onZoomIn} title="Zoom in">
          +
        </ControlButton>
        <span className="text-center text-[10px] text-dark-400">
          {Math.round(zoom * 100)}%
        </span>
        <ControlButton onClick={onZoomOut} title="Zoom out">
          &minus;
        </ControlButton>
        <hr className="border-dark-700" />
        <ControlButton onClick={onFitView} title="Fit to view">
          <svg viewBox="0 0 16 16" className="h-4 w-4" fill="currentColor">
            <path d="M2 2h4v1.5H3.5V6H2V2zm8 0h4v4h-1.5V3.5H10V2zM2 10h1.5v2.5H6V14H2v-4zm10 2.5V10h1.5v4h-4v-1.5H12z" />
          </svg>
        </ControlButton>
        <ControlButton
          onClick={onToggleLabels}
          title={showLabels ? "Hide labels" : "Show labels"}
          active={showLabels}
        >
          Aa
        </ControlButton>
      </div>

      {/* Depth slider */}
      <div className="rounded-xl border border-dark-600 bg-dark-900/90 p-3 backdrop-blur">
        <label className="mb-1 block text-[10px] font-medium uppercase tracking-wider text-dark-400">
          Depth
        </label>
        <input
          type="range"
          min={1}
          max={5}
          step={1}
          value={depth}
          onChange={(e) => onDepthChange(Number(e.target.value))}
          className="h-1 w-full cursor-pointer appearance-none rounded-full bg-dark-700 accent-primary-500"
        />
        <div className="mt-1 text-center text-xs text-dark-300">{depth}</div>
      </div>

      {/* Entity type filter */}
      <div className="rounded-xl border border-dark-600 bg-dark-900/90 p-3 backdrop-blur">
        <label className="mb-2 block text-[10px] font-medium uppercase tracking-wider text-dark-400">
          Entity Types
        </label>
        <div className="flex flex-col gap-1.5">
          {entityRoles.map((role) => (
            <label
              key={role}
              className="flex cursor-pointer items-center gap-2 text-xs text-dark-300 hover:text-dark-100"
            >
              <input
                type="checkbox"
                checked={visibleRoles.has(role)}
                onChange={() => onToggleRole(role)}
                className="h-3.5 w-3.5 rounded border-dark-600 bg-dark-800 text-primary-500 focus:ring-1 focus:ring-primary-500/50"
              />
              <span
                className={`h-2.5 w-2.5 rounded-full ${ROLE_DOT_COLORS[role] ?? ROLE_DOT_COLORS.default}`}
              />
              <span className="capitalize">{role}</span>
            </label>
          ))}
        </div>
      </div>
    </motion.div>
  );
}
