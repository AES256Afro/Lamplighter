package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/llmpool"
	"github.com/Autumn-27/norma/harness"
	"github.com/Autumn-27/norma/llm"
)

func TestHostedFormat(t *testing.T) {
	for _, f := range []string{"anthropic", "openai", "openai-responses"} {
		if !hostedFormat(f) {
			t.Errorf("%s is not counted as hosted", f)
		}
	}
	for _, f := range []string{"ollama", "", "Anthropic"} {
		if hostedFormat(f) {
			t.Errorf("%q is counted as hosted", f)
		}
	}
}

func TestGroupDigits(t *testing.T) {
	cases := map[int64]string{0: "0", 999: "999", 1000: "1,000", 123527: "123,527", 1314427: "1,314,427", -1234: "-1,234"}
	for n, want := range cases {
		if got := groupDigits(n); got != want {
			t.Errorf("groupDigits(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestHostedCapReached(t *testing.T) {
	cases := []struct {
		c    hostedCapCheck
		want bool
	}{
		{hostedCapCheck{Cap: 0, Tokens: 5_000_000}, false},
		{hostedCapCheck{Cap: 100, Tokens: 99}, false},
		{hostedCapCheck{Cap: 100, Tokens: 100}, true},
		{hostedCapCheck{Cap: 100, Tokens: 101}, true},
	}
	for _, c := range cases {
		if got := c.c.reached(); got != c.want {
			t.Errorf("%+v reached() = %v, want %v", c.c, got, c.want)
		}
	}
}

func TestSplitPoolMembers(t *testing.T) {
	members := []*llmpool.Member{
		{ID: 1, Format: "ollama"}, {ID: 4, Format: "anthropic"}, {ID: 2, Format: "ollama"},
		{ID: 5, Format: "openai"}, {ID: 6, Format: "openai-responses"},
	}
	local, hosted := splitPoolMembers(nil, members)
	ids := func(ms []*llmpool.Member) (out []int64) {
		for _, m := range ms {
			out = append(out, m.ID)
		}
		return out
	}
	if got := fmt.Sprint(ids(local)); got != "[1 2]" {
		t.Errorf("local = %s, want [1 2] in chain order", got)
	}
	if got := fmt.Sprint(ids(hosted)); got != "[4 5 6]" {
		t.Errorf("hosted = %s, want [4 5 6]", got)
	}
}

// fakeModelServer answers every chat completion with 70 input and 30 output
// tokens and counts the requests it served.
func fakeModelServer(t *testing.T) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	var n atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"x","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":70,"completion_tokens":30,"total_tokens":100}}`)
	}))
	t.Cleanup(srv.Close)
	return srv, &n
}

type hostedCapFixture struct {
	m                    *Manager
	s                    *Server
	task                 *Task
	hosted, local        int64
	hostedName           string
	hostedHits, localHit *atomic.Int64
}

// newHostedCapFixture makes a hosted (openai format) and a local (ollama
// format) profile on two fake servers, a task, and binds the planner to the
// hosted profile and the worker to the local one. Needs PostgreSQL.
func newHostedCapFixture(t *testing.T) *hostedCapFixture {
	t.Helper()
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		db.SkipPGUnavailable(t, err)
	}
	pg := m.pg
	hostedSrv, hostedHits := fakeModelServer(t)
	localSrv, localHits := fakeModelServer(t)
	stamp := time.Now().UnixNano()
	f := &hostedCapFixture{m: m, hostedHits: hostedHits, localHit: localHits}
	f.hostedName = fmt.Sprintf("hostedcap-hosted-%d", stamp)
	// The fake hosted API listens on 127.0.0.1, which counts as local (audit E-3).
	lamplighterHostedAddressesForTest[hostedSrv.URL+"/v1"] = true
	t.Cleanup(func() { delete(lamplighterHostedAddressesForTest, hostedSrv.URL+"/v1") })
	if f.hosted, err = pg.SaveProfile(&db.LLMProfile{Name: f.hostedName, Format: "openai", BaseURL: hostedSrv.URL + "/v1",
		Model: "hosted-test", APIKey: "test-key", Streaming: false}); err != nil {
		t.Fatal(err)
	}
	// Priority 1000 puts it first among the failover chain's other members.
	if f.local, err = pg.SaveProfile(&db.LLMProfile{Name: fmt.Sprintf("hostedcap-local-%d", stamp), Format: "ollama", BaseURL: localSrv.URL,
		Model: "local-test", Streaming: false, Priority: 1000}); err != nil {
		t.Fatal(err)
	}

	before := map[string]*int64{}
	for _, k := range []string{"planner", "worker"} {
		a, err := pg.GetAgentByKey(k)
		if err != nil || a == nil {
			t.Fatalf("agent %s: %v %v", k, a, err)
		}
		before[k] = a.LLMProfileID
	}
	capBefore, capSet, _ := pg.GetSetting(settingLamplighterHostedCap)
	tiersBefore, tiersSet, _ := pg.GetSetting(settingLamplighterTiers)
	poolOn, bindFallback := m.LLMPoolEnabled(), m.LLMPoolBindFallback()

	if f.task, err = m.CreateTaskWithOptions("hosted cap", "test", db.TaskCreateOptions{}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for k, id := range before {
			_ = pg.SetAgentLLMProfile(k, id)
		}
		_ = m.SetLLMPoolEnabled(poolOn)
		_ = m.SetLLMPoolBindFallback(bindFallback)
		for key, prev := range map[string]struct {
			v  string
			ok bool
		}{settingLamplighterHostedCap: {capBefore, capSet}, settingLamplighterTiers: {tiersBefore, tiersSet}} {
			if prev.ok {
				_ = pg.SetSetting(key, prev.v)
			} else {
				_, _ = pg.Exec(`DELETE FROM settings WHERE key=$1`, key)
			}
		}
		_, _ = pg.Exec(`DELETE FROM llm_usage WHERE task_id = $1`, f.task.ID)
		_, _ = m.DeleteTask(f.task.ID, DeleteTaskOptions{})
		_ = pg.DeleteProfile(f.hosted)
		_ = pg.DeleteProfile(f.local)
		_ = m.Close()
	})
	if err := pg.SetAgentLLMProfile("planner", &f.hosted); err != nil {
		t.Fatal(err)
	}
	if err := pg.SetAgentLLMProfile("worker", &f.local); err != nil {
		t.Fatal(err)
	}
	if err := m.SetLLMPoolEnabled(false); err != nil {
		t.Fatal(err)
	}
	f.s = &Server{m: m, provByProfile: map[int64]*provEntry{}}
	f.s.engine = NewEngine(m)
	return f
}

func (f *hostedCapFixture) call(agentKey string) error {
	r := &taskLLMRuntime{s: f.s, taskID: f.task.ID, agentKey: agentKey}
	_, _, _, err := r.Complete(context.Background(), llm.CompletionRequest{
		Messages: []llm.Message{{Role: llm.RoleUser, Content: []llm.ContentBlock{{Type: llm.BlockText, Text: "hi"}}}},
	})
	return err
}

func (f *hostedCapFixture) setCap(t *testing.T, n int64) {
	t.Helper()
	if err := saveHostedCap(f.m.pg, n); err != nil {
		t.Fatal(err)
	}
}

func (f *hostedCapFixture) wantSpend(t *testing.T, tokens, calls int64) {
	t.Helper()
	gotTokens, gotCalls, err := hostedSpend(f.m.pg, f.task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotTokens != tokens || gotCalls != calls {
		t.Fatalf("hosted spend = %d tokens in %d calls, want %d in %d", gotTokens, gotCalls, tokens, calls)
	}
}

func (f *hostedCapFixture) wantHits(t *testing.T, hosted, local int64) {
	t.Helper()
	if h, l := f.hostedHits.Load(), f.localHit.Load(); h != hosted || l != local {
		t.Fatalf("requests served: hosted %d, local %d; want hosted %d, local %d", h, l, hosted, local)
	}
}

// The gate in streamHooks counts only hosted profiles' llm_usage rows,
// refuses hosted calls once the task reaches the cap (with one activity note),
// lets local calls through, skips hosted members of a failover chain, and lets
// hosted calls through again when the cap is raised.
func TestLamplighterHostedCapGate(t *testing.T) {
	f := newHostedCapFixture(t)
	notes, unsubscribe := f.s.engine.Broadcaster().Subscribe(f.task.ID)
	defer unsubscribe()

	// Cap off: the hosted call is served and recorded against the task.
	f.setCap(t, 0)
	if err := f.call("planner"); err != nil {
		t.Fatalf("planner, cap off: %v", err)
	}
	f.wantHits(t, 1, 0)
	f.wantSpend(t, 100, 1)

	// A local call is served and not counted.
	if err := f.call("worker"); err != nil {
		t.Fatalf("worker: %v", err)
	}
	f.wantHits(t, 1, 1)
	f.wantSpend(t, 100, 1)

	// Under the cap, a hosted call goes through and takes the task over it.
	f.setCap(t, 150)
	if err := f.call("planner"); err != nil {
		t.Fatalf("planner under the cap: %v", err)
	}
	f.wantHits(t, 2, 1)
	f.wantSpend(t, 200, 2)

	// At the cap: refused before any request, as a task runtime error that a
	// worker step does not rerun.
	err := f.call("planner")
	var capErr *hostedCapError
	if !errors.As(err, &capErr) {
		t.Fatalf("planner over the cap: got %v, want a hostedCapError", err)
	}
	if !strings.Contains(err.Error(), "has used 200 of 150 hosted tokens") || !strings.Contains(err.Error(), fmt.Sprintf("(#%d)", f.hosted)) {
		t.Errorf("refusal text: %q", err.Error())
	}
	if !isTaskLLMRuntimeError(err) || retryableWorkerModelError(harness.ReasonModelError, err) {
		t.Error("a refused call would be rerun as a model_error")
	}
	f.wantHits(t, 2, 1)
	f.wantSpend(t, 200, 2)

	select {
	case a := <-notes:
		if !strings.Contains(a.Summary, "hosted-token cap reached (200 of 150 hosted tokens)") || a.Worker != "system" {
			t.Errorf("note: worker %q, summary %q", a.Worker, a.Summary)
		}
		if !strings.Contains(a.Detail, "in 2 calls to profiles in the anthropic, openai or openai-responses format") ||
			!strings.Contains(a.Detail, "Calls to local profiles continue") {
			t.Errorf("note detail: %q", a.Detail)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no activity note when the cap was reached")
	}

	// A second refusal at the same cap writes no second note.
	if err := f.call("planner"); !errors.As(err, &capErr) {
		t.Fatalf("second refusal: %v", err)
	}
	select {
	case a := <-notes:
		t.Errorf("a second note at the same cap: %q", a.Summary)
	case <-time.After(300 * time.Millisecond):
	}

	// Local work continues.
	if err := f.call("worker"); err != nil {
		t.Fatalf("worker after the cap: %v", err)
	}
	f.wantHits(t, 2, 2)

	// With the failover pool and bound-agent fallback on, the planner's chain
	// is [hosted, local, ...]: the hosted member is skipped and the local one
	// serves the call.
	if err := f.m.SetLLMPoolEnabled(true); err != nil {
		t.Fatal(err)
	}
	if err := f.m.SetLLMPoolBindFallback(true); err != nil {
		t.Fatal(err)
	}
	if err := f.call("planner"); err != nil {
		t.Fatalf("planner through the failover chain: %v", err)
	}
	f.wantHits(t, 2, 3)
	f.wantSpend(t, 200, 2)
	if err := f.m.SetLLMPoolEnabled(false); err != nil {
		t.Fatal(err)
	}

	// Raising the cap lets the next hosted call through.
	f.setCap(t, 1000)
	if err := f.call("planner"); err != nil {
		t.Fatalf("planner after raising the cap: %v", err)
	}
	f.wantHits(t, 3, 3)
	f.wantSpend(t, 300, 3)

	// hostedCapFor, which escalation asks: hosted profile at the cap, local never.
	f.setCap(t, 300)
	if check, refuse, err := hostedCapFor(f.m.pg, f.task.ID, f.hosted); err != nil || !refuse || check.Tokens != 300 {
		t.Errorf("hostedCapFor(hosted) = %+v %v %v, want refuse at 300 tokens", check, refuse, err)
	}
	if _, refuse, err := hostedCapFor(f.m.pg, f.task.ID, f.local); err != nil || refuse {
		t.Errorf("hostedCapFor(local) refused: %v", err)
	}
	f.setCap(t, 0)
	if _, refuse, _ := hostedCapFor(f.m.pg, f.task.ID, f.hosted); refuse {
		t.Error("hostedCapFor refused with the cap off")
	}
}

// Escalation is not started on a hosted frontier profile once the task has
// reached the cap, and is started again when the cap allows it.
func TestLamplighterEscalationHostedCap(t *testing.T) {
	f := newHostedCapFixture(t)
	pg := f.m.pg
	if err := saveLamplighterTiers(pg, lamplighterTiers{Frontier: &f.hosted, Strong: &f.local, Escalate: true}); err != nil {
		t.Fatal(err)
	}
	if err := pg.InsertLLMUsage(&db.LLMUsage{TaskID: f.task.ID, Worker: "planner", Model: "hosted-test",
		ProfileName: f.hostedName, InputTokens: 450, OutputTokens: 50, Status: "ok"}); err != nil {
		t.Fatal(err)
	}
	e := NewEngine(f.m)
	intent := &db.Node{ID: 1}
	escalate := func() (ran bool, notes []string) {
		emit := func(a db.Activity) { notes = append(notes, a.Summary) }
		run := func(context.Context) (harness.TerminalReason, agent.WriteCounts, error) {
			ran = true
			return "", agent.WriteCounts{Facts: 1}, nil
		}
		_, _, _ = e.lamplighterEscalate(context.Background(), context.Background(), f.task, "w1", intent,
			false, "", agent.WriteCounts{}, nil, emit, nil, run) // nil: no repeat guard
		return ran, notes
	}

	f.setCap(t, 400)
	ran, notes := escalate()
	if ran {
		t.Fatal("escalated although the task has reached the cap")
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "not escalated") || !strings.Contains(notes[0], "500 of 400 hosted tokens") {
		t.Fatalf("notes = %q", notes)
	}

	f.setCap(t, 1000)
	ran, notes = escalate()
	if !ran {
		t.Fatal("not escalated under the cap")
	}
	if len(notes) != 2 || !strings.Contains(notes[0], "escalated to the frontier tier") {
		t.Fatalf("notes = %q", notes)
	}
}

func TestLamplighterHostedCapAPI(t *testing.T) {
	f := newHostedCapFixture(t)
	h := http.NewServeMux()
	f.s.registerLamplighterRoutes(h)
	do := func(method, body string) (int, string) {
		req := httptest.NewRequest(method, "/api/lamplighter/hosted-cap", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	for _, bad := range []string{`{}`, `{"tokens_per_task":-1}`, `{"tokens_per_task":1.5}`, `{"tokens_per_task":"1000"}`} {
		if code, body := do("PUT", bad); code != 400 {
			t.Errorf("PUT %s: %d %s, want 400", bad, code, body)
		}
	}
	if code, body := do("PUT", `{"tokens_per_task":1000000}`); code != 200 || !strings.Contains(body, `"tokens_per_task":1000000`) {
		t.Fatalf("PUT 1000000: %d %s", code, body)
	}
	code, body := do("GET", "")
	if code != 200 || !strings.Contains(body, `"tokens_per_task":1000000`) ||
		!strings.Contains(body, `"hosted_formats":["anthropic","openai","openai-responses"]`) {
		t.Fatalf("GET: %d %s", code, body)
	}
	if n, err := loadHostedCap(f.m.pg); err != nil || n != 1_000_000 {
		t.Fatalf("stored cap = %d %v", n, err)
	}
}

// Audit E-3: an openai-format profile on this machine, a private network or a
// tailnet is local, and its calls do not count against the cap.
func TestLamplighterHostedProfile(t *testing.T) {
	for _, c := range []struct {
		format, base string
		hosted       bool
	}{
		{"anthropic", "", true},
		{"openai", "https://api.openai.com/v1", true},
		{"openai", "https://openrouter.ai/api/v1", true},
		{"openai", "http://localhost:1234/v1", false},
		{"openai", "http://127.0.0.1:1234/v1", false},
		{"openai", "http://host.docker.internal:1234/v1", false},
		{"openai", "http://192.168.1.20:1234/v1", false},
		{"openai", "http://10.0.0.5:8000/v1", false},
		{"openai", "http://100.101.102.103:11434", false},
		{"openai", "http://bigbox.tail1234.ts.net:11434", false},
		{"openai", "http://bigbox:11434", false},
		{"openai", "http://studio.local:1234/v1", false},
		{"openai", "http://[::1]:1234/v1", false},
		{"openai-responses", "https://api.example.com", true},
		{"ollama", "https://api.example.com", false},
		{"ollama", "", false},
	} {
		if got := lamplighterHostedProfile(c.format, c.base); got != c.hosted {
			t.Errorf("%s at %q: hosted = %v, want %v", c.format, c.base, got, c.hosted)
		}
	}
}
