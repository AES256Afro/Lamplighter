package llmrec

import "context"

// Lamplighter: which profiles served a run (server/lamplighter_escalate.go).
//
// Escalation reruns an empty local worker step on the frontier profile. With
// fallback on, the failover pool may already have sent that step's calls to
// the frontier, and escalating it then pays for the same step twice. The
// engine attaches a note function to the run's context; every call this
// recorder logs reports its profile's name to it.

type servedNoteKey struct{}

// WithServedNote returns ctx with note attached. note is called once per
// recorded call with the name of the profile that served it.
func WithServedNote(ctx context.Context, note func(profile string)) context.Context {
	if note == nil {
		return ctx
	}
	return context.WithValue(ctx, servedNoteKey{}, note)
}

func lamplighterNoteServed(ctx context.Context, profile string) {
	if profile == "" {
		return
	}
	if note, _ := ctx.Value(servedNoteKey{}).(func(string)); note != nil {
		note(profile)
	}
}

// ServedNoteKeyForTest returns the context key, for tests in other packages.
func ServedNoteKeyForTest() any { return servedNoteKey{} }
