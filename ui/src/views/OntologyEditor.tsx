// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { useState, useCallback } from "react";
import { motion, AnimatePresence } from "framer-motion";
import type { Ontology, EntityType } from "@/types";
import GraphCanvas from "@/components/ontology/GraphCanvas";
import EntityInspector from "@/components/ontology/EntityInspector";
import OntologyToolbar from "@/components/ontology/OntologyToolbar";

// ---------------------------------------------------------------------------
// Demo data -- replace with real API / store integration
// ---------------------------------------------------------------------------
const DEMO_ONTOLOGY: Ontology = {
  name: "Healthcare Claims",
  version: "1.2.0",
  hipaaCompliant: true,
  entities: [
    {
      id: "patient",
      name: "Patient",
      description: "An individual receiving medical care.",
      role: "entity",
      position: { x: 80, y: 100 },
      superTypes: ["Person"],
      dataBinding: { catalog: "hls_catalog", schema: "gold", table: "patients" },
      properties: [
        { name: "patient_id", dataType: "uuid", required: true, unique: true, indexed: true },
        { name: "full_name", dataType: "string", required: true, sensitive: true },
        { name: "date_of_birth", dataType: "date", required: true, sensitive: true },
        { name: "ssn", dataType: "string", sensitive: true },
        { name: "active", dataType: "boolean" },
      ],
      constraints: [
        { type: "unique", columns: ["patient_id"], description: "Primary key" },
      ],
    },
    {
      id: "claim",
      name: "Claim",
      description: "An insurance claim submitted for a medical encounter.",
      role: "event",
      position: { x: 400, y: 80 },
      properties: [
        { name: "claim_id", dataType: "uuid", required: true, unique: true, indexed: true },
        { name: "amount", dataType: "decimal", required: true },
        { name: "status", dataType: "string" },
        { name: "submitted_at", dataType: "datetime", indexed: true },
      ],
      dataBinding: { catalog: "hls_catalog", schema: "gold", table: "claims" },
    },
    {
      id: "provider",
      name: "Provider",
      description: "Healthcare provider or facility.",
      role: "agent",
      position: { x: 240, y: 300 },
      properties: [
        { name: "npi", dataType: "string", required: true, unique: true },
        { name: "name", dataType: "string", required: true },
        { name: "specialty", dataType: "string" },
      ],
      dataBinding: { catalog: "hls_catalog", schema: "gold", table: "providers" },
    },
  ],
  relationships: [
    { id: "r1", name: "patient_claim", label: "submits", sourceId: "patient", targetId: "claim", cardinality: "1:N" },
    { id: "r2", name: "provider_claim", label: "processes", sourceId: "provider", targetId: "claim", cardinality: "1:N" },
  ],
};

// ---------------------------------------------------------------------------
// Component
// ---------------------------------------------------------------------------

export default function OntologyEditor() {
  const [ontology, setOntology] = useState<Ontology>(DEMO_ONTOLOGY);
  const [selectedEntityId, setSelectedEntityId] = useState<string | null>(null);

  const selectedEntity: EntityType | null =
    ontology.entities.find((e) => e.id === selectedEntityId) ?? null;

  const handleNameChange = useCallback(
    (name: string) => setOntology((prev) => ({ ...prev, name })),
    [],
  );

  // Placeholder action handlers
  const handleAddEntity = useCallback(() => {
    /* TODO: open new-entity dialog */
  }, []);
  const handleAddRelationship = useCallback(() => {
    /* TODO: open new-relationship dialog */
  }, []);
  const handleExport = useCallback(() => {
    /* TODO: export OWL/TTL */
  }, []);
  const handleValidate = useCallback(() => {
    /* TODO: run validation */
  }, []);

  return (
    <div className="flex h-full flex-col bg-dark-950">
      {/* Toolbar */}
      <OntologyToolbar
        name={ontology.name}
        version={ontology.version}
        hipaaCompliant={ontology.hipaaCompliant}
        onNameChange={handleNameChange}
        onAddEntity={handleAddEntity}
        onAddRelationship={handleAddRelationship}
        onExport={handleExport}
        onValidate={handleValidate}
      />

      {/* Main content: graph + inspector */}
      <div className="flex flex-1 overflow-hidden">
        {/* Graph canvas ~70% */}
        <div className="flex-[7] overflow-hidden">
          <GraphCanvas
            entities={ontology.entities}
            relationships={ontology.relationships}
            selectedEntityId={selectedEntityId}
            onSelectEntity={setSelectedEntityId}
          />
        </div>

        {/* Inspector panel ~30% */}
        <AnimatePresence mode="wait">
          <motion.aside
            key={selectedEntityId ?? "empty"}
            initial={{ width: 0, opacity: 0 }}
            animate={{ width: "30%", opacity: 1 }}
            exit={{ width: 0, opacity: 0 }}
            transition={{ type: "spring", stiffness: 300, damping: 30 }}
            className="flex-[3] border-l border-dark-700 bg-dark-900/60 backdrop-blur"
          >
            <EntityInspector entity={selectedEntity} />
          </motion.aside>
        </AnimatePresence>
      </div>
    </div>
  );
}
