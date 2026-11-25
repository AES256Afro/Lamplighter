package server

// Lamplighter: the repeat guard.
//
// A local model can make the same tool call over and over. On 2026-11-22 a
// Qwen 3.5 9B worker sent one curl command 99 times in a row, and another run
// repeated one record_coverage call 6 times. ARTEX stopped the first only at
// the worker's run limit (run_seconds, 1200): its own hooks (steerHooks) rerun
// idle turns, which have no tool call, and count nothing else.
//
// The guard counts, within one worker run, identical calls in a row: the same
// tool with the same input, compared as JSON with its keys sorted. The limit
// is a tiers setting (repeat_limit; 0 means the default, 8; -1 turns the guard
// off). The first call in a run that would make a streak longer than the
// limit is refused with a reminder. The second such call, in the same streak
// or a later one, ends the run. A run ended this way that wrote nothing back
// on a local tier is escalated to the frontier tier like any other empty local
// step (lamplighter_escalate.go).
//
// Waiting calls (sleep, TaskOutput, TaskList) are not counted: a worker polls
// a background command with them on purpose. They neither extend nor break a
// streak.
//
// One hook connects it to ARTEX's code: engine.go runIntent puts the guard
// between steerHooks and the task guard's hooks, and runs each Execute under
// repeat.run(workCtx). That child context is the only one the guard cancels,
// so ARTEX does not read the end of the run as a pause or a planner kill, and
// escalation still applies. A run the guard ends that is not escalated settles
// as ARTEX settles a run that ended with an error: blocked.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/llmrec"
	"github.com/Autumn-27/norma/harness"
	"github.com/Autumn-27/norma/llm"
)

const (
	// defaultRepeatLimit is the identical calls in a row a worker run may make
	// when the tiers setting leaves repeat_limit at 0.
	defaultRepeatLimit = 8
	// maxRepeatLimit is the largest repeat_limit a save accepts.
	maxRepeatLimit = 1000
)

// repeatWaitTools are the calls a worker repeats on purpose while a background
// command runs (norma's tool names).
var repeatWaitTools = map[string]bool{"sleep": true, "TaskOutput": true, "TaskList": true}

// repeatAbortCode names the guard's cancellation in a run's activity trace.
const repeatAbortCode = "lamplighter_repeat"

// lamplighterRepeat is one worker step's repeat guard. It wraps the task
// guard's hook runner, so every tool call the model makes passes through it
// unless the planner's steering or the run budget refused the call first.
type lamplighterRepeat struct {
	inner harness.HookRunner
	limit int    // identical calls in a row a run may make; 0 = guard off
	label string // "worker-1 · #42", for the log
	emit  func(db.Activity)

	mu       sync.Mutex
	cancel   context.CancelCauseFunc // ends the current run; nil before run() or with the guard off
	last     [sha256.Size]byte       // the last counted call
	streak   int                     // identical calls in a row, ending with last
	reminded bool                    // this run has had the reminder
	ended    bool                    // the guard ended this run
	served   map[string]bool         // profiles that served this run's calls (llmrec.WithServedNote)
}

// lamplighterRepeatGuard builds the guard for one worker step, with the limit
// from the tiers setting.
func (e *Engine) lamplighterRepeatGuard(inner harness.HookRunner, label string, emit func(db.Activity)) *lamplighterRepeat {
	limit := defaultRepeatLimit
	if e != nil && e.m != nil && e.m.pg != nil {
		if t, err := loadLamplighterTiers(e.m.pg); err != nil {
			log.Printf("[lamplighter] work %s: cannot read the repeat limit, using %d: %v", label, limit, err)
		} else {
			limit = t.repeatLimit()
		}
	}
	return &lamplighterRepeat{inner: inner, limit: limit, label: label, emit: emit}
}

