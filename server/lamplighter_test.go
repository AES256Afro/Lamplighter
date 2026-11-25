package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

func int64p(v int64) *int64 { return &v }

func TestDecideEscalation(t *testing.T) {
	tiers := lamplighterTiers{Frontier: int64p(1), Strong: int64p(2), Fast: int64p(3), Escalate: true}
	cases := []struct {
		name string
		in   escalationInput
		want bool
	}{
		{"empty local strong run escalates", escalationInput{Tiers: tiers, WorkerProfile: int64p(2)}, true},
		{"empty local fast run escalates", escalationInput{Tiers: tiers, WorkerProfile: int64p(3)}, true},
		{"a fact written: no", escalationInput{Tiers: tiers, WorkerProfile: int64p(2), Wrote: agent.WriteCounts{Facts: 1}}, false},
		{"an asset written: no", escalationInput{Tiers: tiers, WorkerProfile: int64p(2), Wrote: agent.WriteCounts{Assets: 1}}, false},
		{"a finding written: no", escalationInput{Tiers: tiers, WorkerProfile: int64p(2), Wrote: agent.WriteCounts{Findings: 1}}, false},
		{"worker on the frontier: no", escalationInput{Tiers: tiers, WorkerProfile: int64p(1)}, false},
		{"worker unbound: no", escalationInput{Tiers: tiers}, false},
		{"worker on an untiered profile: no", escalationInput{Tiers: tiers, WorkerProfile: int64p(9)}, false},
		{"human message: no", escalationInput{Tiers: tiers, WorkerProfile: int64p(2), ChatMessage: true}, false},
		{"stopped: no", escalationInput{Tiers: tiers, WorkerProfile: int64p(2), Stopped: true}, false},
		{"switch off: no", escalationInput{Tiers: lamplighterTiers{Frontier: int64p(1), Strong: int64p(2)}, WorkerProfile: int64p(2)}, false},
		{"no frontier: no", escalationInput{Tiers: lamplighterTiers{Strong: int64p(2), Escalate: true}, WorkerProfile: int64p(2)}, false},
		{"strong shares the frontier profile: no", escalationInput{Tiers: lamplighterTiers{Frontier: int64p(1), Strong: int64p(1), Escalate: true}, WorkerProfile: int64p(1)}, false},
	}
	for _, c := range cases {
		id, why, ok := decideEscalation(c.in)
		if ok != c.want {
			t.Errorf("%s: ok=%v, want %v", c.name, ok, c.want)
			continue
		}
		if ok && (id != 1 || !strings.Contains(why, "wrote back nothing")) {
			t.Errorf("%s: got profile %d, why %q", c.name, id, why)
		}
	}
}

func TestLamplighterTiersValidate(t *testing.T) {
	if err := (lamplighterTiers{Fallback: true}).validate(); err == nil {
		t.Error("fallback without a frontier profile was accepted")
	}
	if err := (lamplighterTiers{Escalate: true, Strong: int64p(2)}).validate(); err == nil {
		t.Error("escalation without a frontier profile was accepted")
	}
	if err := (lamplighterTiers{Frontier: int64p(1), Fallback: true, Escalate: true}).validate(); err != nil {
		t.Errorf("valid tiers rejected: %v", err)
	}
}

func TestLamplighterEscalationContext(t *testing.T) {
	if _, ok := lamplighterEscalationFrom(context.Background()); ok {
		t.Fatal("plain context reported an escalation")
	}
	ctx := withLamplighterEscalation(context.Background(), 7)
	if id, ok := lamplighterEscalationFrom(ctx); !ok || id != 7 {
		t.Fatalf("got %d %v, want 7 true", id, ok)
	}
	r := &taskLLMRuntime{agentKey: "planner"}
	if _, ok := r.lamplighterOverride(ctx, taskLLMSelection{}); ok {
		t.Fatal("the planner took the worker's escalation override")
	}
}

