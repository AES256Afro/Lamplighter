"use client";

// Lamplighter: Model tiers, the hosted-token cap and Find models (docs/LAMPLIGHTER-PLAN.md
// section 5, docs/LAMPLIGHTER.md). Saving the tiers writes the same agent bindings as
// System > Agents; the cap limits each task's tokens on hosted profiles; Find models
// asks a fixed list of model servers, plus the ones added here, what they serve.

import * as React from "react";

import { Layers, RefreshCw, Search } from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Checkbox } from "@/components/ui/checkbox";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import {
  type HostedTaskSpend,
  type LamplighterTiers,
  lamplighterApi,
  type ModelSourceResult,
  type TierName,
  type TiersView,
} from "@/lamplighter/api";
import { api } from "@/lib/api";
import type { LLMProfile } from "@/lib/types";

const NONE = "none";

const TIERS: { name: TierName; title: string; detail: string }[] = [
  {
    name: "frontier",
    title: "Frontier",
    detail: "Planner, goal decomposition and main agent: the hardest decisions. A hosted model such as Claude.",
  },
  {
    name: "strong",
    title: "Local, strong",
    detail:
      "Workers and the retester: the bulk of the work. The stronger local model: 9B now, about 30B later, on this computer or Big Box.",
  },
  {
    name: "fast",
    title: "Local, fast",
    detail: "The report writer. 4B to 9B. Side questions choose their own model each time they are asked.",
  },
];

function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

// The repeat limit field: empty means the server's default (repeat_limit 0).
function repeatText(limit: number): string {
  return limit > 0 ? String(limit) : "";
}

// Returns the repeat limit the field asks for, or null when the server would refuse it.
function parseRepeat(text: string): number | null {
  const t = text.trim();
  if (t === "") return 0;
  const n = Number(t);
  return Number.isInteger(n) && n >= 2 && n <= 1000 ? n : null;
}

// parseTokenCount reads a whole number of tokens, allowing 1,000,000 or 1_000_000.
// Returns null for anything else.
function parseTokenCount(text: string): number | null {
  const s = text.replace(/[\s,_]/g, "");
  if (!/^\d+$/.test(s)) return null;
  const n = Number(s);
  return Number.isSafeInteger(n) ? n : null;
}

const formatTokens = (n: number) => n.toLocaleString("en-US");

// orList writes ["a", "b", "c"] as "a, b or c".
const orList = (items: string[]) =>
  items.length < 2 ? items.join("") : `${items.slice(0, -1).join(", ")} or ${items[items.length - 1]}`;

