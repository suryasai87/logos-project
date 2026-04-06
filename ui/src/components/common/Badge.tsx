// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";

const variants: Record<string, string> = {
  passing: "bg-emerald-500/20 text-emerald-400 border-emerald-500/30",
  warning: "bg-amber-500/20 text-amber-400 border-amber-500/30",
  failing: "bg-red-500/20 text-red-400 border-red-500/30",
  neutral: "bg-slate-500/20 text-slate-300 border-slate-500/30",
  blue: "bg-blue-500/20 text-blue-400 border-blue-500/30",
};

interface BadgeProps {
  children: React.ReactNode;
  variant?: keyof typeof variants;
  className?: string;
}

export function Badge({ children, variant = "neutral", className = "" }: BadgeProps) {
  return (
    <span
      className={`inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium ${variants[variant] ?? variants.neutral} ${className}`}
    >
      {children}
    </span>
  );
}
