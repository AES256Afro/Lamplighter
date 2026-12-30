"use client";

// Lamplighter: the Porchlight tab on Asset sync (docs/LAMPLIGHTER-PLAN.md section 7,
// docs/LAMPLIGHTER.md "Porchlight scope import"). The owner exports a scope file from
// Porchlight and imports it here into a company they pick or create. The server
// (server/lamplighter_porchlight.go) refuses the whole file if any of it is wrong.

import * as React from "react";

import { AlertTriangleIcon, RefreshCwIcon, UploadIcon } from "lucide-react";
import { toast } from "sonner";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import {
  lamplighterApi,
  PORCHLIGHT_MAX_BYTES,
  type PorchlightDomain,
  type PorchlightImportResponse,
} from "@/lamplighter/api";
import { api } from "@/lib/api";
import type { Company } from "@/lib/types";

const NEW_COMPANY = "new";

function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

// The date part of an ISO 8601 time, as the file and the server write it.
function day(iso: string): string {
  return iso ? iso.slice(0, 10) : "—";
}

function count(n: number, noun: string): string {
  return `${n} ${noun}${n === 1 ? "" : "s"}`;
}

function daysAgo(n: number): string {
  if (n === 0) return "today";
  return n === 1 ? "1 day ago" : `${n} days ago`;
}

export function PorchlightPanel() {
  const [companies, setCompanies] = React.useState<Company[]>([]);
  const [domains, setDomains] = React.useState<PorchlightDomain[]>([]);
  const [staleAfter, setStaleAfter] = React.useState(30);
  const [loading, setLoading] = React.useState(true);

  const load = React.useCallback(() => {
    setLoading(true);
    Promise.all([api.companies(), lamplighterApi.porchlightDomains()])
      .then(([cs, ds]) => {
        setCompanies(cs);
        setDomains(ds.domains ?? []);
        setStaleAfter(ds.stale_after_days);
      })
      .catch((e) => toast.error(`Could not load companies and imported domains: ${errorText(e)}`))
      .finally(() => setLoading(false));
  }, []);

  React.useEffect(() => {
    load();
  }, [load]);

  return (
    <div className="space-y-4">
      <ImportCard companies={companies} onImported={load} />
      <DomainsCard domains={domains} staleAfter={staleAfter} loading={loading} onRefresh={load} />
    </div>
  );
}

