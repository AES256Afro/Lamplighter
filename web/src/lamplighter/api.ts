// Lamplighter's API calls: model tiers and Find models (server/lamplighter_*.go).
// Uses ARTEX's authenticated fetch helper, so errors and sign-in behave the same.
import { http } from "@/lib/api";

export type TierName = "frontier" | "strong" | "fast";

export interface LamplighterTiers {
  frontier: number | null;
  strong: number | null;
  fast: number | null;
  fallback: boolean;
  escalate: boolean;
}

export interface TierAgent {
  tier: TierName;
  key: string;
  name?: string;
  exists: boolean;
  bound_profile_id: number | null;
  matches_tier: boolean;
}

export interface TiersView {
  tiers: LamplighterTiers;
  agents: TierAgent[] | null;
  pool_enabled: boolean;
  pool_bind_fallback: boolean;
  active_profile_id: number | null;
}

export interface ModelAddresses {
  fixed: string[];
  added: string[];
}

export interface FoundModel {
  id: string;
  profile_id: number | null;
}

export interface ModelSourceResult {
  address: string;
  source: "fixed" | "added";
  ok: boolean;
  error?: string;
  api?: string;
  models: FoundModel[];
}

export interface CreatedProfile {
  address: string;
  model: string;
  profile_id: number;
  existing: boolean;
}

const json = (body: unknown) => ({
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify(body),
});

export const lamplighterApi = {
  tiers: () => http<TiersView>("/lamplighter/tiers"),
  saveTiers: (t: LamplighterTiers) => http<TiersView>("/lamplighter/tiers", { method: "PUT", ...json(t) }),
  modelAddresses: () => http<ModelAddresses>("/lamplighter/model-addresses"),
  saveModelAddresses: (added: string[]) =>
    http<ModelAddresses>("/lamplighter/model-addresses", { method: "PUT", ...json({ added }) }),
  findModels: () => http<{ results: ModelSourceResult[] }>("/lamplighter/find-models", { method: "POST" }),
  createProfiles: (items: { address: string; model: string }[]) =>
    http<{ profiles: CreatedProfile[] | null }>("/lamplighter/find-models/profiles", { method: "POST", ...json({ items }) }),
};
