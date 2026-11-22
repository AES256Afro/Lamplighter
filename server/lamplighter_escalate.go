package server

// Lamplighter: escalation (docs/LAMPLIGHTER-PLAN.md section 5, item 3).
//
// A worker step that ran on a local tier and wrote nothing back (no fact, asset
// or finding) runs once more, pinned to the frontier tier's profile, and the
// step's activity records why. Two hooks connect it to ARTEX's code:
//
//   - engine.go runIntent calls (*Engine).lamplighterEscalate after the
//     model_error reruns and before the intent's state is settled;
//   - task_llm.go currentFor calls (*taskLLMRuntime).lamplighterOverride first,
//     so the escalated run's calls go to the frontier profile even though the
//     worker agent is bound to a local one.
//
// The escalated run resumes the step's transcript (agent.Worker resumes a
// re-run intent), so the frontier model sees what the local model tried.
//
// A task that has reached the hosted-token cap is not escalated to a hosted
// frontier profile (lamplighter_hostedcap.go); an escalated run that reaches
// the cap has its next call refused by the same gate as every other call.

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/harness"
)

// lamplighterEscalationKey carries the frontier profile id for one escalated run.
type lamplighterEscalationKey struct{}

func withLamplighterEscalation(ctx context.Context, profileID int64) context.Context {
	return context.WithValue(ctx, lamplighterEscalationKey{}, profileID)
}

func lamplighterEscalationFrom(ctx context.Context) (int64, bool) {
	if ctx == nil {
		return 0, false
	}
	id, ok := ctx.Value(lamplighterEscalationKey{}).(int64)
	return id, ok && id > 0
}

// lamplighterOverride resolves the provider for an escalated worker run. ok is
// false outside escalation, for agents other than the worker, and when the
// frontier profile no longer builds; the caller then resolves as ARTEX does.
func (r *taskLLMRuntime) lamplighterOverride(ctx context.Context, sel taskLLMSelection) (taskLLMSelection, bool) {
	if r.agentKey != "worker" {
		return sel, false
	}
	id, ok := lamplighterEscalationFrom(ctx)
	if !ok {
		return sel, false
	}
	prov, cfg, ok := r.s.providerForProfile(id)
	if !ok {
		return sel, false
	}
	sel.provider, sel.retry = prov, cfg.Retry
	sel.healthProfileID = healthIDFor(prov, id)
	return sel, true
}

// escalationInput is everything the rule looks at, gathered by the engine.
type escalationInput struct {
	Tiers         lamplighterTiers
	WorkerProfile *int64 // the worker agent's binding; nil = unbound
	Wrote         agent.WriteCounts
	ChatMessage   bool // a human's message drove the run
	Stopped       bool // paused, cancelled, killed, settling or shutting down
}

// decideEscalation returns the frontier profile to rerun on and the reason to
// record, or ok=false.
func decideEscalation(in escalationInput) (profileID int64, why string, ok bool) {
	t := in.Tiers
	switch {
	case !t.Escalate || t.Frontier == nil:
		return 0, "", false
	case in.WorkerProfile == nil || !t.local(*in.WorkerProfile):
		return 0, "", false // not on a local tier
	case in.Wrote.Total() > 0:
		return 0, "", false // the step produced something
	case in.ChatMessage || in.Stopped:
		return 0, "", false
	}
	return *t.Frontier, fmt.Sprintf("the run on local profile #%d wrote back nothing (%s)", *in.WorkerProfile, in.Wrote), true
}

