// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { motion, AnimatePresence } from "framer-motion";
import type { EntityType } from "@/types";
import PropertyItem from "./PropertyItem";

interface EntityInspectorProps {
  entity: EntityType | null;
}

export default function EntityInspector({ entity }: EntityInspectorProps) {
  return (
    <AnimatePresence mode="wait">
      {entity ? (
        <motion.div
          key={entity.id}
          initial={{ x: 40, opacity: 0 }}
          animate={{ x: 0, opacity: 1 }}
          exit={{ x: 40, opacity: 0 }}
          transition={{ type: "spring", stiffness: 300, damping: 30 }}
          className="flex h-full flex-col overflow-y-auto"
        >
          {/* Header */}
          <div className="border-b border-dark-700 px-5 py-4">
            <h2 className="text-lg font-semibold text-dark-100">
              {entity.name}
            </h2>
            {entity.description && (
              <p className="mt-1 text-sm text-dark-400">{entity.description}</p>
            )}
            {entity.role && (
              <span className="mt-2 inline-block rounded-full bg-primary-500/20 px-2.5 py-0.5 text-xs font-medium text-primary-300">
                {entity.role}
              </span>
            )}
          </div>

          {/* SuperTypes */}
          {entity.superTypes && entity.superTypes.length > 0 && (
            <div className="border-b border-dark-700 px-5 py-3">
              <h3 className="mb-2 text-xs font-semibold uppercase tracking-wider text-dark-400">
                Inherits From
              </h3>
              <div className="flex flex-wrap gap-1.5">
                {entity.superTypes.map((st) => (
                  <span
                    key={st}
                    className="rounded bg-dark-700 px-2 py-0.5 text-xs text-dark-300"
                  >
                    {st}
                  </span>
                ))}
              </div>
            </div>
          )}

          {/* Properties */}
          <div className="border-b border-dark-700 px-5 py-3">
            <h3 className="mb-2 text-xs font-semibold uppercase tracking-wider text-dark-400">
              Properties ({entity.properties.length})
            </h3>
            <div className="flex flex-col gap-1.5">
              {entity.properties.map((prop) => (
                <PropertyItem key={prop.name} property={prop} />
              ))}
              {entity.properties.length === 0 && (
                <p className="py-2 text-sm italic text-dark-500">
                  No properties defined
                </p>
              )}
            </div>
          </div>

          {/* Constraints */}
          {entity.constraints && entity.constraints.length > 0 && (
            <div className="border-b border-dark-700 px-5 py-3">
              <h3 className="mb-2 text-xs font-semibold uppercase tracking-wider text-dark-400">
                Constraints ({entity.constraints.length})
              </h3>
              <div className="flex flex-col gap-1.5">
                {entity.constraints.map((c, i) => (
                  <div
                    key={i}
                    className="rounded-lg border border-transparent bg-dark-800/60 px-3 py-2 text-sm"
                  >
                    <span className="mr-2 rounded bg-dark-600 px-1.5 py-0.5 text-xs text-dark-300">
                      {c.type}
                    </span>
                    <span className="text-dark-300">
                      {c.description ?? c.expression ?? c.columns?.join(", ")}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* Data Binding */}
          {entity.dataBinding && (
            <div className="px-5 py-3">
              <h3 className="mb-2 text-xs font-semibold uppercase tracking-wider text-dark-400">
                Data Binding
              </h3>
              <div className="rounded-lg border border-dark-700 bg-dark-800/60 px-3 py-2">
                <code className="text-xs text-secondary-400">
                  {entity.dataBinding.catalog}.{entity.dataBinding.schema}.
                  {entity.dataBinding.table}
                </code>
              </div>
            </div>
          )}
        </motion.div>
      ) : (
        <motion.div
          key="empty"
          initial={{ opacity: 0 }}
          animate={{ opacity: 1 }}
          exit={{ opacity: 0 }}
          className="flex h-full items-center justify-center px-5"
        >
          <p className="text-center text-sm text-dark-500">
            Select an entity on the graph to inspect its properties.
          </p>
        </motion.div>
      )}
    </AnimatePresence>
  );
}
