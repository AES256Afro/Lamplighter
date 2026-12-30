package server

// Lamplighter: model tiers (docs/LAMPLIGHTER-PLAN.md section 5, docs/LAMPLIGHTER.md).
//
// A tier is one LLM profile. Saving the tiers writes ARTEX's own per-agent
// bindings (agents.llm_profile_id), so the runtime order in task_llm.go —
// agent binding, then the task's chain, then the global profile — is unchanged.
// The fallback switch uses ARTEX's failover pool: with the pool and
// llm_pool_bind_fallback on, a bound profile that fails falls through to the
// globally active profile first (poolChain), so making the frontier profile the
// active one is what "a local tier falls back to frontier" means here.
// Escalation and the repeat guard are the parts that act per run:
// lamplighter_escalate.go and lamplighter_repeat.go.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Autumn-27/artex/db"
)

// settingLamplighterTiers is the settings row holding the tier choices as JSON.
const settingLamplighterTiers = "lamplighter_tiers"

// Tier names, as the API and the page spell them.
const (
	tierFrontier = "frontier"
	tierStrong   = "strong"
	tierFast     = "fast"
)

// lamplighterTierAgents lists, per tier, the agents a save binds to that
// tier's profile. Side questions are not here: they choose a profile per
// question (side_questions.go), not through an agent binding.
var lamplighterTierAgents = []struct {
	Tier   string
	Agents []string
}{
	{tierFrontier, []string{"planner", "goals", "mainagent"}},
	{tierStrong, []string{"worker", db.FindingRetestAgentKey}},
	{tierFast, []string{"reporter"}},
}

// lamplighterTiers is what the tiers page saves. A nil profile leaves that
// tier's agents unbound, so they follow the task's chain or the global profile.
type lamplighterTiers struct {
	Frontier *int64 `json:"frontier"`
	Strong   *int64 `json:"strong"`
	Fast     *int64 `json:"fast"`
	// Fallback: a local tier whose server fails falls back to the frontier
	// profile. Turns on the failover pool and its bound-agent fallback and
	// makes the frontier profile the active one.
	Fallback bool `json:"fallback"`
	// Escalate: a worker step on a local tier that writes nothing back is run
	// once more on the frontier profile (lamplighter_escalate.go).
	Escalate bool `json:"escalate"`
	// RepeatLimit: identical tool calls in a row a worker run may make before
	// the repeat guard refuses the next one (lamplighter_repeat.go). 0 = the
	// default, defaultRepeatLimit; -1 = guard off.
	RepeatLimit int `json:"repeat_limit"`
}

func (t lamplighterTiers) profile(tier string) *int64 {
	switch tier {
	case tierFrontier:
		return t.Frontier
	case tierStrong:
		return t.Strong
	case tierFast:
		return t.Fast
	}
	return nil
}

// local reports whether id is a local tier's profile (strong or fast) and not
// also the frontier's: a profile serving both is treated as frontier.
func (t lamplighterTiers) local(id int64) bool {
	if t.Frontier != nil && *t.Frontier == id {
		return false
	}
	return (t.Strong != nil && *t.Strong == id) || (t.Fast != nil && *t.Fast == id)
}

// repeatLimit is the repeat guard's limit in effect; 0 = guard off.
func (t lamplighterTiers) repeatLimit() int {
	switch {
	case t.RepeatLimit == 0:
		return defaultRepeatLimit
	case t.RepeatLimit < 0:
		return 0
	}
	return t.RepeatLimit
}

// validate checks the switches against the profiles chosen. Whether each
// profile exists is checked by the handler, which has the database.
func (t lamplighterTiers) validate() error {
	if t.Fallback && t.Frontier == nil {
		return errors.New("fallback needs a frontier profile")
	}
	if t.Escalate && t.Frontier == nil {
		return errors.New("escalation needs a frontier profile")
	}
	// 1 is refused too: it would refuse a single retry of a call.
	if t.RepeatLimit < -1 || t.RepeatLimit == 1 || t.RepeatLimit > maxRepeatLimit {
		return fmt.Errorf("repeat_limit must be -1 (off), 0 (the default, %d) or 2 to %d", defaultRepeatLimit, maxRepeatLimit)
	}
	return nil
}

func loadLamplighterTiers(pg *db.DB) (lamplighterTiers, error) {
	var t lamplighterTiers
	raw, ok, err := pg.GetSetting(settingLamplighterTiers)
	if err != nil || !ok || raw == "" {
		return t, err
	}
	if err := json.Unmarshal([]byte(raw), &t); err != nil {
		return lamplighterTiers{}, fmt.Errorf("%s: %w", settingLamplighterTiers, err)
	}
	return t, nil
}

func saveLamplighterTiers(pg *db.DB, t lamplighterTiers) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return pg.SetSetting(settingLamplighterTiers, string(raw))
}

// tierAgentView is one agent row on the tiers page: which tier binds it and
// what it is bound to now, so a binding changed elsewhere (System > Agents)
// shows as different from the tier.
type tierAgentView struct {
	Tier         string `json:"tier"`
	Key          string `json:"key"`
	Name         string `json:"name,omitempty"`
	Exists       bool   `json:"exists"`
	BoundProfile *int64 `json:"bound_profile_id"`
	MatchesTier  bool   `json:"matches_tier"`
}

