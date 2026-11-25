package server

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/llmrec"
	"github.com/Autumn-27/norma/harness"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
)

// Lamplighter: tests of the repeat guard (lamplighter_repeat.go). The last
// two run a real worker step and need PostgreSQL (ARTEX_PG_DSN).

const repeatCurl = `{"command":"curl -s \"http://juice-shop:3000/rest/web3\" 2>&1 | head -5"}`

// newTestRepeat returns a guard with limit whose notes are collected, and the
// context of its first run.
func newTestRepeat(inner harness.HookRunner, limit int) (*lamplighterRepeat, context.Context, *[]db.Activity) {
	notes := &[]db.Activity{}
	g := &lamplighterRepeat{inner: inner, limit: limit, label: "work#1 · #1",
		emit: func(a db.Activity) { *notes = append(*notes, a) }}
	return g, g.run(context.Background()), notes
}

func repeatCall(g *lamplighterRepeat, name, input string) (bool, string) {
	block, msg, _ := g.PreToolUse(context.Background(), name, []byte(input))
	return block, msg
}

func noteAction(t *testing.T, a db.Activity) string {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(a.Metadata, &m); err != nil {
		t.Fatalf("note metadata: %v", err)
	}
	s, _ := m["action"].(string)
	return s
}

func repeatCode(ctx context.Context) string {
	var ac *agent.AbortCause
	if errors.As(context.Cause(ctx), &ac) {
		return ac.Code
	}
	return ""
}

// With a limit of 3: three identical calls run, the fourth is refused with the
// reminder, the fifth ends the run.
func TestRepeatGuardRefusesThenEnds(t *testing.T) {
	inner := &innerHooksProbe{}
	g, ctx, notes := newTestRepeat(inner, 3)
	for i := 1; i <= 3; i++ {
		if block, msg := repeatCall(g, "Bash", repeatCurl); block {
			t.Fatalf("call %d refused: %s", i, msg)
		}
	}
	if inner.pre != 3 {
		t.Fatalf("the task guard saw %d calls, want 3", inner.pre)
	}

	block, msg := repeatCall(g, "Bash", repeatCurl)
	if !block || msg != repeatReminderText(3) || !strings.Contains(msg, "3 times in a row") {
		t.Fatalf("call 4: block=%v msg=%q, want the reminder", block, msg)
	}
	if ctx.Err() != nil || g.endedRun() {
		t.Fatal("call 4 ended the run; it should only be refused")
	}
	if inner.pre != 3 {
		t.Fatal("a refused call reached the task guard")
	}

	block, msg = repeatCall(g, "Bash", repeatCurl)
	if !block || msg != repeatEndedText(3) {
		t.Fatalf("call 5: block=%v msg=%q, want the end", block, msg)
	}
	if ctx.Err() == nil || !g.endedRun() || repeatCode(ctx) != repeatAbortCode {
		t.Fatalf("call 5 did not end the run: err=%v ended=%v cause=%v", ctx.Err(), g.endedRun(), context.Cause(ctx))
	}
	if code, short, _, ok := agent.AbortReason(ctx); !ok || code != repeatAbortCode || short != "Lamplighter's repeat guard ended this run" {
		t.Fatalf("abort reason %q %q %v", code, short, ok)
	}

	// A call sent in the same turn after the end is refused without another note.
	if block, _ := repeatCall(g, "Bash", `{"command":"id"}`); !block {
		t.Fatal("a call after the end was let through")
	}
	if len(*notes) != 2 {
		t.Fatalf("%d notes, want 2", len(*notes))
	}
	n0, n1 := (*notes)[0], (*notes)[1]
	if noteAction(t, n0) != "refused" || !strings.Contains(n0.Summary, "3 times in a row") || !strings.Contains(n0.Summary, "call 4 was refused") {
		t.Fatalf("first note: %q", n0.Summary)
	}
	if noteAction(t, n1) != "ended" || !strings.Contains(n1.Summary, "ended the run") || !strings.Contains(n1.Summary, "call 5 in a row") {
		t.Fatalf("second note: %q", n1.Summary)
	}
	if !strings.Contains(n0.Summary, "Bash "+repeatCurl) {
		t.Fatalf("the note does not show the call: %q", n0.Summary)
	}
}

