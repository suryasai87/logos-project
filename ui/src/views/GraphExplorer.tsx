// Copyright 2024-2026 LOGOS Contributors
// SPDX-License-Identifier: Apache-2.0

import { useState } from 'react';
import { motion } from 'framer-motion';
import { PageHeader, Badge, Card } from '../components/common';
import { ForceGraph } from '../components/graph/ForceGraph';
import { GraphControls } from '../components/graph/GraphControls';
import { GraphLegend } from '../components/graph/GraphLegend';

const sampleNodes = [
  { id: 'patient', label: 'Patient', type: 'entity', color: '#818cf8', x: 200, y: 150 },
  { id: 'encounter', label: 'Encounter', type: 'entity', color: '#34d399', x: 400, y: 100 },
  { id: 'diagnosis', label: 'Diagnosis', type: 'entity', color: '#fbbf24', x: 500, y: 250 },
  { id: 'provider', label: 'Provider', type: 'entity', color: '#f472b6', x: 200, y: 300 },
  { id: 'medication', label: 'Medication', type: 'entity', color: '#38bdf8', x: 600, y: 150 },
];

const sampleEdges = [
  { source: 'patient', target: 'encounter', label: 'has_encounter' },
  { source: 'encounter', target: 'diagnosis', label: 'results_in' },
  { source: 'provider', target: 'encounter', label: 'performs' },
  { source: 'encounter', target: 'medication', label: 'prescribes' },
  { source: 'patient', target: 'provider', label: 'assigned_to' },
];

export default function GraphExplorer() {
  const [selectedNode, setSelectedNode] = useState<string | null>(null);
  const [depth, setDepth] = useState(2);
  const [zoom, setZoom] = useState(1);
  const [showLabels, setShowLabels] = useState(true);

  return (
    <div className="flex flex-col gap-4">
      <PageHeader
        title="Graph Explorer"
        subtitle="Interactive visualization of ontology relationships"
      >
        <Badge color="emerald">5 Entities</Badge>
        <Badge color="indigo">5 Relationships</Badge>
      </PageHeader>

      <div className="grid grid-cols-[1fr_280px] gap-4">
        <motion.div
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          className="bg-slate-800 rounded-xl border border-slate-700 overflow-hidden"
          style={{ height: '500px' }}
        >
          <ForceGraph
            nodes={sampleNodes}
            edges={sampleEdges}
            selectedNode={selectedNode}
            onSelectNode={setSelectedNode}
            zoom={zoom}
            showLabels={showLabels}
          />
        </motion.div>

        <div className="flex flex-col gap-4">
          <GraphControls
            depth={depth}
            onDepthChange={setDepth}
            zoom={zoom}
            onZoomChange={setZoom}
            showLabels={showLabels}
            onToggleLabels={() => setShowLabels(!showLabels)}
          />
          <GraphLegend nodes={sampleNodes} />
          {selectedNode && (
            <Card>
              <h3 className="text-sm font-semibold text-white mb-2">Selected</h3>
              <p className="text-slate-400 text-xs">
                {sampleNodes.find(n => n.id === selectedNode)?.label}
              </p>
            </Card>
          )}
        </div>
      </div>
    </div>
  );
}