func TestNormalizeModelAddress(t *testing.T) {
	good := map[string]string{
		"http://box:8000":           "http://box:8000",
		"box:8000":                  "http://box:8000",
		"http://Box:8000/v1/":       "http://box:8000",
		"https://models.example":    "https://models.example:443",
		"http://10.0.0.5":           "http://10.0.0.5:80",
		"http://[fd00::1]:11434/v1": "http://[fd00::1]:11434",
	}
	for in, want := range good {
		got, err := normalizeModelAddress(in)
		if err != nil || got != want {
			t.Errorf("normalizeModelAddress(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "ftp://box:21", "http://box:8000/other", "http://user:pw@box:8000", "http://box:8000/?q=1", "http://:8000", "http://box:99999"} {
		if got, err := normalizeModelAddress(in); err == nil {
			t.Errorf("normalizeModelAddress(%q) = %q, want an error", in, got)
		}
	}
}

func TestCleanModelAddresses(t *testing.T) {
	got, err := cleanModelAddresses([]string{"box:8000", " http://box:8000/v1 ", "http://127.0.0.1:1234", "", "http://gpu:8080"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"http://box:8000", "http://gpu:8080"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %v, want %v (duplicates and fixed addresses dropped, order kept)", got, want)
	}
	many := make([]string, maxLamplighterModelAddresses+1)
	for i := range many {
		many[i] = "http://h" + string(rune('a'+i%26)) + strings.Repeat("x", i) + ":8000"
	}
	if _, err := cleanModelAddresses(many); err == nil {
		t.Fatalf("more than %d addresses were accepted", maxLamplighterModelAddresses)
	}
}

func TestListServerModels(t *testing.T) {
	lmstudio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"qwen3.5-9b"},{"id":"gemma-4-e4b"}]}`))
	}))
	defer lmstudio.Close()
	api, ids, err := listServerModels(context.Background(), lmstudio.Client(), lmstudio.URL)
	if err != nil || api != "v1/models" || strings.Join(ids, ",") != "gemma-4-e4b,qwen3.5-9b" {
		t.Fatalf("LM Studio style: api=%q ids=%v err=%v", api, ids, err)
	}

	oldOllama := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:30b"}]}`))
	}))
	defer oldOllama.Close()
	api, ids, err = listServerModels(context.Background(), oldOllama.Client(), oldOllama.URL)
	if err != nil || api != "api/tags" || strings.Join(ids, ",") != "qwen3:30b" {
		t.Fatalf("Ollama /api/tags: api=%q ids=%v err=%v", api, ids, err)
	}

	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	if _, _, err := listServerModels(context.Background(), dead.Client(), dead.URL); err == nil {
		t.Fatal("a closed server reported models")
	}
}

