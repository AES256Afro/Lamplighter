// Lamplighter's API calls: model tiers, Find models and the hosted-token cap (server/lamplighter_*.go).
// Uses ARTEX's authenticated fetch helper, so errors and sign-in behave the same.
import { http } from "@/lib/api";

export type TierName = "frontier" | "strong" | "fast";

export interface LamplighterTiers {
  frontier: number | null;
  strong: number | null;
  fast: number | null;
  fallback: boolean;
  escalate: boolean;
  // Identical tool calls in a row a worker run may make (server/lamplighter_repeat.go).
  // 0 = the default (repeat_limit_default); -1 = the repeat guard is off.
  repeat_limit: number;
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
  repeat_limit_default: number;
}

export interface ModelAddresses {
  fixed: string[];
  added: string[];
}

export interface FoundModel {
  id: string;
  profile_id: number | null;
  // From LM Studio's /api/v0/models; absent for servers that do not answer it.
  state?: "loaded" | "not-loaded" | string;
  loaded_context?: number; // tokens the model is loaded with
  max_context?: number;
  context_window_k?: number; // what a profile should say: loaded_context / 1024
  profile_context_window_k?: number; // the existing profile's setting; 0 = ARTEX's 200K default
  note?: string;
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
  context_window_k: number; // from the context LM Studio loaded the model with; 0 = not known
  note?: string;
}

// Hosted-token cap (server/lamplighter_hostedcap.go): tokens per task, 0 = off.
export interface HostedCap {
  tokens_per_task: number;
  hosted_formats: string[];
  // Profiles counted now: a hosted format at an address off this machine and off private networks.
  hosted_profile_ids: number[];
  // Tasks with hosted tokens, newest first.
  tasks: HostedTaskSpend[];
}

export interface HostedTaskSpend {
  task_id: string;
  name: string;
  status: string;
  tokens: number;
  calls: number;
  last: string;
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
    http<{ profiles: CreatedProfile[] | null }>("/lamplighter/find-models/profiles", {
      method: "POST",
      ...json({ items }),
    }),
  hostedCap: () => http<HostedCap>("/lamplighter/hosted-cap"),
  saveHostedCap: (tokensPerTask: number) =>
    http<HostedCap>("/lamplighter/hosted-cap", { method: "PUT", ...json({ tokens_per_task: tokensPerTask }) }),
};
