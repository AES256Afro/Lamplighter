"use client";

// Lamplighter: issues the browser extension its own token, one that can only send
// captured traffic (server/lamplighter_sessions.go).
import * as React from "react";

import { toast } from "sonner";

import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

import { extensionToken } from "./sessions";

export function ExtensionTokenDialog({
  open,
  onOpenChange,
}: {
  readonly open: boolean;
  readonly onOpenChange: (open: boolean) => void;
}) {
  const [token, setToken] = React.useState("");
  const [expires, setExpires] = React.useState("");
  const [busy, setBusy] = React.useState(false);

  React.useEffect(() => {
    if (!open) {
      setToken("");
      setExpires("");
    }
  }, [open]);

  async function issue() {
    setBusy(true);
    try {
      const out = await extensionToken();
      setToken(out.token);
      setExpires(new Date(out.expires_at).toLocaleString());
    } catch (e) {
      toast.error(e instanceof Error ? e.message : "The token could not be issued");
    } finally {
      setBusy(false);
    }
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(token);
      toast.success("Token copied");
    } catch {
      toast.error("Copy failed: select the token and copy it");
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>Extension token</DialogTitle>
          <DialogDescription>
            A token for the Lamplighter Traffic Capture extension. It can only send captured traffic, and it lasts 30
            days. Paste it into the extension's Token field. Sign out everywhere ends it.
          </DialogDescription>
        </DialogHeader>
        {token ? (
          <div className="grid gap-2">
            <Label htmlFor="ll-extension-token">Token (expires {expires})</Label>
            <Input id="ll-extension-token" readOnly value={token} onFocus={(e) => e.currentTarget.select()} />
          </div>
        ) : null}
        <DialogFooter>
          {token ? (
            <Button type="button" onClick={copy}>
              Copy token
            </Button>
          ) : (
            <Button type="button" onClick={issue} disabled={busy}>
              {busy ? "Issuing…" : "Issue a token"}
            </Button>
          )}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