// An address the owner adds goes through ARTEX's guard: loopback is refused
// unless its host:port is in ARTEX_LLM_PRIVATE_ENDPOINTS.
func TestLamplighterModelClientGuard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"m"}]}`))
	}))
	defer srv.Close()
	_, port, _ := net.SplitHostPort(strings.TrimPrefix(srv.URL, "http://"))
	address := "http://127.0.0.1:" + port
	s := &Server{}

	t.Setenv(LLMPrivateEndpointsEnv, "")
	if _, err := s.lamplighterModelClient(context.Background(), address, false); err == nil ||
		!strings.Contains(err.Error(), LLMPrivateEndpointsEnv) {
		t.Fatalf("unlisted loopback address: err=%v, want a refusal naming %s", err, LLMPrivateEndpointsEnv)
	}

	t.Setenv(LLMPrivateEndpointsEnv, "127.0.0.1:"+port)
	client, err := s.lamplighterModelClient(context.Background(), address, false)
	if err != nil {
		t.Fatalf("listed address refused: %v", err)
	}
	if _, ids, err := listServerModels(context.Background(), client, address); err != nil || len(ids) != 1 {
		t.Fatalf("listed address: ids=%v err=%v", ids, err)
	}

	// A fixed address is code-owned: allowed without the list, like ARTEX's
	// default Ollama address.
	t.Setenv(LLMPrivateEndpointsEnv, "")
	client, err = s.lamplighterModelClient(context.Background(), address, true)
	if err != nil {
		t.Fatalf("fixed-style address refused: %v", err)
	}
	if _, _, err := listServerModels(context.Background(), client, address); err != nil {
		t.Fatalf("fixed-style address: %v", err)
	}
}

// Saving tiers writes ARTEX's agent bindings and, with fallback on, the pool
// switches and the active profile. Needs PostgreSQL (ARTEX_PG_DSN).
func TestWriteLamplighterTiers(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		db.SkipPGUnavailable(t, err)
	}
	pg := m.pg

	keys := []string{"planner", "goals", "mainagent", "worker", db.FindingRetestAgentKey, "reporter"}
	before := map[string]*int64{}
	for _, k := range keys {
		if a, _ := pg.GetAgentByKey(k); a != nil {
			before[k] = a.LLMProfileID
		}
	}
	poolOn, bindFallback := m.LLMPoolEnabled(), m.LLMPoolBindFallback()
	var activeBefore *int64
	if ps, _ := pg.ListProfiles(); ps != nil {
		for _, p := range ps {
			if p.IsDefault {
				activeBefore = int64p(p.ID)
			}
		}
	}
	mk := func(name string) int64 {
		id, err := pg.SaveProfile(&db.LLMProfile{Name: "lamplighter-test-" + name, Format: "ollama", BaseURL: "http://127.0.0.1:1/v1", Model: name, Streaming: true})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	frontier, strong, fast := mk("frontier"), mk("strong"), mk("fast")
	t.Cleanup(func() {
		for k, id := range before {
			_ = pg.SetAgentLLMProfile(k, id)
		}
		_ = m.SetLLMPoolEnabled(poolOn)
		_ = m.SetLLMPoolBindFallback(bindFallback)
		if activeBefore != nil {
			_ = pg.SetActiveProfile(*activeBefore)
		}
		for _, id := range []int64{frontier, strong, fast} {
			_, _ = pg.Exec(`UPDATE llm_profiles SET is_default=false WHERE id=$1`, id)
			_ = pg.DeleteProfile(id)
		}
		_ = m.Close()
	})

	// Start from unbound agents, as on a fresh install.
	for _, k := range keys {
		_ = pg.SetAgentLLMProfile(k, nil)
	}
	bound := func(k string) *int64 {
		a, err := pg.GetAgentByKey(k)
		if err != nil {
			t.Fatal(err)
		}
		if a == nil {
			return nil
		}
		return a.LLMProfileID
	}
	exists := func(k string) bool { a, _ := pg.GetAgentByKey(k); return a != nil }

	tiers := lamplighterTiers{Frontier: &frontier, Strong: &strong, Fast: &fast, Fallback: true, Escalate: true}
	if err := writeLamplighterTiers(pg, m, lamplighterTiers{}, tiers); err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{"planner": frontier, "goals": frontier, "mainagent": frontier, "worker": strong,
		db.FindingRetestAgentKey: strong, "reporter": fast}
	for k, id := range want {
		if !exists(k) {
			continue // seeded on demand; absent in a fresh test database
		}
		if b := bound(k); b == nil || *b != id {
			t.Errorf("%s bound to %v, want %d", k, b, id)
		}
	}
	if !m.LLMPoolEnabled() || !m.LLMPoolBindFallback() {
		t.Error("fallback on, but the pool or its bound-agent fallback is off")
	}
	if p, _ := pg.ProfileByID(frontier); p == nil || !p.IsDefault {
		t.Error("fallback on, but the frontier profile is not the active one")
	}

	// Lamplighter (audit A-2): a binding made on System > Agents survives a save
	// that does not change its tier, and a change of tier only moves the agents
	// that were on the tier's previous profile.
	if err := pg.SetAgentLLMProfile("goals", &fast); err != nil {
		t.Fatal(err)
	}
	if err := writeLamplighterTiers(pg, m, tiers, lamplighterTiers{Frontier: &frontier, Strong: &strong, Fast: &fast, Fallback: true, RepeatLimit: 5}); err != nil {
		t.Fatal(err)
	}
	if b := bound("goals"); b == nil || *b != fast {
		t.Errorf("a save that changed no tier moved goals to %v", b)
	}
	frontier2 := mk("frontier2")
	t.Cleanup(func() {
		_, _ = pg.Exec(`UPDATE llm_profiles SET is_default=false WHERE id=$1`, frontier2)
		_ = pg.DeleteProfile(frontier2)
	})
	moved := lamplighterTiers{Frontier: &frontier2, Strong: &strong, Fast: &fast, Fallback: true}
	if err := writeLamplighterTiers(pg, m, tiers, moved); err != nil {
		t.Fatal(err)
	}
	if b := bound("planner"); b == nil || *b != frontier2 {
		t.Errorf("planner bound to %v after the frontier tier changed, want %d", b, frontier2)
	}
	if b := bound("goals"); b == nil || *b != fast {
		t.Errorf("goals, bound elsewhere, was moved to %v", b)
	}
	if p, _ := pg.ProfileByID(frontier2); p == nil || !p.IsDefault {
		t.Error("the new frontier profile is not the active one")
	}

	// A tier left empty unbinds the agents that were on it; fallback off puts
	// back the failover state found when it was turned on (audit A-1).
	cleared := lamplighterTiers{Frontier: &frontier2, Strong: &strong}
	if err := writeLamplighterTiers(pg, m, moved, cleared); err != nil {
		t.Fatal(err)
	}
	if exists("reporter") {
		if b := bound("reporter"); b != nil {
			t.Errorf("reporter still bound to %d after the fast tier was cleared", *b)
		}
	}
	if m.LLMPoolEnabled() != poolOn || m.LLMPoolBindFallback() != bindFallback {
		t.Errorf("fallback off: pool %v, bound-agent fallback %v; want them back as %v, %v",
			m.LLMPoolEnabled(), m.LLMPoolBindFallback(), poolOn, bindFallback)
	}
	if activeBefore != nil {
		if p, _ := pg.ProfileByID(*activeBefore); p == nil || !p.IsDefault {
			t.Errorf("fallback off: profile #%d is not the active one again", *activeBefore)
		}
	}

	// The settings row round-trips.
	if err := saveLamplighterTiers(pg, tiers); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pg.Exec(`DELETE FROM settings WHERE key=$1`, settingLamplighterTiers) })
	got, err := loadLamplighterTiers(pg)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(got)
	b, _ := json.Marshal(tiers)
	if string(a) != string(b) {
		t.Fatalf("tiers round-trip: got %s, want %s", a, b)
	}
}

func TestLMStudioModels(t *testing.T) {
	lmstudio := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v0/models" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"data":[
			{"id":"qwen3.5-9b","state":"loaded","loaded_context_length":65536,"max_context_length":262144},
			{"id":"gemma-4-e4b","state":"not-loaded","max_context_length":131072}]}`))
	}))
	defer lmstudio.Close()
	got := lmStudioModels(context.Background(), lmstudio.Client(), lmstudio.URL)
	if m := got["qwen3.5-9b"]; m.State != "loaded" || m.LoadedContext != 65536 || m.MaxContext != 262144 {
		t.Fatalf("loaded model: %+v", m)
	}
	if m := got["gemma-4-e4b"]; m.State != "not-loaded" || m.LoadedContext != 0 {
		t.Fatalf("not-loaded model: %+v", m)
	}

	ollama := httptest.NewServer(http.NotFoundHandler())
	defer ollama.Close()
	if got := lmStudioModels(context.Background(), ollama.Client(), ollama.URL); got != nil {
		t.Fatalf("a server without /api/v0/models gave %v, want nil", got)
	}
}

