// Lamplighter: console sessions (server/lamplighter_sessions.go).

import { http } from "@/lib/api";
import { auth } from "@/lib/auth";

// Ends this session on the server, then clears the browser's copy. A server that
// cannot be reached still leaves the browser signed out.
export async function signOut(): Promise<void> {
  const token = auth.getToken();
  if (token) {
    try {
      await fetch("/api/auth/logout", { method: "POST", headers: { Authorization: `Bearer ${token}` } });
    } catch {
      // The browser copy is cleared below either way.
    }
  }
  auth.clearToken();
}

// Ends every session, the browser extension's included. The caller signs in again.
export async function signOutEverywhere(): Promise<void> {
  await http<void>("/lamplighter/sessions/revoke-all", { method: "POST" });
  auth.clearToken();
}

// A 30-day token for the browser extension that can only send captured traffic.
export function extensionToken(): Promise<{ token: string; expires_at: string }> {
  return http("/lamplighter/extension-token", { method: "POST" });
}
