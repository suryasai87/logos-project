// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion } from "framer-motion";

interface ProgressProps {
  value: number;
  max?: number;
  color?: "primary" | "secondary" | "accent" | "red";
  size?: "sm" | "md";
  showLabel?: boolean;
  className?: string;
}

const barColors: Record<string, string> = {
  primary: "bg-primary-500",
  secondary: "bg-secondary-500",
  accent: "bg-accent-500",
  red: "bg-red-500",
};

const sizeMap: Record<string, string> = {
  sm: "h-1.5",
  md: "h-2.5",
};

export function Progress({
  value,
  max = 100,
  color = "primary",
  size = "md",
  showLabel = false,
  className = "",
}: ProgressProps) {
  const percentage = Math.min(100, Math.max(0, (value / max) * 100));

  return (
    <div className={`w-full ${className}`}>
      {showLabel && (
        <div className="mb-1 flex justify-between text-xs text-dark-400">
          <span>{Math.round(percentage)}%</span>
        </div>
      )}
      <div
        className={`w-full overflow-hidden rounded-full bg-dark-700 ${sizeMap[size]}`}
      >
        <motion.div
          className={`${sizeMap[size]} rounded-full ${barColors[color]}`}
          initial={{ width: 0 }}
          animate={{ width: `${percentage}%` }}
          transition={{ duration: 0.6, ease: "easeOut" }}
        />
      </div>
    </div>
  );
}
