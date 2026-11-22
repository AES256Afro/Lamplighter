// Lamplighter's entries in the sidebar's System group (hooked into
// src/navigation/sidebar/sidebar-items.ts; see docs/LAMPLIGHTER.md).
import { Layers } from "lucide-react";

import type { NavMainItem } from "@/navigation/sidebar/sidebar-items";

export const lamplighterSystemItems: NavMainItem[] = [
  { id: "tiers", title: "Model tiers", url: "/system/tiers", icon: Layers },
];
