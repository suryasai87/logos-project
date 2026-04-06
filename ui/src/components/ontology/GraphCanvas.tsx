// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import type { EntityType, Relationship } from "@/types";
import EntityNode from "./EntityNode";
import RelationshipLine from "./RelationshipLine";

interface GraphCanvasProps {
  entities: EntityType[];
  relationships: Relationship[];
  selectedEntityId: string | null;
  onSelectEntity: (id: string | null) => void;
}

/** Resolve the center point of an entity node for line drawing. */
function entityCenter(entity: EntityType): { x: number; y: number } {
  const nodeWidth = 180;
  const nodeHeight = 64;
  return {
    x: entity.position.x + nodeWidth / 2,
    y: entity.position.y + nodeHeight / 2,
  };
}

export default function GraphCanvas({
  entities,
  relationships,
  selectedEntityId,
  onSelectEntity,
}: GraphCanvasProps) {
  const entityMap = new Map(entities.map((e) => [e.id, e]));

  return (
    <svg
      className="h-full w-full"
      onClick={(e) => {
        // Deselect when clicking canvas background
        if (e.target === e.currentTarget) {
          onSelectEntity(null);
        }
      }}
    >
      {/* Grid background */}
      <defs>
        <pattern id="grid-sm" width="20" height="20" patternUnits="userSpaceOnUse">
          <circle cx="1" cy="1" r="0.5" fill="#334155" opacity="0.4" />
        </pattern>
        <pattern id="grid-lg" width="100" height="100" patternUnits="userSpaceOnUse">
          <rect width="100" height="100" fill="url(#grid-sm)" />
          <circle cx="1" cy="1" r="1" fill="#334155" opacity="0.6" />
        </pattern>
      </defs>
      <rect width="100%" height="100%" fill="url(#grid-lg)" />

      {/* Relationship lines (drawn first so they sit behind nodes) */}
      {relationships.map((rel) => {
        const source = entityMap.get(rel.sourceId);
        const target = entityMap.get(rel.targetId);
        if (!source || !target) return null;
        const sc = entityCenter(source);
        const tc = entityCenter(target);
        return (
          <RelationshipLine
            key={rel.id}
            sourceX={sc.x}
            sourceY={sc.y}
            targetX={tc.x}
            targetY={tc.y}
            label={rel.label}
          />
        );
      })}

      {/* Entity nodes */}
      {entities.map((entity) => (
        <EntityNode
          key={entity.id}
          entity={entity}
          selected={entity.id === selectedEntityId}
          onClick={onSelectEntity}
        />
      ))}
    </svg>
  );
}
