// Notifier kinds Lamplighter leaves off the System → Notifications picker.
//
// The server still registers them (its tests use all three), so this only filters what the
// page offers for a new channel. A channel of one of these kinds that already exists keeps
// its label and can still be edited or deleted. See docs/LAMPLIGHTER.md.
export const HIDDEN_NOTIFY_KINDS: ReadonlySet<string> = new Set(["dingtalk", "feishu", "wecom"]);

// The kind a new channel starts as when the server's list is not loaded yet.
export const DEFAULT_NOTIFY_KIND = "webhook";

export function shownNotifyKinds<T extends { kind: string }>(kinds: readonly T[]): T[] {
  return kinds.filter((k) => !HIDDEN_NOTIFY_KINDS.has(k.kind));
}
