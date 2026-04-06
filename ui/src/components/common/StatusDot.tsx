// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

interface StatusDotProps {
  status: "active" | "inactive" | "warning" | "error";
  pulse?: boolean;
  size?: "sm" | "md";
  className?: string;
}

const colorMap: Record<string, string> = {
  active: "bg-secondary-500",
  inactive: "bg-dark-500",
  warning: "bg-accent-500",
  error: "bg-red-500",
};

const pulseColorMap: Record<string, string> = {
  active: "bg-secondary-400",
  inactive: "bg-dark-400",
  warning: "bg-accent-400",
  error: "bg-red-400",
};

const sizeMap: Record<string, string> = {
  sm: "h-2 w-2",
  md: "h-3 w-3",
};

export function StatusDot({
  status,
  pulse = false,
  size = "sm",
  className = "",
}: StatusDotProps) {
  return (
    <span className={`relative inline-flex ${sizeMap[size]} ${className}`}>
      {pulse && (
        <span
          className={`absolute inline-flex h-full w-full animate-ping rounded-full opacity-75 ${pulseColorMap[status]}`}
        />
      )}
      <span
        className={`relative inline-flex rounded-full ${sizeMap[size]} ${colorMap[status]}`}
      />
    </span>
  );
}