// Both notes are written while the run is still live. The harness ends a
// cancelled run without waiting for the hook to return, so a note written
// after the cancel could land after the step settled (CI on PR #2 saw the
// end note missing from a settled step).
func TestRepeatGuardNotesBeforeCancel(t *testing.T) {
	g := &lamplighterRepeat{limit: 2, label: "order"}
	ctx := g.run(context.Background())
	var liveAtNote []bool
	g.emit = func(db.Activity) { liveAtNote = append(liveAtNote, ctx.Err() == nil) }
	for range 4 {
		repeatCall(g, "Bash", repeatCurl)
	}
	if ctx.Err() == nil {
		t.Fatal("call 4 did not end the run")
	}
	if len(liveAtNote) != 2 || !liveAtNote[0] || !liveAtNote[1] {
		t.Fatalf("run live when each note was written: %v, want [true true]", liveAtNote)
	}
}

// A different call breaks the streak: a different input, or the same input
// to a different tool.
func TestRepeatGuardDifferentCallBreaksStreak(t *testing.T) {
	g, ctx, _ := newTestRepeat(nil, 3)
	seq := []struct{ tool, input string }{
		{"Bash", repeatCurl}, {"Bash", repeatCurl}, {"Bash", repeatCurl},
		{"Bash", `{"command":"id"}`},
		{"Bash", repeatCurl}, {"Bash", repeatCurl}, {"Bash", repeatCurl},
		{"Read", repeatCurl},
		{"Bash", repeatCurl}, {"Bash", repeatCurl}, {"Bash", repeatCurl},
	}
	for i, c := range seq {
		if block, msg := repeatCall(g, c.tool, c.input); block {
			t.Fatalf("call %d (%s) refused: %s", i+1, c.tool, msg)
		}
	}
	if block, _ := repeatCall(g, "Bash", repeatCurl); !block || ctx.Err() != nil {
		t.Fatal("the fourth identical call in a row was not refused with a reminder")
	}
}

// After the reminder, the next streak that passes the limit ends the run: the
// model gets one reminder per run, not one per streak.
func TestRepeatGuardSecondStreakEnds(t *testing.T) {
	g, ctx, notes := newTestRepeat(nil, 3)
	for range 3 {
		repeatCall(g, "Bash", repeatCurl)
	}
	if block, msg := repeatCall(g, "Bash", repeatCurl); !block || msg != repeatReminderText(3) {
		t.Fatalf("reminder: %v %q", block, msg)
	}
	other := `{"command":"curl -s http://juice-shop:3000/rest/admin/application-version"}`
	for i := 1; i <= 3; i++ {
		if block, msg := repeatCall(g, "Bash", other); block {
			t.Fatalf("second streak, call %d refused: %s", i, msg)
		}
	}
	if ctx.Err() != nil {
		t.Fatal("the run ended before the second streak passed the limit")
	}
	if block, msg := repeatCall(g, "Bash", other); !block || msg != repeatEndedText(3) || ctx.Err() == nil {
		t.Fatalf("second streak past the limit: block=%v msg=%q err=%v", block, msg, ctx.Err())
	}
	if len(*notes) != 2 || noteAction(t, (*notes)[1]) != "ended" {
		t.Fatalf("notes: %+v", *notes)
	}
}

// Waiting calls are not counted and do not break a streak.
func TestRepeatGuardWaitToolsNotCounted(t *testing.T) {
	g, ctx, _ := newTestRepeat(nil, 3)
	for range 20 {
		for _, c := range []struct{ tool, input string }{
			{"sleep", `{"seconds":30}`}, {"TaskOutput", `{"task_id":"b1"}`}, {"TaskList", `{}`},
		} {
			if block, msg := repeatCall(g, c.tool, c.input); block {
				t.Fatalf("%s refused: %s", c.tool, msg)
			}
		}
	}
	for _, c := range []struct{ tool, input string }{
		{"Bash", repeatCurl}, {"sleep", `{"seconds":5}`}, {"Bash", repeatCurl}, {"TaskOutput", `{"task_id":"b1"}`}, {"Bash", repeatCurl},
	} {
		if block, msg := repeatCall(g, c.tool, c.input); block {
			t.Fatalf("%s refused: %s", c.tool, msg)
		}
	}
	if block, _ := repeatCall(g, "Bash", repeatCurl); !block || ctx.Err() != nil {
		t.Fatal("the fourth curl, with waiting calls between, was not refused with a reminder")
	}
}