function ImportCard({ companies, onImported }: { companies: Company[]; onImported: () => void }) {
  const [company, setCompany] = React.useState<string>(NEW_COMPANY);
  const [newName, setNewName] = React.useState("");
  const [file, setFile] = React.useState<File | null>(null);
  const [busy, setBusy] = React.useState(false);
  const [error, setError] = React.useState("");
  const [result, setResult] = React.useState<PorchlightImportResponse | null>(null);
  const fileInput = React.useRef<HTMLInputElement>(null);

  const tooLarge = !!file && file.size > PORCHLIGHT_MAX_BYTES;
  let target: { id: number } | { name: string } | null = { id: Number(company) };
  if (company === NEW_COMPANY) target = newName.trim() ? { name: newName.trim() } : null;

  const run = async () => {
    if (!file || !target || tooLarge) return;
    setBusy(true);
    setError("");
    setResult(null);
    try {
      const r = await lamplighterApi.porchlightImport(target, file);
      setResult(r);
      toast.success(
        `Imported ${count(r.result.domains, "domain")} and ${count(r.result.hosts, "host")} into ${r.result.company_name}`,
      );
      setFile(null);
      if (fileInput.current) fileInput.current.value = "";
      onImported();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">Import a Porchlight scope file</CardTitle>
        <CardDescription>
          Porchlight exports the domains whose ownership its DNS TXT record proved, with the host names its monitor last
          saw. Each domain becomes a root domain and each host a subdomain in the company you pick: names only, never an
          address. A task created on that company has them as its scope. Importing again adds and updates; it never
          deletes. A file with any wrong part is refused whole.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="grid gap-3 md:grid-cols-2">
          <div className="space-y-1.5">
            <Label>Company</Label>
            <Select value={company} onValueChange={setCompany}>
              <SelectTrigger className="w-full">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={NEW_COMPANY}>New company…</SelectItem>
                {companies.map((c) => (
                  <SelectItem key={c.id} value={String(c.id)}>
                    {c.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          {company === NEW_COMPANY && (
            <div className="space-y-1.5">
              <Label htmlFor="porchlight-company">New company's name</Label>
              <Input
                id="porchlight-company"
                value={newName}
                placeholder="An existing name is used as it is"
                onChange={(e) => setNewName(e.target.value)}
              />
            </div>
          )}
        </div>
        <div className="space-y-1.5">
          <Label htmlFor="porchlight-file">Scope file (porchlight-scope-YYYY-MM-DD.json, at most 1 MiB)</Label>
          <Input
            id="porchlight-file"
            ref={fileInput}
            type="file"
            accept=".json,application/json"
            onChange={(e) => {
              setFile(e.target.files?.[0] ?? null);
              setError("");
              setResult(null);
            }}
          />
          {file && (
            <p className={tooLarge ? "text-destructive text-xs" : "text-muted-foreground text-xs"}>
              {file.name}: {file.size.toLocaleString("en-US")} bytes
              {tooLarge && " — larger than 1 MiB (1,048,576 bytes); Lamplighter refuses it"}
            </p>
          )}
        </div>
        <Button onClick={run} disabled={busy || !file || !target || tooLarge}>
          <UploadIcon className={busy ? "size-4 animate-pulse" : "size-4"} /> Import
        </Button>
        {error && <p className="whitespace-pre-wrap text-destructive text-sm">{error}</p>}
        {result && <ImportResult r={result} />}
      </CardContent>
    </Card>
  );
}

function ImportResult({ r }: { r: PorchlightImportResponse }) {
  const x = r.result;
  return (
    <div className="space-y-2 rounded-md border bg-muted/40 p-3 text-sm">
      <p>
        {x.company_created ? "Created" : "Imported into"} <b>{x.company_name}</b> from a file exported{" "}
        {r.exported_at.replace("T", " ").replace("Z", " UTC")}.
      </p>
      <div className="flex flex-wrap gap-2">
        <Badge variant="secondary">Domains: {x.domains}</Badge>
        <Badge variant="secondary">Hosts: {x.hosts}</Badge>
        <Badge variant="secondary">Scope rules added: {x.scope_added}</Badge>
        <Badge variant="secondary">Scope rules already there: {x.scope_existing}</Badge>
        <Badge variant="secondary">Root domains: {x.root_domains}</Badge>
        <Badge variant="secondary">Subdomains: {x.subdomains}</Badge>
      </div>
      {x.kept.length > 0 && (
        <div className="text-amber-600 dark:text-amber-500">
          <p>These stay with the company that holds them by an explicit link, so they are not in this scope:</p>
          <ul className="list-inside list-disc">
            {x.kept.map((k) => (
              <li key={`${k.type}:${k.name}`}>
                {k.name} ({k.type.replace("_", " ")}): {k.company_name}
              </li>
            ))}
          </ul>
        </div>
      )}
      {r.stale.length > 0 && (
        <div className="text-amber-600 dark:text-amber-500">
          <p>Ownership was verified more than 30 days ago for:</p>
          <ul className="list-inside list-disc">
            {r.stale.map((d) => (
              <li key={d.domain}>
                {d.domain}: verified {day(d.verified_at)}, {daysAgo(d.days_since_verified)}
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}

function DomainsCard({
  domains,
  staleAfter,
  loading,
  onRefresh,
}: {
  domains: PorchlightDomain[];
  staleAfter: number;
  loading: boolean;
  onRefresh: () => void;
}) {
  const stale = domains.filter((d) => d.stale).length;
  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <div>
          <CardTitle className="text-base">Imported from Porchlight</CardTitle>
          <CardDescription>
            When each domain's ownership was last verified, as of its last import. Verify again in Porchlight and import
            a new file when a date is more than {staleAfter} days old.
          </CardDescription>
        </div>
        <Button variant="ghost" size="sm" onClick={onRefresh} disabled={loading}>
          <RefreshCwIcon className={loading ? "size-4 animate-spin" : "size-4"} /> Refresh
        </Button>
      </CardHeader>
      <CardContent className="space-y-2">
        {stale > 0 && (
          <p className="flex items-center gap-1.5 text-amber-600 text-sm dark:text-amber-500">
            <AlertTriangleIcon className="size-4" />
            {stale === 1 ? "1 domain was" : `${stale} domains were`} verified more than {staleAfter} days ago.
          </p>
        )}
        <div className="rounded-md border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Domain</TableHead>
                <TableHead>Company</TableHead>
                <TableHead>Ownership verified</TableHead>
                <TableHead className="text-right">Hosts in last file</TableHead>
                <TableHead>Imported</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {domains.length === 0 ? (
                <TableRow>
                  <TableCell colSpan={5} className="py-8 text-center text-muted-foreground text-sm">
                    {loading ? "Loading…" : "Nothing imported yet"}
                  </TableCell>
                </TableRow>
              ) : (
                domains.map((d) => (
                  <TableRow key={d.asset_id}>
                    <TableCell className="font-medium">{d.domain}</TableCell>
                    <TableCell>{d.company_name || "—"}</TableCell>
                    <TableCell>
                      {day(d.verified_at)}{" "}
                      <span className="text-muted-foreground text-xs">({daysAgo(d.days_since_verified)})</span>
                      {d.stale && (
                        <Badge variant="outline" className="ml-2 border-amber-500 text-amber-600 dark:text-amber-500">
                          more than {staleAfter} days old
                        </Badge>
                      )}
                    </TableCell>
                    <TableCell className="text-right">{d.hosts}</TableCell>
                    <TableCell className="text-muted-foreground text-xs">{day(d.imported_at)}</TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </div>
      </CardContent>
    </Card>
  );
}
