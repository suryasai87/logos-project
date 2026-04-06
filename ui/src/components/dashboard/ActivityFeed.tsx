// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion } from "framer-motion";
import { Badge } from "@/components/common";
import type { ActivityEntry } from "@/types";

function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime();
  const mins = Math.floor(diff / 60_000);
  if (mins < 60) return `${mins}m ago`;
  const hrs = Math.floor(mins / 60);
  if (hrs < 24) return `${hrs}h ago`;
  return `${Math.floor(hrs / 24)}d ago`;
}

interface Props {
  entries: ActivityEntry[];
}

export function ActivityFeed({ entries }: Props) {
  return (
    <div className="rounded-xl border border-dark-700 bg-dark-800/50 p-5">
      <h3 className="mb-4 text-lg font-semibold text-dark-100">
        Recent Activity
      </h3>

      <ul className="space-y-3">
        {entries.map((entry, i) => (
          <motion.li
            key={entry.id}
            initial={{ opacity: 0, y: 8 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ delay: i * 0.06 }}
            className="flex items-start gap-3 rounded-lg border border-dark-700/50 bg-dark-800 px-4 py-3"
          >
            <Badge variant="blue">{entry.user}</Badge>

            <div className="min-w-0 flex-1">
              <p className="text-sm text-dark-200">
                {entry.action}{" "}
                <span className="font-medium text-dark-100">
                  {entry.resource}
                </span>
              </p>
              <p className="mt-0.5 text-xs text-dark-500">
                {timeAgo(entry.timestamp)}
              </p>
            </div>
          </motion.li>
        ))}
      </ul>
    </div>
  );
}
