// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useCallback, useEffect, useRef, useState } from "react";
import { AnimatePresence } from "framer-motion";
import { GraphNode, type GraphNodeData } from "./GraphNode";
import { GraphEdge, GraphEdgeMarkers, type GraphEdgeData } from "./GraphEdge";
import type { EntityType, Relationship } from "@/types";

/* ------------------------------------------------------------------ */
/*  Minimal force-simulation (pure math, no D3 dependency)            */
/* ------------------------------------------------------------------ */

interface SimNode {
  id: string;
  x: number;
  y: number;
  vx: number;
  vy: number;
}

interface SimLink {
  source: string;
  target: string;
}

const REPULSION = 8000;
const ATTRACTION = 0.005;
const DAMPING = 0.85;
const CENTER_GRAVITY = 0.01;
const ITERATIONS_PER_TICK = 3;

function runSimulationTick(
  nodes: SimNode[],
  links: SimLink[],
  cx: number,
  cy: number,
) {
  const nodeMap = new Map(nodes.map((n) => [n.id, n]));

  for (let iter = 0; iter < ITERATIONS_PER_TICK; iter++) {
    // Repulsion between all node pairs
    for (let i = 0; i < nodes.length; i++) {
      for (let j = i + 1; j < nodes.length; j++) {
        const a = nodes[i];
        const b = nodes[j];
        let dx = b.x - a.x;
        let dy = b.y - a.y;
        const dist = Math.sqrt(dx * dx + dy * dy) || 1;
        const force = REPULSION / (dist * dist);
        const fx = (dx / dist) * force;
        const fy = (dy / dist) * force;
        a.vx -= fx;
        a.vy -= fy;
        b.vx += fx;
        b.vy += fy;
      }
    }

    // Attraction along links
    for (const link of links) {
      const a = nodeMap.get(link.source);
      const b = nodeMap.get(link.target);
      if (!a || !b) continue;
      const dx = b.x - a.x;
      const dy = b.y - a.y;
      const fx = dx * ATTRACTION;
      const fy = dy * ATTRACTION;
      a.vx += fx;
      a.vy += fy;
      b.vx -= fx;
      b.vy -= fy;
    }

    // Center gravity
    for (const n of nodes) {
      n.vx += (cx - n.x) * CENTER_GRAVITY;
      n.vy += (cy - n.y) * CENTER_GRAVITY;
    }

    // Integrate
    for (const n of nodes) {
      n.vx *= DAMPING;
      n.vy *= DAMPING;
      n.x += n.vx;
      n.y += n.vy;
    }
  }
}

/* ------------------------------------------------------------------ */
/*  Component                                                         */
/* ------------------------------------------------------------------ */

interface ForceGraphProps {
  entities: EntityType[];
  relationships: Relationship[];
  selectedId?: string | null;
  visibleRoles: Set<string>;
  showLabels?: boolean;
  zoom: number;
  panX: number;
  panY: number;
  onSelectNode?: (id: string) => void;
  onHoverNode?: (id: string | null) => void;
}

