// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import React from "react";
import { motion } from "framer-motion";

interface CardProps {
  children: React.ReactNode;
  onClick?: () => void;
  hover?: boolean;
  className?: string;
  padding?: "sm" | "md" | "lg";
}

const paddingMap: Record<string, string> = {
  sm: "p-3",
  md: "p-5",
  lg: "p-7",
};

export function Card({
  children,
  onClick,
  hover = false,
  className = "",
  padding = "md",
}: CardProps) {
  return (
    <motion.div
      initial={{ opacity: 0, y: 8 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ duration: 0.2, ease: "easeOut" }}
      whileHover={
        hover || onClick
          ? { scale: 1.01, borderColor: "rgba(99,102,241,0.4)" }
          : undefined
      }
      whileTap={onClick ? { scale: 0.99 } : undefined}
      onClick={onClick}
      className={`logos-card ${paddingMap[padding]} ${
        onClick ? "cursor-pointer" : ""
      } ${className}`}
      role={onClick ? "button" : undefined}
      tabIndex={onClick ? 0 : undefined}
    >
      {children}
    </motion.div>
  );
}
