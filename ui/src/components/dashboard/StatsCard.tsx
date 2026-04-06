// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion } from "framer-motion";
import type { StatItem } from "@/types";

const colorMap: Record<string, string> = {
  blue: "from-blue-500/20 to-blue-600/5 border-blue-500/30",
  indigo: "from-primary-500/20 to-primary-600/5 border-primary-500/30",
  emerald: "from-secondary-500/20 to-secondary-600/5 border-secondary-500/30",
  amber: "from-accent-500/20 to-accent-600/5 border-accent-500/30",
};

export function StatsCard({ label, value, change, icon, color }: StatItem) {
  const isPositive = change >= 0;

  return (
    <motion.div
      initial={{ opacity: 0, y: 20 }}
      animate={{ opacity: 1, y: 0 }}
      className={`rounded-xl border bg-gradient-to-br p-5 ${colorMap[color] ?? colorMap.blue}`}
    >
      <div className="flex items-center justify-between">
        <span className="text-2xl">{icon}</span>
        <span
          className={`text-xs font-medium ${
            isPositive ? "text-secondary-400" : "text-red-400"
          }`}
        >
          {isPositive ? "+" : ""}
          {change}%
        </span>
      </div>

      <p className="mt-3 text-3xl font-bold text-dark-100">
        {value.toLocaleString()}
      </p>
      <p className="mt-1 text-sm text-dark-400">{label}</p>
    </motion.div>
  );
}
