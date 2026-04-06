// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { create } from "zustand";
import type { Ontology, EntityType } from "@/types/ontology";

interface OntologyState {
  /** Currently selected ontology ID */
  selectedOntologyId: string | null;
  /** Cached list of ontologies for quick access */
  ontologies: Ontology[];
  /** Currently selected entity type within an ontology */
  selectedEntity: EntityType | null;

  // Setters
  setSelectedOntologyId: (id: string | null) => void;
  setOntologies: (ontologies: Ontology[]) => void;
  setSelectedEntity: (entity: EntityType | null) => void;
  clearSelection: () => void;
}

export const useOntologyStore = create<OntologyState>((set) => ({
  selectedOntologyId: null,
  ontologies: [],
  selectedEntity: null,

  setSelectedOntologyId: (id) => set({ selectedOntologyId: id }),
  setOntologies: (ontologies) => set({ ontologies }),
  setSelectedEntity: (entity) => set({ selectedEntity: entity }),
  clearSelection: () =>
    set({ selectedOntologyId: null, selectedEntity: null }),
}));