// A limit of 0 is the guard off: nothing is refused and a run's context is
// never cancelled by the guard (it only carries the served-profile note).
func TestRepeatGuardOff(t *testing.T) {
	inner := &innerHooksProbe{}
	g := &lamplighterRepeat{inner: inner, limit: 0}
	parent := context.Background()
	if g.run(parent).Done() != nil || g.cancel != nil {
		t.Fatal("with the guard off, a run's context must not be cancellable by the guard")
	}
	for i := 1; i <= 50; i++ {
		if block, msg := repeatCall(g, "Bash", repeatCurl); block {
			t.Fatalf("call %d refused with the guard off: %s", i, msg)
		}
	}
	if inner.pre != 50 || g.endedRun() {
		t.Fatalf("task guard saw %d calls, ended=%v", inner.pre, g.endedRun())
	}
	var none *lamplighterRepeat
	if none.run(parent) != parent || none.endedRun() {
		t.Fatal("a nil guard must leave the run alone")
	}
}

// The task guard's decisions pass through unchanged, and its refusals count
// toward the streak: a model repeating a refused call is repeating too.
func TestRepeatGuardForwardsTaskGuard(t *testing.T) {
	inner := &innerHooksProbe{block: true, msg: "inner refused"}
	g, _, _ := newTestRepeat(inner, 3)
	for i := 1; i <= 3; i++ {
		if block, msg := repeatCall(g, "Bash", repeatCurl); !block || msg != "inner refused" {
			t.Fatalf("call %d: block=%v msg=%q, want the task guard's refusal", i, block, msg)
		}
	}
	if _, msg := repeatCall(g, "Bash", repeatCurl); msg != repeatReminderText(3) {
		t.Fatalf("call 4: %q, want the reminder", msg)
	}
	inner2 := &innerHooksProbe{updated: []byte(`{"command":"true"}`)}
	g2, _, _ := newTestRepeat(inner2, 3)
	if block, _, updated := g2.PreToolUse(context.Background(), "Bash", []byte(repeatCurl)); block || string(updated) != `{"command":"true"}` {
		t.Fatalf("rewritten input lost: block=%v updated=%q", block, updated)
	}
	g2.PostToolUse(context.Background(), "Bash", []byte(repeatCurl), []byte(`"ok"`), false)
	if inner2.post != 1 {
		t.Fatalf("PostToolUse reached the task guard %d times, want 1", inner2.post)
	}
	g3 := &lamplighterRepeat{inner: fakeHooks{prevent: true, msg: "guard refused to finish"}, limit: 3}
	if prevent, _, msg := g3.Stop(context.Background(), nil); !prevent || msg != "guard refused to finish" {
		t.Fatalf("Stop not forwarded: %v %q", prevent, msg)
	}
	bare := &lamplighterRepeat{limit: 3}
	bare.run(context.Background())
	if block, _, _ := bare.PreToolUse(context.Background(), "Bash", []byte(repeatCurl)); block {
		t.Fatal("no task guard: the first call was refused")
	}
	bare.PostToolUse(context.Background(), "Bash", nil, nil, false)
	if prevent, blocking, _ := bare.Stop(context.Background(), nil); prevent || blocking != nil {
		t.Fatal("no task guard: Stop intervened")
	}
}

// Each run starts clear: the escalated run after an ended one gets a live
// context, a zero count and its own reminder.
func TestRepeatGuardRunStartsClear(t *testing.T) {
	g, first, _ := newTestRepeat(nil, 3)
	for range 5 {
		repeatCall(g, "Bash", repeatCurl)
	}
	if first.Err() == nil || !g.endedRun() {
		t.Fatal("setup: the first run did not end")
	}
	second := g.run(context.Background())
	if second.Err() != nil || g.endedRun() {
		t.Fatalf("the next run starts ended: err=%v ended=%v", second.Err(), g.endedRun())
	}
	for i := 1; i <= 3; i++ {
		if block, msg := repeatCall(g, "Bash", repeatCurl); block {
			t.Fatalf("next run, call %d refused: %s", i, msg)
		}
	}
	if _, msg := repeatCall(g, "Bash", repeatCurl); msg != repeatReminderText(3) {
		t.Fatalf("next run, call 4: %q, want a new reminder", msg)
	}
}