type tiersView struct {
	Tiers  lamplighterTiers `json:"tiers"`
	Agents []tierAgentView  `json:"agents"`
	// Failover state as ARTEX stores it, so the page can show whether the
	// fallback is in effect.
	PoolEnabled      bool   `json:"pool_enabled"`
	PoolBindFallback bool   `json:"pool_bind_fallback"`
	ActiveProfileID  *int64 `json:"active_profile_id"`
	// RepeatLimitDefault is the limit a repeat_limit of 0 means, for the page.
	RepeatLimitDefault int `json:"repeat_limit_default"`
}

func (s *Server) lamplighterTiersView(pg *db.DB) (tiersView, error) {
	t, err := loadLamplighterTiers(pg)
	if err != nil {
		return tiersView{}, err
	}
	v := tiersView{Tiers: t, PoolEnabled: s.m.LLMPoolEnabled(), PoolBindFallback: s.m.LLMPoolBindFallback(),
		RepeatLimitDefault: defaultRepeatLimit}
	profiles, err := pg.ListProfiles()
	if err != nil {
		return tiersView{}, err
	}
	for _, p := range profiles {
		if p.IsDefault {
			id := p.ID
			v.ActiveProfileID = &id
		}
	}
	for _, group := range lamplighterTierAgents {
		want := t.profile(group.Tier)
		for _, key := range group.Agents {
			row := tierAgentView{Tier: group.Tier, Key: key}
			if a, err := pg.GetAgentByKey(key); err != nil {
				return tiersView{}, err
			} else if a != nil {
				row.Exists, row.Name, row.BoundProfile = true, a.Name, a.LLMProfileID
			}
			row.MatchesTier = sameOptionalID(row.BoundProfile, want)
			v.Agents = append(v.Agents, row)
		}
	}
	return v, nil
}

// writeLamplighterTiers writes the agent bindings and the fallback switches
// for t. Agents not created yet are skipped (the retester and reporter are
// seeded on demand); saving the tiers again binds them.
func writeLamplighterTiers(pg *db.DB, m *Manager, t lamplighterTiers) error {
	for _, group := range lamplighterTierAgents {
		id := t.profile(group.Tier)
		for _, key := range group.Agents {
			a, err := pg.GetAgentByKey(key)
			if err != nil {
				return err
			}
			if a == nil {
				continue
			}
			if err := pg.SetAgentLLMProfile(key, id); err != nil {
				return fmt.Errorf("bind %s: %w", key, err)
			}
		}
	}
	if !t.Fallback {
		return m.SetLLMPoolBindFallback(false)
	}
	if err := m.SetLLMPoolEnabled(true); err != nil {
		return err
	}
	if err := m.SetLLMPoolBindFallback(true); err != nil {
		return err
	}
	return pg.SetActiveProfile(*t.Frontier)
}

// applyLamplighterTiers writes t, then rebuilds the cached providers the way
// the agent and profile handlers do, so running tasks pick the change up on
// their next round.
func (s *Server) applyLamplighterTiers(pg *db.DB, t lamplighterTiers) error {
	if err := writeLamplighterTiers(pg, s.m, t); err != nil {
		return err
	}
	s.invalidateProfileAgents()
	s.invalidateTaskAgents()
	s.reapplyActiveProfile()
	return nil
}

func (s *Server) lamplighterGetTiers(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	v, err := s.lamplighterTiersView(pg)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, v)
}

func (s *Server) lamplighterPutTiers(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var t lamplighterTiers
	if err := decode(w, r, &t); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := t.validate(); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	for _, tier := range []string{tierFrontier, tierStrong, tierFast} {
		if id := t.profile(tier); id != nil {
			if _, ok := s.loadProfileConfig(*id); !ok {
				writeErr(w, 400, fmt.Sprintf("the %s profile #%d does not exist or is not usable", tier, *id))
				return
			}
		}
	}
	if err := saveLamplighterTiers(pg, t); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := s.applyLamplighterTiers(pg, t); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	v, err := s.lamplighterTiersView(pg)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, v)
}

// registerLamplighterRoutes is Lamplighter's one hook into Handler(); every
// route sits behind requireAuth like ARTEX's own.
func (s *Server) registerLamplighterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/lamplighter/tiers", s.lamplighterGetTiers)
	mux.HandleFunc("PUT /api/lamplighter/tiers", s.lamplighterPutTiers)
	mux.HandleFunc("GET /api/lamplighter/model-addresses", s.lamplighterGetModelAddresses)
	mux.HandleFunc("PUT /api/lamplighter/model-addresses", s.lamplighterPutModelAddresses)
	mux.HandleFunc("POST /api/lamplighter/find-models", s.lamplighterFindModels)
	mux.HandleFunc("POST /api/lamplighter/find-models/profiles", s.lamplighterCreateFoundProfiles)
	mux.HandleFunc("GET /api/lamplighter/hosted-cap", s.lamplighterGetHostedCap)
	mux.HandleFunc("PUT /api/lamplighter/hosted-cap", s.lamplighterPutHostedCap)
	s.registerLamplighterPorchlightRoutes(mux)
}