// run starts one run of the step (the first, a model_error rerun or the
// escalated one): it clears the count and returns the context to run under.
func (g *lamplighterRepeat) run(ctx context.Context) context.Context {
	if g == nil {
		return ctx
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.last, g.streak, g.reminded, g.ended = [sha256.Size]byte{}, 0, false, false
	g.served = map[string]bool{}
	ctx = llmrec.WithServedNote(ctx, g.noteServed)
	if g.limit <= 0 {
		g.cancel = nil
		return ctx
	}
	// The parent, workCtx, is cancelled when the step ends (detachWork), which
	// releases this child too.
	ctx, g.cancel = context.WithCancelCause(ctx)
	return ctx
}

// endedRun reports whether the guard ended the current run.
func (g *lamplighterRepeat) endedRun() bool {
	if g == nil {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.ended
}

func (g *lamplighterRepeat) PreToolUse(ctx context.Context, name string, input []byte) (bool, string, []byte) {
	if g.limit > 0 && !repeatWaitTools[name] {
		if refuse, msg := g.count(name, input); refuse {
			return true, msg, nil
		}
	}
	if g.inner != nil {
		return g.inner.PreToolUse(ctx, name, input)
	}
	return false, "", nil
}

func (g *lamplighterRepeat) PostToolUse(ctx context.Context, name string, input, result []byte, isErr bool) {
	if g.inner != nil {
		g.inner.PostToolUse(ctx, name, input, result, isErr)
	}
}

func (g *lamplighterRepeat) Stop(ctx context.Context, messages []llm.Message) (bool, []string, string) {
	if g.inner != nil {
		return g.inner.Stop(ctx, messages)
	}
	return false, nil, ""
}

// count adds one call to the streak and says whether to refuse it, with the
// text the model gets in place of the call's result.
func (g *lamplighterRepeat) count(name string, input []byte) (bool, string) {
	key := repeatKey(name, input)
	g.mu.Lock()
	if g.ended {
		// Calls the model sent in the same turn as the one that ended the run.
		g.mu.Unlock()
		return true, repeatEndedText(g.limit)
	}
	if key == g.last {
		g.streak++
	} else {
		g.last, g.streak = key, 1
	}
	streak := g.streak
	if streak <= g.limit {
		g.mu.Unlock()
		return false, ""
	}
	end := g.reminded && g.cancel != nil
	g.reminded = true
	cancel := g.cancel
	if end {
		g.ended = true
	}
	g.mu.Unlock()

	call := repeatShow(name, input)
	if !end {
		g.note("refused", name, streak, fmt.Sprintf(
			"Lamplighter: the worker made the same call %d times in a row (%s); call %d was refused with a reminder.",
			g.limit, call, streak))
		return true, repeatReminderText(g.limit)
	}
	// The note goes first: once the run's context is cancelled, the harness ends
	// the run without waiting for this call to return, so a note written after
	// the cancel could land after the step has settled, or not at all.
	g.note("ended", name, streak, fmt.Sprintf(
		"Lamplighter: ended the run: after the reminder, the worker made one call more than %d times in a row again (%s, call %d in a row).",
		g.limit, call, streak))
	cancel(agent.Causef(repeatAbortCode, "Lamplighter's repeat guard ended this run",
		"Lamplighter's repeat guard ended this run: after a reminder, the worker again made one tool call more than %d times in a row (%s). If the step wrote nothing back on a local tier, it is escalated to the frontier tier.",
		g.limit, call))
	return true, repeatEndedText(g.limit)
}

// note logs one of the guard's actions and records it in the step's activity.
func (g *lamplighterRepeat) note(action, tool string, streak int, summary string) {
	log.Printf("[lamplighter] work %s: %s", g.label, summary)
	if g.emit == nil {
		return
	}
	meta, _ := json.Marshal(map[string]any{
		"lamplighter": "repeat_guard",
		"action":      action,
		"tool":        tool,
		"limit":       g.limit,
		"streak":      streak,
	})
	g.emit(db.Activity{Kind: "text", Summary: summary, Detail: summary, Metadata: meta})
}

// repeatReminderText replaces the result of the first refused call. Text for
// the model.
func repeatReminderText(limit int) string {
	return fmt.Sprintf("[Repeat guard] You have made this exact call %d times in a row, so this one was not run. "+
		"Running it again will not tell you anything new. Do something different: change the command or its input, "+
		"take another approach, or write back what you found (record_fact, insert_assets, report_finding) and end with "+
		"a one-sentence summary. If a call is refused like this again, the run ends.", limit)
}

// repeatEndedText replaces the result of the call that ended the run.
func repeatEndedText(limit int) string {
	return fmt.Sprintf("[Repeat guard] This run was ended: after the reminder, a call was repeated more than %d times in a row again.", limit)
}

// repeatKey identifies a call: the tool's name and its input as canonical
// JSON (keys sorted, no spaces). Input that is not JSON is compared as sent.
func repeatKey(name string, input []byte) [sha256.Size]byte {
	h := sha256.New()
	h.Write([]byte(name))
	h.Write([]byte{0})
	h.Write(canonicalJSON(input))
	var k [sha256.Size]byte
	copy(k[:], h.Sum(nil))
	return k
}

func canonicalJSON(input []byte) []byte {
	dec := json.NewDecoder(bytes.NewReader(input))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil || dec.More() {
		return bytes.TrimSpace(input)
	}
	out, err := json.Marshal(v)
	if err != nil {
		return bytes.TrimSpace(input)
	}
	return out
}

// repeatShow is the call as the notes show it: the tool's name and the first
// line of its input, at most 160 characters.
func repeatShow(name string, input []byte) string {
	s := strings.TrimSpace(string(input))
	if before, _, found := strings.Cut(s, "\n"); found {
		s = before
	}
	if utf8.RuneCountInString(s) > 160 {
		s = string([]rune(s)[:160]) + "…"
	}
	return name + " " + s
}

// noteServed records that a profile served one of this run's calls.
func (g *lamplighterRepeat) noteServed(profile string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.served != nil {
		g.served[profile] = true
	}
}

// servedProfiles lists the profiles that served the current run's calls.
func (g *lamplighterRepeat) servedProfiles() []string {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]string, 0, len(g.served))
	for p := range g.served {
		out = append(out, p)
	}
	return out
}
