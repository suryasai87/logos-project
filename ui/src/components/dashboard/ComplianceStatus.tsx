// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion } from "framer-motion";
import { Badge } from "@/components/common";
import type { ComplianceScore } from "@/types";

interface Props {
  scores: ComplianceScore[];
}

export function ComplianceStatus({ scores }: Props) {
  return (
    <div className="rounded-xl border border-dark-700 bg-dark-800/50 p-5">
      <h3 className="mb-4 text-lg font-semibold text-dark-100">
        Compliance Status
      </h3>

      <div className="grid grid-cols-2 gap-3">
        {scores.map((s, i) => (
          <motion.div
            key={s.standard}
            initial={{ opacity: 0, scale: 0.95 }}
            animate={{ opacity: 1, scale: 1 }}
            transition={{ delay: i * 0.07 }}
            className="flex items-center justify-between rounded-lg border border-dark-700 bg-dark-800 px-4 py-3"
          >
            <div>
              <p className="text-sm font-medium text-dark-200">
                {s.standard}
              </p>
              <p className="text-2xl font-bold text-dark-100">{s.score}%</p>
            </div>
            <Badge variant={s.status}>{s.status}</Badge>
          </motion.div>
        ))}
      </div>
    </div>
  );
}
