// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

interface OntologyToolbarProps {
  name: string;
  version: string;
  hipaaCompliant?: boolean;
  onNameChange: (name: string) => void;
  onAddEntity: () => void;
  onAddRelationship: () => void;
  onExport: () => void;
  onValidate: () => void;
}

export default function OntologyToolbar({
  name,
  version,
  hipaaCompliant,
  onNameChange,
  onAddEntity,
  onAddRelationship,
  onExport,
  onValidate,
}: OntologyToolbarProps) {
  return (
    <div className="flex items-center justify-between border-b border-dark-700 bg-dark-900/80 px-5 py-3 backdrop-blur">
      {/* Left: name + badges */}
      <div className="flex items-center gap-3">
        <input
          type="text"
          value={name}
          onChange={(e) => onNameChange(e.target.value)}
          className="bg-transparent text-lg font-semibold text-dark-100 outline-none focus:border-b focus:border-primary-500"
          aria-label="Ontology name"
        />

        <span className="rounded-full bg-primary-500/20 px-2.5 py-0.5 text-xs font-medium text-primary-300">
          v{version}
        </span>

        {hipaaCompliant && (
          <span className="rounded-full bg-red-500/20 px-2.5 py-0.5 text-xs font-semibold text-red-400">
            HIPAA
          </span>
        )}
      </div>

      {/* Right: action buttons */}
      <div className="flex items-center gap-2">
        <ToolbarButton label="Add Entity" onClick={onAddEntity} variant="primary" />
        <ToolbarButton label="Add Relationship" onClick={onAddRelationship} />
        <ToolbarButton label="Validate" onClick={onValidate} />
        <ToolbarButton label="Export OWL" onClick={onExport} variant="secondary" />
      </div>
    </div>
  );
}

function ToolbarButton({
  label,
  onClick,
  variant,
}: {
  label: string;
  onClick: () => void;
  variant?: "primary" | "secondary";
}) {
  const base = "rounded-lg px-3 py-1.5 text-sm font-medium transition-colors";
  const styles =
    variant === "primary"
      ? `${base} bg-primary-600 text-white hover:bg-primary-500`
      : variant === "secondary"
        ? `${base} bg-secondary-600 text-white hover:bg-secondary-500`
        : `${base} bg-dark-700 text-dark-300 hover:bg-dark-600 hover:text-dark-100`;

  return (
    <button onClick={onClick} className={styles}>
      {label}
    </button>
  );
}