func TestRepeatKey(t *testing.T) {
	a := repeatKey("Bash", []byte(`{"command":"id","timeout":30}`))
	if repeatKey("Bash", []byte("{ \"timeout\": 30,\n  \"command\": \"id\" }")) != a {
		t.Error("the same input with other key order and spacing is a different call")
	}
	if repeatKey("Read", []byte(`{"command":"id","timeout":30}`)) == a {
		t.Error("the same input to another tool is the same call")
	}
	if repeatKey("Bash", []byte(`{"command":"id","timeout":31}`)) == a {
		t.Error("a different input is the same call")
	}
	if repeatKey("Bash", []byte(`{"n":1.0}`)) == repeatKey("Bash", []byte(`{"n":1}`)) {
		t.Error("numbers are compared as written; 1.0 and 1 should differ")
	}
	if repeatKey("Bash", []byte(" not json ")) != repeatKey("Bash", []byte("not json")) {
		t.Error("input that is not JSON is compared trimmed")
	}
	if repeatKey("Bash", []byte(`{"a":1} {"a":1}`)) == repeatKey("Bash", []byte(`{"a":1}`)) {
		t.Error("trailing input after the JSON value was dropped")
	}
}

// repeat_limit in the tiers setting: 0 is the default, -1 off; 1, below -1
// and above 1000 are refused. A setting saved before repeat_limit existed
// reads as the default.
func TestLamplighterTiersRepeatLimit(t *testing.T) {
	for set, want := range map[int]int{0: defaultRepeatLimit, -1: 0, 2: 2, 12: 12, 1000: 1000} {
		if got := (lamplighterTiers{RepeatLimit: set}).repeatLimit(); got != want {
			t.Errorf("repeat_limit %d: limit %d, want %d", set, got, want)
		}
	}
	if defaultRepeatLimit != 8 {
		t.Errorf("default %d; docs/LAMPLIGHTER.md says 8", defaultRepeatLimit)
	}
	for _, ok := range []int{-1, 0, 2, 8, 1000} {
		if err := (lamplighterTiers{RepeatLimit: ok}).validate(); err != nil {
			t.Errorf("repeat_limit %d refused: %v", ok, err)
		}
	}
	for _, bad := range []int{-2, 1, 1001} {
		if err := (lamplighterTiers{RepeatLimit: bad}).validate(); err == nil {
			t.Errorf("repeat_limit %d accepted", bad)
		}
	}
	var old lamplighterTiers
	if err := json.Unmarshal([]byte(`{"frontier":4,"strong":1,"fast":2,"fallback":false,"escalate":true}`), &old); err != nil {
		t.Fatal(err)
	}
	if old.repeatLimit() != defaultRepeatLimit {
		t.Errorf("an older setting reads as limit %d, want %d", old.repeatLimit(), defaultRepeatLimit)
	}
}

// countingProbe is a tool that answers the same text every time and counts
// its runs.
func countingProbe(name string) (*atomic.Int64, actool.CoreTool) {
	ran := &atomic.Int64{}
	return ran, actool.Build(actool.Spec{
		Name:        name,
		Description: "test probe",
		Schema:      map[string]any{"type": "object"},
		ReadOnly:    func(json.RawMessage) bool { return true },
		Run: func(context.Context, json.RawMessage, *actool.ToolContext) (actool.Result, error) {
			ran.Add(1)
			return actool.Text("the same answer"), nil
		},
	})
}

func repeatedCalls(tool, input string, n int) []scriptedCall {
	calls := make([]scriptedCall, n)
	for i := range calls {
		calls[i] = scriptedCall{tool, input}
	}
	return calls
}

