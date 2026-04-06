// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useEffect, useState } from "react";
import { Input, Select } from "@/components/common";
import { useServerConfig, useUpdateServerConfig } from "@/hooks/useSettings";
import type { ServerConfig, StorageBackend } from "@/types";

const STORAGE_OPTIONS: { value: StorageBackend; label: string }[] = [
  { value: "memory", label: "In-Memory" },
  { value: "delta_lake", label: "Delta Lake" },
  { value: "postgresql", label: "PostgreSQL" },
];

export default function Settings() {
  const { data: serverConfig } = useServerConfig();
  const updateConfig = useUpdateServerConfig();

  const [form, setForm] = useState<Partial<ServerConfig>>({});

  // Sync fetched config into local form state
  useEffect(() => {
    if (serverConfig) setForm(serverConfig);
  }, [serverConfig]);

  const set = <K extends keyof ServerConfig>(key: K, value: ServerConfig[K]) =>
    setForm((prev) => ({ ...prev, [key]: value }));

  const handleSave = (e: React.FormEvent) => {
    e.preventDefault();
    updateConfig.mutate(form);
  };

  return (
    <div className="space-y-8 p-6">
      <div>
        <h1 className="text-2xl font-bold text-dark-100">Settings</h1>
        <p className="mt-1 text-sm text-dark-400">
          Server configuration, storage backend, and authentication
        </p>
      </div>

      <form onSubmit={handleSave} className="max-w-2xl space-y-8">
        {/* Server configuration */}
        <section className="space-y-4 rounded-xl border border-dark-700 bg-dark-800/50 p-5">
          <h2 className="text-lg font-semibold text-dark-100">
            Server Configuration
          </h2>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Input
              id="catalog"
              label="Catalog"
              value={form.catalog ?? ""}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
                set("catalog", e.target.value)
              }
              placeholder="logos_catalog"
            />
            <Input
              id="schema"
              label="Schema"
              value={form.schema ?? ""}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
                set("schema", e.target.value)
              }
              placeholder="ontology"
            />
          </div>
          <Input
            id="endpoint"
            label="Endpoint"
            value={form.endpoint ?? ""}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
              set("endpoint", e.target.value)
            }
            placeholder="http://localhost:8080"
          />
        </section>

        {/* Storage backend */}
        <section className="space-y-4 rounded-xl border border-dark-700 bg-dark-800/50 p-5">
          <h2 className="text-lg font-semibold text-dark-100">
            Storage Backend
          </h2>
          <Select
            id="storage"
            label="Backend"
            options={STORAGE_OPTIONS}
            value={form.storageBackend ?? "memory"}
            onChange={(e: React.ChangeEvent<HTMLSelectElement>) =>
              set("storageBackend", e.target.value as StorageBackend)
            }
          />
        </section>

        {/* Auth configuration */}
        <section className="space-y-4 rounded-xl border border-dark-700 bg-dark-800/50 p-5">
          <h2 className="text-lg font-semibold text-dark-100">
            Authentication
          </h2>
          <Input
            id="oauth-issuer"
            label="OAuth Issuer"
            value={form.oauthIssuer ?? ""}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
              set("oauthIssuer", e.target.value)
            }
            placeholder="https://accounts.example.com"
          />
          <Input
            id="oauth-audience"
            label="OAuth Audience"
            value={form.oauthAudience ?? ""}
            onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
              set("oauthAudience", e.target.value)
            }
            placeholder="logos-api"
          />
        </section>

        {/* MCP server status */}
        <section className="flex items-center justify-between rounded-xl border border-dark-700 bg-dark-800/50 p-5">
          <div>
            <h2 className="text-lg font-semibold text-dark-100">
              MCP Server
            </h2>
            <p className="text-sm text-dark-400">
              Model Context Protocol server connection status
            </p>
          </div>
          <span
            className={`inline-flex items-center gap-2 rounded-full px-3 py-1 text-xs font-medium ${
              form.mcpConnected
                ? "bg-secondary-500/20 text-secondary-400"
                : "bg-red-500/20 text-red-400"
            }`}
          >
            <span
              className={`h-2 w-2 rounded-full ${
                form.mcpConnected ? "bg-secondary-400" : "bg-red-400"
              }`}
            />
            {form.mcpConnected ? "Connected" : "Disconnected"}
          </span>
        </section>

        {/* Save */}
        <button
          type="submit"
          disabled={updateConfig.isPending}
          className="rounded-lg bg-primary-600 px-5 py-2.5 text-sm font-medium text-white transition hover:bg-primary-500 disabled:opacity-50"
        >
          {updateConfig.isPending ? "Saving..." : "Save Settings"}
        </button>
      </form>
    </div>
  );
}
