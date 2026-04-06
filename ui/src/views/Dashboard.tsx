// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion } from "framer-motion";
import { StatsCard } from "@/components/dashboard/StatsCard";
import { OntologyHealthList } from "@/components/dashboard/OntologyHealthList";
import { ComplianceStatus } from "@/components/dashboard/ComplianceStatus";
import { ActivityFeed } from "@/components/dashboard/ActivityFeed";
import {
  useStats,
  useOntologyHealth,
  useComplianceScores,
  useRecentActivity,
} from "@/hooks/useDashboard";

const stagger = {
  hidden: { opacity: 0 },
  visible: {
    opacity: 1,
    transition: { staggerChildren: 0.08 },
  },
};

export default function Dashboard() {
  const { data: stats = [] } = useStats();
  const { data: healthItems = [] } = useOntologyHealth();
  const { data: compliance = [] } = useComplianceScores();
  const { data: activity = [] } = useRecentActivity();

  return (
    <div className="space-y-8 p-6">
      {/* Page header */}
      <div>
        <h1 className="text-2xl font-bold text-dark-100">Dashboard</h1>
        <p className="mt-1 text-sm text-dark-400">
          Ontology platform overview and health metrics
        </p>
      </div>

      {/* Stats grid */}
      <motion.div
        variants={stagger}
        initial="hidden"
        animate="visible"
        className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4"
      >
        {stats.map((stat) => (
          <StatsCard key={stat.label} {...stat} />
        ))}
      </motion.div>

      {/* Two-column lower section */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        <OntologyHealthList items={healthItems} />
        <ComplianceStatus scores={compliance} />
      </div>

      {/* Activity feed */}
      <ActivityFeed entries={activity} />
    </div>
  );
}