export function ForceGraph({
  entities,
  relationships,
  selectedId,
  visibleRoles,
  showLabels = true,
  zoom,
  panX,
  panY,
  onSelectNode,
  onHoverNode,
}: ForceGraphProps) {
  const svgRef = useRef<SVGSVGElement>(null);
  const simNodesRef = useRef<SimNode[]>([]);
  const [positions, setPositions] = useState<Map<string, { x: number; y: number }>>(
    new Map(),
  );
  const rafRef = useRef<number>(0);
  const tickRef = useRef(0);

  // Filter visible entities
  const visibleEntities = entities.filter(
    (e) => visibleRoles.has(e.role ?? "entity"),
  );
  const visibleIds = new Set(visibleEntities.map((e) => e.id));
  const visibleRelationships = relationships.filter(
    (r) => visibleIds.has(r.sourceId) && visibleIds.has(r.targetId),
  );

  // Sync simulation nodes when entities change
  useEffect(() => {
    const existing = new Map(simNodesRef.current.map((n) => [n.id, n]));
    simNodesRef.current = visibleEntities.map((e) => {
      const prev = existing.get(e.id);
      return prev ?? { id: e.id, x: e.position.x, y: e.position.y, vx: 0, vy: 0 };
    });
    tickRef.current = 0;
  }, [visibleEntities.map((e) => e.id).join(",")]);

  // Run simulation loop
  useEffect(() => {
    const MAX_TICKS = 200;
    let running = true;

    function tick() {
      if (!running) return;
      if (tickRef.current < MAX_TICKS) {
        const svg = svgRef.current;
        const w = svg?.clientWidth ?? 800;
        const h = svg?.clientHeight ?? 600;
        const links: SimLink[] = visibleRelationships.map((r) => ({
          source: r.sourceId,
          target: r.targetId,
        }));
        runSimulationTick(simNodesRef.current, links, w / 2, h / 2);
        tickRef.current++;

        const next = new Map<string, { x: number; y: number }>();
        for (const n of simNodesRef.current) {
          next.set(n.id, { x: n.x, y: n.y });
        }
        setPositions(next);
      }
      rafRef.current = requestAnimationFrame(tick);
    }

    rafRef.current = requestAnimationFrame(tick);
    return () => {
      running = false;
      cancelAnimationFrame(rafRef.current);
    };
  }, [visibleEntities.map((e) => e.id).join(","), visibleRelationships.length]);

  // Build render data
  const graphNodes: GraphNodeData[] = visibleEntities.map((e) => {
    const pos = positions.get(e.id) ?? e.position;
    return {
      id: e.id,
      label: e.name,
      role: e.role ?? "entity",
      x: pos.x,
      y: pos.y,
      description: e.description,
    };
  });

  const nodePositionMap = new Map(graphNodes.map((n) => [n.id, n]));

  const graphEdges: GraphEdgeData[] = visibleRelationships
    .map((r) => {
      const src = nodePositionMap.get(r.sourceId);
      const tgt = nodePositionMap.get(r.targetId);
      if (!src || !tgt) return null;
      return {
        id: r.id,
        label: r.label,
        sourceX: src.x,
        sourceY: src.y,
        targetX: tgt.x,
        targetY: tgt.y,
      };
    })
    .filter(Boolean) as GraphEdgeData[];

  // Tooltip state
  const [hoveredId, setHoveredId] = useState<string | null>(null);
  const hoveredNode = graphNodes.find((n) => n.id === hoveredId);

  const handleHover = useCallback(
    (id: string | null) => {
      setHoveredId(id);
      onHoverNode?.(id);
    },
    [onHoverNode],
  );

  return (
    <svg
      ref={svgRef}
      className="h-full w-full"
      style={{ background: "transparent" }}
    >
      <g transform={`translate(${panX},${panY}) scale(${zoom})`}>
        <GraphEdgeMarkers />

        {/* Edges below nodes */}
        {graphEdges.map((edge) => (
          <GraphEdge key={edge.id} edge={edge} showLabel={showLabels} />
        ))}

        {/* Nodes */}
        <AnimatePresence>
          {graphNodes.map((node) => (
            <GraphNode
              key={node.id}
              node={node}
              selected={node.id === selectedId}
              showLabel={showLabels}
              onSelect={onSelectNode}
              onHover={handleHover}
            />
          ))}
        </AnimatePresence>
      </g>

      {/* Tooltip overlay */}
      {hoveredNode && (
        <foreignObject
          x={hoveredNode.x * zoom + panX + 36}
          y={hoveredNode.y * zoom + panY - 20}
          width={220}
          height={80}
          style={{ pointerEvents: "none", overflow: "visible" }}
        >
          <div className="rounded-lg border border-dark-600 bg-dark-900/95 px-3 py-2 shadow-xl backdrop-blur">
            <p className="text-sm font-semibold text-dark-100">
              {hoveredNode.label}
            </p>
            <p className="text-xs capitalize text-primary-400">
              {hoveredNode.role}
            </p>
            {hoveredNode.description && (
              <p className="mt-1 line-clamp-2 text-xs text-dark-400">
                {hoveredNode.description}
              </p>
            )}
          </div>
        </foreignObject>
      )}
    </svg>
  );
}
