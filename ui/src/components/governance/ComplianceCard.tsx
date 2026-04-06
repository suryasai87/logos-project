// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion } from "framer-motion";
import { Badge } from "@/components/common";
import type { ComplianceCardData } from "@/types";

function statusVariant(score: number): "passing" | "warning" | "failing" {
  if (score >= 90) return "passing";
  if (score >= 70) return "warning";
  return "failing";
}

interface Props {
  card: ComplianceCardData;
  index: number;
}

export function ComplianceCard({ card, index }: Props) {
  const completed = card.items.filter((i) => i.completed).length;

  return (
    <motion.div
      initial={{ opacity: 0, y: 16 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ delay: index * 0.1 }}
      className="flex flex-col rounded-xl border border-dark-700 bg-dark-800/50 p-5"
    >
      {/* Header */}
      <div className="flex items-center justify-between">
        <h4 className="text-base font-semibold text-dark-100">{card.title}</h4>
        <Badge variant={statusVariant(card.score)}>{card.score}%</Badge>
      </div>

      <p className="mt-1 text-xs text-dark-400">{card.description}</p>

      {/* Checklist */}
      <ul className="mt-4 flex-1 space-y-2">
        {card.items.map((item) => (
          <li key={item.id} className="flex items-center gap-2 text-sm">
            <span
              className={`flex h-5 w-5 shrink-0 items-center justify-center rounded border ${
                item.completed
                  ? "border-secondary-500/40 bg-secondary-500/20 text-secondary-400"
                  : "border-dark-600 bg-dark-700 text-dark-500"
              }`}
            >
              {item.completed ? "\u2713" : ""}
            </span>
            <span
              className={
                item.completed ? "text-dark-300" : "text-dark-400"
              }
            >
              {item.label}
            </span>
          </li>
        ))}
      </ul>

      {/* Footer */}
      <p className="mt-4 text-xs text-dark-500">
        {completed}/{card.items.length} controls met
      </p>
    </motion.div>
  );
}