export default function ModelTiersPage() {
  const [profiles, setProfiles] = React.useState<LLMProfile[]>([]);
  const [view, setView] = React.useState<TiersView | null>(null);
  const [draft, setDraft] = React.useState<LamplighterTiers | null>(null);
  const [repeatField, setRepeatField] = React.useState("");
  const [saving, setSaving] = React.useState(false);

  const [fixed, setFixed] = React.useState<string[]>([]);
  const [addedText, setAddedText] = React.useState("");
  const [savingAddresses, setSavingAddresses] = React.useState(false);
  const [finding, setFinding] = React.useState(false);
  const [results, setResults] = React.useState<ModelSourceResult[] | null>(null);
  const [picked, setPicked] = React.useState<Set<string>>(new Set());
  const [creating, setCreating] = React.useState(false);

  const [capSaved, setCapSaved] = React.useState<number | null>(null);
  const [capText, setCapText] = React.useState("");
  const [hostedFormats, setHostedFormats] = React.useState<string[]>([]);
  const [hostedIDs, setHostedIDs] = React.useState<number[]>([]);
  const [capTasks, setCapTasks] = React.useState<HostedTaskSpend[]>([]);
  const [addedSaved, setAddedSaved] = React.useState("");
  const [savingCap, setSavingCap] = React.useState(false);

  const loadProfiles = React.useCallback(() => {
    api
      .llmProfiles()
      .then(setProfiles)
      .catch((e) => toast.error(`Failed to load model profiles: ${errorText(e)}`));
  }, []);

  React.useEffect(() => {
    loadProfiles();
    lamplighterApi
      .tiers()
      .then((v) => {
        setView(v);
        setDraft(v.tiers);
        setRepeatField(repeatText(v.tiers.repeat_limit));
      })
      .catch((e) => toast.error(`Failed to load tiers: ${errorText(e)}`));
    lamplighterApi
      .modelAddresses()
      .then((a) => {
        setFixed(a.fixed);
        setAddedText(a.added.join("\n"));
        setAddedSaved(a.added.join("\n"));
      })
      .catch((e) => toast.error(`Failed to load model addresses: ${errorText(e)}`));
    lamplighterApi
      .hostedCap()
      .then((c) => {
        setCapSaved(c.tokens_per_task);
        setCapText(String(c.tokens_per_task));
        setHostedFormats(c.hosted_formats);
        setHostedIDs(c.hosted_profile_ids ?? []);
        setCapTasks(c.tasks ?? []);
      })
      .catch((e) => toast.error(`Failed to load the hosted-token cap: ${errorText(e)}`));
  }, [loadProfiles]);

  const profileName = (id: number | null | undefined) => {
    if (id == null) return "none";
    const p = profiles.find((x) => Number(x.id) === id);
    return p ? `${p.name} (#${id})` : `#${id}`;
  };

  function setTier(name: TierName, value: string) {
    setDraft((d) => {
      if (!d) return d;
      const next = { ...d, [name]: value === NONE ? null : Number(value) };
      // Both switches need a frontier profile; without one, Save would be refused.
      if (name === "frontier" && next.frontier == null) {
        next.fallback = false;
        next.escalate = false;
      }
      return next;
    });
  }

  function setRepeat(text: string) {
    setRepeatField(text);
    const n = parseRepeat(text);
    if (n !== null) setDraft((d) => (d ? { ...d, repeat_limit: n } : d));
  }

  const repeatInvalid = (draft?.repeat_limit ?? 0) >= 0 && parseRepeat(repeatField) === null;

  const repeatOn = (draft?.repeat_limit ?? 0) >= 0;

  async function saveTiers() {
    if (!draft) return;
    setSaving(true);
    try {
      const v = await lamplighterApi.saveTiers(draft);
      setView(v);
      setDraft(v.tiers);
      setRepeatField(repeatText(v.tiers.repeat_limit));
      toast.success("Tiers saved; agent bindings updated");
      loadProfiles();
    } catch (e) {
      toast.error(`Failed to save tiers: ${errorText(e)}`);
    } finally {
      setSaving(false);
    }
  }

  async function saveCap() {
    const n = parseTokenCount(capText);
    if (n === null) {
      toast.error("Enter a whole number of tokens, 0 or more");
      return;
    }
    setSavingCap(true);
    try {
      const c = await lamplighterApi.saveHostedCap(n);
      setCapSaved(c.tokens_per_task);
      setCapText(String(c.tokens_per_task));
      setHostedFormats(c.hosted_formats);
      setHostedIDs(c.hosted_profile_ids ?? []);
      setCapTasks(c.tasks ?? []);
      toast.success(
        c.tokens_per_task === 0
          ? "Hosted-token cap off"
          : `Hosted-token cap: ${formatTokens(c.tokens_per_task)} per task`,
      );
    } catch (e) {
      toast.error(`Failed to save the hosted-token cap: ${errorText(e)}`);
    } finally {
      setSavingCap(false);
    }
  }

  async function saveAddresses() {
    setSavingAddresses(true);
    try {
      const lines = addedText
        .split("\n")
        .map((l) => l.trim())
        .filter(Boolean);
      const a = await lamplighterApi.saveModelAddresses(lines);
      setAddedText(a.added.join("\n"));
      setAddedSaved(a.added.join("\n"));
      toast.success("Addresses saved");
    } catch (e) {
      toast.error(`Failed to save addresses: ${errorText(e)}`);
    } finally {
      setSavingAddresses(false);
    }
  }

  async function findModels() {
    setFinding(true);
    setPicked(new Set());
    try {
      const r = await lamplighterApi.findModels();
      setResults(r.results);
    } catch (e) {
      toast.error(`Find models failed: ${errorText(e)}`);
    } finally {
      setFinding(false);
    }
  }

  function togglePick(key: string, on: boolean) {
    setPicked((prev) => {
      const next = new Set(prev);
      if (on) next.add(key);
      else next.delete(key);
      return next;
    });
  }

  async function createProfiles() {
    const items = [...picked].map((k) => {
      const i = k.indexOf("\n");
      return { address: k.slice(0, i), model: k.slice(i + 1) };
    });
    if (items.length === 0) return;
    setCreating(true);
    try {
      const r = await lamplighterApi.createProfiles(items);
      const made = (r.profiles ?? []).filter((p) => !p.existing);
      toast.success(
        `${made.length} profile(s) created` +
          (made.length
            ? `: ${made.map((p) => `#${p.profile_id} ${p.context_window_k ? `${p.context_window_k}K` : "200K default"}`).join(", ")}`
            : ""),
      );
      for (const p of made) if (p.note) toast.warning(`${p.model}: ${p.note}`);
      loadProfiles();
      await findModels();
    } catch (e) {
      toast.error(`Failed to create profiles: ${errorText(e)}`);
    } finally {
      setCreating(false);
    }
  }

  const dirty = view && draft && JSON.stringify(view.tiers) !== JSON.stringify(draft);
  const agents = view?.agents ?? [];
  const capParsed = parseTokenCount(capText);
  const capDirty = capSaved !== null && capParsed !== capSaved;
  const hostedProfiles = profiles.filter((p) => hostedIDs.includes(Number(p.id)));
  const localProfiles = profiles.filter((p) => !hostedIDs.includes(Number(p.id)));
  const addressesDirty = addedText.trim() !== addedSaved.trim();
  const profileList = (ps: LLMProfile[]) =>
    ps.length === 0 ? "none" : ps.map((p) => `${p.name} (#${p.id}, ${p.format})`).join("; ");

  return (
    <div className="flex flex-1 flex-col gap-4 md:gap-6">
      <div>
        <h1 className="flex items-center gap-2 font-semibold text-xl tracking-tight">
          <Layers className="size-5" />
          Model tiers
        </h1>
        <p className="text-muted-foreground text-sm">
          Three tiers, each set to one model profile. Saving binds each tier&apos;s agents to its profile, the same
          bindings System &gt; Agents shows; a tier set to none leaves its agents to the task&apos;s chain or the active
          profile.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Tiers</CardTitle>
          <CardDescription>
            {view
              ? `Failover ${view.pool_enabled ? "on" : "off"} · bound-agent fallback ${view.pool_bind_fallback ? "on" : "off"} · active profile ${profileName(view.active_profile_id)}`
              : "Loading…"}
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-5">
          {TIERS.map((tier) => {
            const value = draft?.[tier.name];
            return (
              <div key={tier.name} className="grid gap-2 md:grid-cols-[14rem_1fr] md:items-start">
                <div>
                  <Label className="font-medium">{tier.title}</Label>
                  <p className="text-muted-foreground text-xs">{tier.detail}</p>
                </div>
                <div className="flex flex-col gap-2">
                  <Select value={value == null ? NONE : String(value)} onValueChange={(v) => setTier(tier.name, v)}>
                    <SelectTrigger className="w-full md:w-96">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value={NONE}>None: follow the task&apos;s chain or the active profile</SelectItem>
                      {profiles.map((p) => (
                        <SelectItem key={p.id} value={String(p.id)}>
                          {p.name} · {p.format} · {p.model}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <div className="flex flex-wrap gap-1.5">
                    {agents
                      .filter((a) => a.tier === tier.name)
                      .map((a) => (
                        <Badge
                          key={a.key}
                          variant={a.exists && !a.matches_tier ? "destructive" : "outline"}
                          title={
                            !a.exists
                              ? "Not created yet; save again once it exists"
                              : a.matches_tier
                                ? `Bound to ${profileName(a.bound_profile_id)}`
                                : `Bound elsewhere: ${profileName(a.bound_profile_id)}`
                          }
                        >
                          {a.name || a.key}
                          {!a.exists
                            ? " · not created yet"
                            : a.matches_tier
                              ? ""
                              : ` · bound to ${profileName(a.bound_profile_id)}`}
                        </Badge>
                      ))}
                  </div>
                </div>
              </div>
            );
          })}

          <div className="grid gap-4 border-t pt-4 md:grid-cols-2">
            <div className="flex items-start gap-3">
              <Switch
                id="tier-fallback"
                checked={!!draft?.fallback}
                disabled={!draft?.frontier}
                onCheckedChange={(v) => setDraft((d) => (d ? { ...d, fallback: v } : d))}
              />
              <Label htmlFor="tier-fallback" className="flex flex-col items-start gap-1 font-normal">
                <span className="font-medium">Fall back to the frontier tier</span>
                <span className="text-muted-foreground text-xs">
                  When a local tier&apos;s server fails, its calls go to the frontier profile first. Turns on failover
                  and its bound-agent fallback, and makes the frontier profile the active one, which agents outside the
                  tiers also use. Failover can then reach any profile not excluded from it, local or hosted, when the
                  frontier fails too. Turning this off puts back the failover settings and active profile it found.
                </span>
              </Label>
            </div>
            <div className="flex items-start gap-3">
              <Switch
                id="tier-escalate"
                checked={!!draft?.escalate}
                disabled={!draft?.frontier}
                onCheckedChange={(v) => setDraft((d) => (d ? { ...d, escalate: v } : d))}
              />
              <Label htmlFor="tier-escalate" className="flex flex-col items-start gap-1 font-normal">
                <span className="font-medium">Escalate empty local steps</span>
                <span className="text-muted-foreground text-xs">
                  A worker step on a local tier that writes back nothing (no fact, asset or finding) runs once more on
                  the frontier profile, continuing its conversation. The step&apos;s activity records why.
                </span>
              </Label>
            </div>
            <div className="flex items-start gap-3">
              <Switch
                id="tier-repeat"
                checked={repeatOn}
                onCheckedChange={(v) =>
                  setDraft((d) => (d ? { ...d, repeat_limit: v ? (parseRepeat(repeatField) ?? 0) : -1 } : d))
                }
              />
              <div className="flex flex-col gap-2">
                <Label htmlFor="tier-repeat" className="flex flex-col items-start gap-1 font-normal">
                  <span className="font-medium">Stop workers that repeat one call</span>
                  <span className="text-muted-foreground text-xs">
                    A worker run may make the same call (same tool, same input) this many times in a row. The next one
                    is refused with a reminder; the next refusal in that run ends it, so escalation can take the step.
                    Waiting calls (sleep, TaskOutput, TaskList) are not counted.
                  </span>
                </Label>
                {repeatOn && (
                  <div className="flex items-center gap-2">
                    <Input
                      id="tier-repeat-limit"
                      type="number"
                      min={2}
                      max={1000}
                      aria-invalid={repeatInvalid}
                      className="w-24"
                      value={repeatField}
                      placeholder={view ? String(view.repeat_limit_default) : ""}
                      onChange={(e) => setRepeat(e.target.value)}
                    />
                    <Label htmlFor="tier-repeat-limit" className="font-normal text-muted-foreground text-xs">
                      {repeatInvalid
                        ? "Enter a whole number from 2 to 1000, or leave it empty for the default"
                        : `calls in a row; empty is the default, ${view?.repeat_limit_default ?? ""}`}
                    </Label>
                  </div>
                )}
              </div>
            </div>
          </div>

          <div>
            <Button onClick={saveTiers} disabled={!draft || saving || !dirty || repeatInvalid}>
              {saving ? "Saving…" : "Save tiers"}
            </Button>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Hosted-token cap</CardTitle>
          <CardDescription>
            Hosted tokens per task: input plus output tokens of the calls served by profiles in the{" "}
            {orList(hostedFormats) || "hosted"} format. Profiles in the ollama format, and any profile whose address is
            this machine, a private network or a tailnet, are local and not counted.{" "}
            {capSaved === 0 ? "Off." : capSaved ? `Now ${formatTokens(capSaved)} per task.` : ""}
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <div className="grid gap-2 md:grid-cols-[14rem_1fr] md:items-start">
            <div>
              <Label htmlFor="hosted-cap" className="font-medium">
                Hosted tokens per task
              </Label>
              <p className="text-muted-foreground text-xs">0 turns the cap off.</p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <Input
                id="hosted-cap"
                className="w-full font-mono md:w-48"
                inputMode="numeric"
                placeholder="1000000"
                value={capText}
                aria-invalid={capText !== "" && capParsed === null}
                onChange={(e) => setCapText(e.target.value)}
              />
              <Button onClick={saveCap} disabled={savingCap || !capDirty || capParsed === null}>
                {savingCap ? "Saving…" : "Save cap"}
              </Button>
              {capParsed !== null && capParsed > 0 && (
                <span className="text-muted-foreground text-xs">{formatTokens(capParsed)} tokens</span>
              )}
            </div>
          </div>
          <div className="grid gap-1 text-xs">
            <p>
              <span className="font-medium">Counted:</span>{" "}
              <span className="text-muted-foreground">{profileList(hostedProfiles)}</span>
            </p>
            <p>
              <span className="font-medium">Not counted:</span>{" "}
              <span className="text-muted-foreground">{profileList(localProfiles)}</span>
            </p>
          </div>
          <p className="text-muted-foreground text-xs">
            When a task reaches the cap, its calls to hosted profiles are refused, escalation included, and its activity
            records why. A failover chain skips its hosted profiles and tries its local ones. Calls to local profiles
            continue, so queued local worker steps still run; a planner whose only profile is hosted stops planning. The
            cap is checked before each call, so the call that crosses it is completed. Raising the cap lets the
            task&apos;s next call through. ARTEX_TASK_BUDGET_TOKENS is separate and counts every token, local ones too.
            Reaching the cap also sends a message to every enabled notification channel.
          </p>
          {capTasks.length > 0 && (
            <div className="overflow-x-auto">
              <table className="w-full text-xs">
                <caption className="pb-1 text-left font-medium">Hosted tokens by task (newest first)</caption>
                <thead>
                  <tr className="text-left text-muted-foreground">
                    <th className="py-1 pr-3 font-normal">Task</th>
                    <th className="py-1 pr-3 font-normal">Status</th>
                    <th className="py-1 pr-3 text-right font-normal">Hosted tokens</th>
                    <th className="py-1 pr-3 text-right font-normal">Of the cap</th>
                    <th className="py-1 text-right font-normal">Calls</th>
                  </tr>
                </thead>
                <tbody>
                  {capTasks.map((s) => (
                    <tr key={s.task_id} className="border-t">
                      <td className="py-1 pr-3">
                        <a className="underline" href={`/function/tasks/detail?id=${encodeURIComponent(s.task_id)}`}>
                          #{s.task_id} {s.name}
                        </a>
                      </td>
                      <td className="py-1 pr-3">{s.status || "archived"}</td>
                      <td className="py-1 pr-3 text-right font-mono tabular-nums">{formatTokens(s.tokens)}</td>
                      <td className="py-1 pr-3 text-right font-mono tabular-nums">
                        {capSaved ? `${Math.round((s.tokens / capSaved) * 100)}%` : "—"}
                      </td>
                      <td className="py-1 text-right font-mono tabular-nums">{formatTokens(s.calls)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Find models</CardTitle>
          <CardDescription>
            Asks these servers what they serve, and nothing else: it never sweeps a network. A private address you add
            must also be listed in ARTEX_LLM_PRIVATE_ENDPOINTS in .env.
          </CardDescription>
        </CardHeader>
        <CardContent className="flex flex-col gap-4">
          <div className="grid gap-4 md:grid-cols-2">
            <div className="flex flex-col gap-1.5">
              <Label>Always checked</Label>
              <ul className="font-mono text-muted-foreground text-xs leading-6">
                {fixed.map((a) => (
                  <li key={a}>{a}</li>
                ))}
              </ul>
              <p className="text-muted-foreground text-xs">
                LM Studio (1234) and Ollama (11434) on this computer, and on host.docker.internal: the computer running
                Docker, or Big Box under BoxPilot.
              </p>
            </div>
            <div className="flex flex-col gap-1.5">
              <Label htmlFor="model-addresses">Other servers, one per line</Label>
              <Textarea
                id="model-addresses"
                className="font-mono text-xs"
                rows={4}
                placeholder={"http://192.168.1.20:8000\nhttp://bigbox.tailnet:11434"}
                value={addedText}
                onChange={(e) => setAddedText(e.target.value)}
              />
              <div>
                <Button variant="outline" size="sm" onClick={saveAddresses} disabled={savingAddresses}>
                  {savingAddresses ? "Saving…" : "Save addresses"}
                </Button>
              </div>
            </div>
          </div>

          <div className="flex gap-2">
            <Button
              onClick={findModels}
              disabled={finding || addressesDirty}
              title={addressesDirty ? "Save the addresses first: Find models asks the saved list" : undefined}
            >
              {finding ? <RefreshCw className="size-4 animate-spin" /> : <Search className="size-4" />}
              {finding ? "Asking…" : "Find models"}
            </Button>
            <Button variant="outline" onClick={createProfiles} disabled={creating || picked.size === 0}>
              {creating ? "Creating…" : `Create ${picked.size || ""} profile${picked.size === 1 ? "" : "s"}`}
            </Button>
          </div>

          {results && (
            <div className="flex flex-col gap-3">
              {results.map((r) => (
                <div key={r.address} className="rounded-md border p-3">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-mono text-sm">{r.address}</span>
                    <Badge variant="outline">{r.source}</Badge>
                    {r.ok ? (
                      <Badge variant="secondary">
                        {r.models.length} model{r.models.length === 1 ? "" : "s"} · {r.api}
                      </Badge>
                    ) : (
                      <span className="text-muted-foreground text-xs">{r.error}</span>
                    )}
                  </div>
                  {r.ok && r.models.length > 0 && (
                    <ul className="mt-2 flex flex-col gap-1">
                      {r.models.map((m) => {
                        const key = `${r.address}\n${m.id}`;
                        return (
                          <li key={key} className="flex flex-col gap-0.5 text-sm">
                            <div className="flex flex-wrap items-center gap-2">
                              {m.profile_id != null ? (
                                <Badge variant="outline">profile #{m.profile_id}</Badge>
                              ) : (
                                <Checkbox
                                  aria-label={`Create a profile for ${m.id}`}
                                  checked={picked.has(key)}
                                  onCheckedChange={(v) => togglePick(key, v === true)}
                                />
                              )}
                              <span className="font-mono text-xs">{m.id}</span>
                              {m.state === "loaded" && m.loaded_context ? (
                                <span className="text-muted-foreground text-xs">
                                  loaded with {m.loaded_context.toLocaleString("en-US")} tokens ({m.context_window_k}K)
                                </span>
                              ) : m.state ? (
                                <span className="text-muted-foreground text-xs">not loaded</span>
                              ) : null}
                            </div>
                            {m.note && <p className="pl-6 text-amber-700 text-xs dark:text-amber-400">{m.note}</p>}
                          </li>
                        );
                      })}
                    </ul>
                  )}
                </div>
              ))}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
