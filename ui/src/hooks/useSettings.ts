// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "@/api/client";
import type { ServerConfig } from "@/types";

export function useServerConfig() {
  return useQuery<ServerConfig>({
    queryKey: ["settings", "server"],
    queryFn: () => api.get("/settings/server"),
    placeholderData: {
      catalog: "logos_catalog",
      schema: "ontology",
      endpoint: "http://localhost:8080",
      storageBackend: "memory",
      oauthIssuer: "",
      oauthAudience: "",
      mcpConnected: false,
    },
  });
}

export function useUpdateServerConfig() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (config: Partial<ServerConfig>) =>
      api.put("/settings/server", config),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["settings", "server"] }),
  });
}
