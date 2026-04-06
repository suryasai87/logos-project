// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React, { useRef, useMemo, useCallback } from "react";
import { motion } from "framer-motion";

interface SPARQLEditorProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
}

const SAMPLE_QUERY = `PREFIX rdf: <http://www.w3.org/1999/02/22-rdf-syntax-ns#>
PREFIX rdfs: <http://www.w3.org/2000/01/rdf-schema#>
PREFIX fhir: <http://hl7.org/fhir/>
PREFIX snomed: <http://snomed.info/id/>

# Find all patients with their diagnoses and prescriptions
SELECT ?patient ?name ?diagnosis ?medication ?dosage
WHERE {
  ?patient rdf:type fhir:Patient ;
           fhir:name ?name ;
           fhir:condition ?condition .

  ?condition fhir:code ?diagnosis ;
             fhir:clinicalStatus "active" .

  OPTIONAL {
    ?patient fhir:medicationRequest ?rx .
    ?rx fhir:medicationCodeableConcept ?medication ;
        fhir:dosageInstruction ?dosage .
  }
}
ORDER BY ?name
LIMIT 100`;

/** SPARQL keywords for syntax highlighting */
const SPARQL_KEYWORDS = [
  "SELECT", "CONSTRUCT", "DESCRIBE", "ASK", "WHERE",
  "PREFIX", "BASE", "OPTIONAL", "UNION", "FILTER",
  "GRAPH", "ORDER", "BY", "LIMIT", "OFFSET",
  "DISTINCT", "REDUCED", "FROM", "NAMED", "AS",
  "GROUP", "HAVING", "VALUES", "BIND", "SERVICE",
  "MINUS", "EXISTS", "NOT", "IN", "INSERT",
  "DELETE", "DATA", "LOAD", "CLEAR", "DROP",
  "CREATE", "COPY", "MOVE", "ADD", "ASC", "DESC",
];

/**
 * Apply CSS-class-based syntax highlighting to SPARQL text.
 * Returns an HTML string with <span> wrappers for keywords,
 * variables, IRIs, strings, and comments.
 */
function highlightSPARQL(code: string): string {
  // Escape HTML entities first
  let html = code
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;");

  // Comments: # to end of line
  html = html.replace(/(#[^\n]*)/g, '<span class="sparql-comment">$1</span>');

  // Strings: "..." or '...'
  html = html.replace(
    /(&quot;[^&]*?&quot;|"[^"]*?"|'[^']*?')/g,
    '<span class="sparql-string">$1</span>',
  );

  // IRIs: <...>
  html = html.replace(
    /(&lt;[^&]*?&gt;)/g,
    '<span class="sparql-iri">$1</span>',
  );

  // Prefixed names: prefix:localName
  html = html.replace(
    /\b([a-zA-Z_][\w-]*:[a-zA-Z_][\w-]*)\b/g,
    '<span class="sparql-iri">$1</span>',
  );

  // Variables: ?var or $var
  html = html.replace(
    /([?$]\w+)/g,
    '<span class="sparql-variable">$1</span>',
  );

  // Keywords (case-insensitive)
  const kwPattern = new RegExp(
    `\\b(${SPARQL_KEYWORDS.join("|")})\\b`,
    "gi",
  );
  html = html.replace(kwPattern, '<span class="sparql-keyword">$1</span>');

  return html;
}

export { SAMPLE_QUERY };

export const SPARQLEditor: React.FC<SPARQLEditorProps> = ({
  value,
  onChange,
  placeholder = SAMPLE_QUERY,
}) => {
  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const highlightRef = useRef<HTMLDivElement>(null);

  const highlighted = useMemo(() => highlightSPARQL(value || ""), [value]);

  const lines = useMemo(() => {
    const text = value || "";
    return text.split("\n").length;
  }, [value]);

  const handleScroll = useCallback(() => {
    if (textareaRef.current && highlightRef.current) {
      highlightRef.current.scrollTop = textareaRef.current.scrollTop;
      highlightRef.current.scrollLeft = textareaRef.current.scrollLeft;
    }
  }, []);

  return (
    <motion.div
      initial={{ opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.3 }}
      className="relative flex h-full overflow-hidden rounded-lg border border-slate-700 bg-slate-950"
    >
      {/* Line numbers */}
      <div className="flex-shrink-0 select-none border-r border-slate-700 bg-slate-900 px-3 py-3 text-right font-mono text-xs leading-6 text-slate-500">
        {Array.from({ length: Math.max(lines, 20) }, (_, i) => (
          <div key={i}>{i + 1}</div>
        ))}
      </div>

      {/* Editor area */}
      <div className="relative flex-1">
        {/* Syntax-highlighted overlay */}
        <div
          ref={highlightRef}
          className="pointer-events-none absolute inset-0 overflow-hidden whitespace-pre-wrap break-words p-3 font-mono text-sm leading-6 text-transparent"
          aria-hidden="true"
          dangerouslySetInnerHTML={{ __html: highlighted }}
        />

        {/* Actual textarea */}
        <textarea
          ref={textareaRef}
          value={value}
          onChange={(e) => onChange(e.target.value)}
          onScroll={handleScroll}
          placeholder={placeholder}
          spellCheck={false}
          className="absolute inset-0 w-full resize-none bg-transparent p-3 font-mono text-sm leading-6 text-slate-100 caret-indigo-400 placeholder-slate-600 focus:outline-none"
          style={{ caretColor: "#818cf8" }}
        />
      </div>
    </motion.div>
  );
};