// Through norma's real loop: cancelling the run's context from the hook ends
// the run after the tool turn, with the guard's cause, and no further model
// call is made.
func TestRepeatGuardEndsHarnessRun(t *testing.T) {
	ran, probe := countingProbe("lamplighter_probe")
	model := &toolScript{calls: repeatedCalls("lamplighter_probe", `{"n":1}`, 50)}
	g := &lamplighterRepeat{limit: 3, label: "harness"}
	ctx := g.run(context.Background())
	hooks := steerHooks{inner: g, drain: func() (string, bool) { return "", false }, nudges: &atomic.Int64{}, limit: defaultEmptyTurnNudges}
	var term *harness.Terminal
	for ev, err := range harness.Query(ctx, harness.QueryInput{
		Provider:       model,
		Messages:       []llm.Message{llm.UserText("probe")},
		Tools:          actool.NewRegistry(probe),
		PermissionMode: permission.ModeBypass,
		Hooks:          hooks,
		MaxTurns:       50,
	}, harness.QueryDeps{}) {
		if err != nil {
			t.Fatal(err)
		}
		if ev.Kind == harness.KindResult {
			term = ev.Terminal
		}
	}
	if term == nil {
		t.Fatal("no terminal event")
	}
	if term.Reason != harness.ReasonAbortedTools && term.Reason != harness.ReasonAbortedStreaming {
		t.Fatalf("terminal reason %q, want an abort", term.Reason)
	}
	if ran.Load() != 3 || model.turn.Load() != 5 {
		t.Fatalf("the tool ran %d times over %d model calls; want 3 over 5", ran.Load(), model.turn.Load())
	}
	if repeatCode(ctx) != repeatAbortCode {
		t.Fatalf("cause %v", context.Cause(ctx))
	}
}

// setTestTiers saves t as the tiers setting and puts the old one back after.
func setTestTiers(t *testing.T, pg *db.DB, tiers lamplighterTiers) {
	t.Helper()
	prev, had, err := pg.GetSetting(settingLamplighterTiers)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if had {
			_ = pg.SetSetting(settingLamplighterTiers, prev)
		} else {
			_, _ = pg.Exec(`DELETE FROM settings WHERE key=$1`, settingLamplighterTiers)
		}
	})
	if err := saveLamplighterTiers(pg, tiers); err != nil {
		t.Fatal(err)
	}
}

// runRepeatStep adds one intent to task and runs it to the end with a worker
// driven by model.
func runRepeatStep(t *testing.T, g *gateServer, task *Task, model llm.Provider, extra ...actool.CoreTool) *db.Node {
	t.Helper()
	if _, err := task.Store.AddIntent(map[string]any{"summary": "repeat probe"}, 1, nil, "planner"); err != nil {
		t.Fatal(err)
	}
	intent, token := g.s.engine.claimNext(task, "work#1")
	if intent == nil {
		t.Fatal("no intent claimed")
	}
	worker := agent.NewWorker(model, "test-model", g.m.dir, nil, 0, 50, extra...)
	done := make(chan struct{})
	go func() {
		defer close(done)
		g.s.engine.runIntent(context.Background(), task, "work#1", worker, intent, token, "", "")
	}()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("the worker step did not end")
	}
	node, err := task.Store.GetNode(intent.ID)
	if err != nil || node == nil {
		t.Fatalf("intent #%d: %v", intent.ID, err)
	}
	return node
}

type stepActivity struct {
	kind, summary, meta string
}