func TestContextFor(t *testing.T) {
	loaded64 := lmStudioModel{State: "loaded", LoadedContext: 65536, MaxContext: 262144}
	profile := func(k int) *db.LLMProfile { return &db.LLMProfile{ID: 7, ContextWindowK: k} }
	cases := []struct {
		name     string
		info     lmStudioModel
		known    bool
		profile  *db.LLMProfile
		wantK    int
		wantNote string
	}{
		{"loaded, no profile", loaded64, true, nil, 64, ""},
		{"loaded, profile matches", loaded64, true, profile(64), 64, ""},
		{"loaded, profile on the 200K default", loaded64, true, profile(0), 64, "profile #7 says 0 (ARTEX's 200K default), but the model is loaded with 64K"},
		{"loaded, profile differs", loaded64, true, profile(128), 64, "profile #7 says 128K, but the model is loaded with 64K"},
		{"loaded below ARTEX's floor", lmStudioModel{State: "loaded", LoadedContext: 16384}, true, nil, 16, "reload it with at least 32768"},
		{"not loaded", lmStudioModel{State: "not-loaded", MaxContext: 131072}, true, nil, 0, "not loaded"},
		{"server did not say", lmStudioModel{}, false, profile(64), 0, ""},
	}
	for _, c := range cases {
		fm := foundModel{ID: "m"}
		contextFor(&fm, c.info, c.known, c.profile)
		if fm.ContextK != c.wantK {
			t.Errorf("%s: ContextK=%d, want %d", c.name, fm.ContextK, c.wantK)
		}
		if (c.wantNote == "") != (fm.Note == "") || !strings.Contains(fm.Note, c.wantNote) {
			t.Errorf("%s: note %q, want one containing %q", c.name, fm.Note, c.wantNote)
		}
		if c.profile != nil && (fm.ProfileContextK == nil || *fm.ProfileContextK != c.profile.ContextWindowK) {
			t.Errorf("%s: ProfileContextK=%v, want %d", c.name, fm.ProfileContextK, c.profile.ContextWindowK)
		}
	}
}
