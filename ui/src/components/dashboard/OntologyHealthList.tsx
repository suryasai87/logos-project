// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion } from "framer-motion";
import type { OntologyHealth } from "@/types";

function scoreColor(score: number): string {
  if (score >= 90) return "bg-secondary-500";
  if (score >= 70) return "bg-accent-500";
  return "bg-red-500";
}

interface Props {
  items: OntologyHealth[];
}

export function OntologyHealthList({ items }: Props) {
  return (
    <div className="rounded-xl border border-dark-700 bg-dark-800/50 p-5">
      <h3 className="mb-4 text-lg font-semibold text-dark-100">
        Ontology Health
      </h3>

      <ul className="space-y-4">
        {items.map((item, i) => (
          <motion.li
            key={item.id}
            initial={{ opacity: 0, x: -12 }}
            animate={{ opacity: 1, x: 0 }}
            transition={{ delay: i * 0.08 }}
            className="space-y-1.5"
          >
            <div className="flex items-center justify-between text-sm">
              <span className="font-medium text-dark-200">{item.name}</span>
              <span className="text-dark-400">
                {item.score}% &middot; {item.entityCount} entities
              </span>
            </div>

            <div className="h-2 w-full overflow-hidden rounded-full bg-dark-700">
              <motion.div
                className={`h-full rounded-full ${scoreColor(item.score)}`}
                initial={{ width: 0 }}
                animate={{ width: `${item.score}%` }}
                transition={{ duration: 0.6, delay: i * 0.08 }}
              />
            </div>
          </motion.li>
        ))}
      </ul>
    </div>
  );
}
