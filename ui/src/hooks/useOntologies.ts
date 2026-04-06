// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import {
  useQuery,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";
import {
  fetchOntologies,
  fetchOntology,
  createOntology,
  updateOntology,
  deleteOntology,
  executeSPARQL,
  getCompliance,
  getAuditTrail,
} from "@/api/client";
import type { ListParams } from "@/types/api";
import type { Ontology } from "@/types/ontology";

const ONTOLOGY_KEYS = {
  all: ["ontologies"] as const,
  lists: () => [...ONTOLOGY_KEYS.all, "list"] as const,
  list: (params?: ListParams) => [...ONTOLOGY_KEYS.lists(), params] as const,
  details: () => [...ONTOLOGY_KEYS.all, "detail"] as const,
  detail: (id: string) => [...ONTOLOGY_KEYS.details(), id] as const,
  compliance: (id: string) => [...ONTOLOGY_KEYS.detail(id), "compliance"] as const,
  audit: (id: string, params?: ListParams) =>
    [...ONTOLOGY_KEYS.detail(id), "audit", params] as const,
};

/** Fetch paginated list of ontologies */
export function useOntologies(params?: ListParams) {
  return useQuery({
    queryKey: ONTOLOGY_KEYS.list(params),
    queryFn: () => fetchOntologies(params),
  });
}

/** Fetch a single ontology by ID */
export function useOntology(id: string | null) {
  return useQuery({
    queryKey: ONTOLOGY_KEYS.detail(id!),
    queryFn: () => fetchOntology(id!),
    enabled: !!id,
  });
}

/** Create a new ontology */
export function useCreateOntology() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (data: Partial<Ontology>) => createOntology(data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ONTOLOGY_KEYS.lists() });
    },
  });
}

/** Update an existing ontology */
export function useUpdateOntology() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: ({ id, data }: { id: string; data: Partial<Ontology> }) =>
      updateOntology(id, data),
    onSuccess: (_data, variables) => {
      queryClient.invalidateQueries({
        queryKey: ONTOLOGY_KEYS.detail(variables.id),
      });
      queryClient.invalidateQueries({ queryKey: ONTOLOGY_KEYS.lists() });
    },
  });
}

/** Delete an ontology */
export function useDeleteOntology() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => deleteOntology(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ONTOLOGY_KEYS.lists() });
    },
  });
}

/** Execute a SPARQL query against an ontology */
export function useSPARQL() {
  return useMutation({
    mutationFn: ({ ontologyId, query }: { ontologyId: string; query: string }) =>
      executeSPARQL(ontologyId, query),
  });
}

/** Fetch compliance report for an ontology */
export function useCompliance(ontologyId: string | null) {
  return useQuery({
    queryKey: ONTOLOGY_KEYS.compliance(ontologyId!),
    queryFn: () => getCompliance(ontologyId!),
    enabled: !!ontologyId,
  });
}

/** Fetch audit trail for an ontology */
export function useAuditTrail(ontologyId: string | null, params?: ListParams) {
  return useQuery({
    queryKey: ONTOLOGY_KEYS.audit(ontologyId!, params),
    queryFn: () => getAuditTrail(ontologyId!, params),
    enabled: !!ontologyId,
  });
}