// lamplighterEscalate applies the rule to a finished worker run and, when it
// holds, runs the step once more on the frontier profile through run. It
// returns the result the engine should settle: the escalated run's, or the
// original one unchanged.
func (e *Engine) lamplighterEscalate(workCtx, taskCtx context.Context, t *Task, name string, intent *db.Node,
	chatMessage bool, reason harness.TerminalReason, wrote agent.WriteCounts, err error,
	emit func(db.Activity), run func(context.Context) (harness.TerminalReason, agent.WriteCounts, error),
) (harness.TerminalReason, agent.WriteCounts, error) {
	if e.m == nil || e.m.pg == nil {
		return reason, wrote, err
	}
	tiers, terr := loadLamplighterTiers(e.m.pg)
	if terr != nil || !tiers.Escalate {
		return reason, wrote, err
	}
	var workerProfile *int64
	if a, aerr := e.m.pg.GetAgentByKey("worker"); aerr == nil && a != nil {
		workerProfile = a.LLMProfileID
	}
	stopped := workCtx.Err() != nil || taskCtx.Err() != nil || e.IsPaused(t.ID) || e.isSettling(t.ID)
	frontier, why, ok := decideEscalation(escalationInput{
		Tiers: tiers, WorkerProfile: workerProfile, Wrote: wrote, ChatMessage: chatMessage, Stopped: stopped,
	})
	if !ok {
		return reason, wrote, err
	}
	if p, perr := e.m.pg.ProfileByID(frontier); perr != nil || p == nil {
		log.Printf("[lamplighter] task %s intent #%d: frontier profile #%d is missing; not escalating", t.ID, intent.ID, frontier)
		return reason, wrote, err
	}
	// Hosted-token cap (lamplighter_hostedcap.go): a frontier profile that is
	// hosted gets no escalation once the task has reached the cap.
	if check, refuse, cerr := hostedCapFor(e.m.pg, t.ID, frontier); cerr != nil {
		log.Printf("[lamplighter] task %s intent #%d: cannot read the hosted-token cap, escalating: %v", t.ID, intent.ID, cerr)
	} else if refuse {
		note := fmt.Sprintf("Lamplighter: not escalated to the frontier tier (profile #%d): %s, but the task has reached the hosted-token cap (%s of %s hosted tokens).",
			frontier, why, groupDigits(check.Tokens), groupDigits(check.Cap))
		meta, _ := json.Marshal(map[string]any{
			"lamplighter":         "escalation_capped",
			"local_profile_id":    *workerProfile,
			"frontier_profile_id": frontier,
			"cap":                 check.Cap,
			"hosted_tokens":       check.Tokens,
		})
		emit(db.Activity{Kind: "text", Summary: note, Detail: note, Metadata: meta})
		log.Printf("[lamplighter] task %s intent #%d (%s): %s", t.ID, intent.ID, name, note)
		return reason, wrote, err
	}
	summary := fmt.Sprintf("Lamplighter: escalated to the frontier tier (profile #%d): %s and ended %s.",
		frontier, why, endedLabel(reason, err))
	meta, _ := json.Marshal(map[string]any{
		"lamplighter":         "escalation",
		"local_profile_id":    *workerProfile,
		"frontier_profile_id": frontier,
		"local_reason":        string(reason),
		"local_error":         errString(err),
		"local_wrote":         map[string]int{"facts": wrote.Facts, "assets": wrote.Assets, "findings": wrote.Findings},
	})
	emit(db.Activity{Kind: "text", Summary: summary, Detail: summary, Metadata: meta})
	log.Printf("[lamplighter] task %s intent #%d (%s): %s", t.ID, intent.ID, name, summary)

	e.BeginLLMCall(t.ID)
	reason2, wrote2, err2 := run(withLamplighterEscalation(workCtx, frontier))
	e.EndLLMCall(t.ID)

	result := fmt.Sprintf("Lamplighter: the escalated run on profile #%d ended %s and wrote back %s.", frontier, endedLabel(reason2, err2), wrote2)
	emit(db.Activity{Kind: "text", Summary: result, Detail: result})
	log.Printf("[lamplighter] task %s intent #%d (%s): %s", t.ID, intent.ID, name, result)
	return reason2, wrote2, err2
}

func endedLabel(reason harness.TerminalReason, err error) string {
	switch {
	case err != nil:
		return "with error: " + err.Error()
	case reason == "":
		return "completed"
	default:
		return string(reason)
	}
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