func stepActivities(t *testing.T, pg *db.DB, intentID int64) []stepActivity {
	t.Helper()
	rows, err := pg.Query(`SELECT COALESCE(kind,''), COALESCE(summary,''), metadata::text FROM activity WHERE node_id=$1 ORDER BY id`, intentID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []stepActivity
	for rows.Next() {
		var a stepActivity
		if err := rows.Scan(&a.kind, &a.summary, &a.meta); err != nil {
			t.Fatal(err)
		}
		out = append(out, a)
	}
	return out
}

func findActivity(acts []stepActivity, kind, contains string) (stepActivity, bool) {
	for _, a := range acts {
		if a.kind == kind && strings.Contains(a.summary, contains) {
			return a, true
		}
	}
	return stepActivity{}, false
}

// A worker step whose model repeats one call: with repeat_limit 3 the tool
// runs 3 times, the 4th call is refused, the 5th ends the run, and with
// escalation off the intent settles blocked. Needs PostgreSQL.
func TestRepeatGuardEndsWorkerStep(t *testing.T) {
	g := newGateServer(t)
	setTestTiers(t, g.m.pg, lamplighterTiers{RepeatLimit: 3})
	task := g.newTask(t, db.TaskCreateOptions{})
	ran, probe := countingProbe("lamplighter_probe")
	model := &toolScript{calls: repeatedCalls("lamplighter_probe", `{"n":1}`, 50)}

	node := runRepeatStep(t, g, task, model, probe)
	if ran.Load() != 3 || model.turn.Load() != 5 {
		t.Fatalf("the tool ran %d times over %d model calls; want 3 over 5", ran.Load(), model.turn.Load())
	}
	if node.State != "blocked" {
		t.Fatalf("intent state %q, want blocked", node.State)
	}
	acts := stepActivities(t, g.m.pg, node.ID)
	if _, ok := findActivity(acts, "text", "call 4 was refused with a reminder"); !ok {
		t.Errorf("no reminder note in %+v", acts)
	}
	if _, ok := findActivity(acts, "text", "Lamplighter: ended the run"); !ok {
		t.Errorf("no end note in %+v", acts)
	}
	if _, ok := findActivity(acts, "result", "Lamplighter's repeat guard ended this run"); !ok {
		t.Errorf("the run's result does not name the guard: %+v", acts)
	}
}

// The same step with escalation on and the worker bound to a local tier: the
// guard ends the local run, escalation reruns the step on the frontier
// profile under a fresh context, and that run's calls are made. Needs
// PostgreSQL.
func TestRepeatGuardThenEscalation(t *testing.T) {
	g := newGateServer(t)
	pg := g.m.pg
	mk := func(name string) int64 {
		id, err := pg.SaveProfile(&db.LLMProfile{Name: "lamplighter-repeat-" + name, Format: "ollama", BaseURL: "http://127.0.0.1:1/v1", Model: name, Streaming: true})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = pg.DeleteProfile(id) })
		return id
	}
	frontier, strong := mk("frontier"), mk("strong")
	worker, err := pg.GetAgentByKey("worker")
	if err != nil {
		t.Fatal(err)
	}
	if worker == nil {
		if worker, err = pg.CreateAgent("worker", "Worker", ""); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = pg.DeleteAgent("worker") })
	} else {
		before := worker.LLMProfileID
		t.Cleanup(func() { _ = pg.SetAgentLLMProfile("worker", before) })
	}
	if err := pg.SetAgentLLMProfile("worker", &strong); err != nil {
		t.Fatal(err)
	}
	setTestTiers(t, pg, lamplighterTiers{Frontier: &frontier, Strong: &strong, Escalate: true, RepeatLimit: 3})
	task := g.newTask(t, db.TaskCreateOptions{})
	ran, probe := countingProbe("lamplighter_probe")
	// Five identical calls in the local run; the escalated run makes one other
	// call and ends with text.
	calls := append(repeatedCalls("lamplighter_probe", `{"n":1}`, 5), scriptedCall{"lamplighter_probe", `{"n":2}`})
	model := &toolScript{calls: calls}

	node := runRepeatStep(t, g, task, model, probe)
	if ran.Load() != 4 || model.turn.Load() != 7 {
		t.Fatalf("the tool ran %d times over %d model calls; want 3+1 over 5+2", ran.Load(), model.turn.Load())
	}
	if node.State != "done" {
		t.Fatalf("intent state %q, want done after the escalated run", node.State)
	}
	acts := stepActivities(t, pg, node.ID)
	esc, ok := findActivity(acts, "text", "Lamplighter: escalated to the frontier tier")
	if !ok {
		t.Fatalf("no escalation note in %+v", acts)
	}
	if !strings.Contains(esc.summary, "and ended by the repeat guard.") || !strings.Contains(esc.meta, `"local_repeat_guard": true`) {
		t.Errorf("escalation note: %q %s", esc.summary, esc.meta)
	}
	if _, ok := findActivity(acts, "text", "the escalated run on profile"); !ok {
		t.Errorf("no note on the escalated run in %+v", acts)
	}
}

// Audit A-3: the run's context reports which profiles served its calls, and a
// new run starts a new list.
func TestRepeatGuardServedProfiles(t *testing.T) {
	g := &lamplighterRepeat{inner: &innerHooksProbe{}, limit: 3}
	ctx := g.run(context.Background())
	note, _ := ctx.Value(llmrec.ServedNoteKeyForTest()).(func(string))
	if note == nil {
		t.Fatal("the run's context carries no served-profile note")
	}
	note("local-9b")
	note("claude")
	note("claude")
	if got := strings.Join(sortedStrings(g.servedProfiles()), ","); got != "claude,local-9b" {
		t.Errorf("served = %s", got)
	}
	g.run(context.Background())
	if got := g.servedProfiles(); len(got) != 0 {
		t.Errorf("a new run kept the old list: %v", got)
	}
	var nilGuard *lamplighterRepeat
	if nilGuard.servedProfiles() != nil {
		t.Error("a nil guard reports profiles")
	}
}

func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
