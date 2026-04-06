// Copyright 2024 LOGOS Project
// Licensed under the Apache License, Version 2.0

import { create } from "zustand";

export type Theme = "dark" | "light";
export type CurrentView =
  | "dashboard"
  | "ontologies"
  | "editor"
  | "sparql"
  | "compliance"
  | "audit"
  | "settings";

interface UIState {
  sidebarOpen: boolean;
  theme: Theme;
  currentView: CurrentView;

  setSidebarOpen: (open: boolean) => void;
  toggleSidebar: () => void;
  setTheme: (theme: Theme) => void;
  setCurrentView: (view: CurrentView) => void;
}

export const useUIStore = create<UIState>((set) => ({
  sidebarOpen: true,
  theme: "dark",
  currentView: "dashboard",

  setSidebarOpen: (open) => set({ sidebarOpen: open }),
  toggleSidebar: () => set((state) => ({ sidebarOpen: !state.sidebarOpen })),
  setTheme: (theme) => set({ theme }),
  setCurrentView: (view) => set({ currentView: view }),
}));
