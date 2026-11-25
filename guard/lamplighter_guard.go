package guard

import (
	"context"

	"github.com/Autumn-27/norma/hook"

	"github.com/Autumn-27/artex/intercept"
)

// lamplighterTargetOnly applies the operator's deny rules to the target-only
// guard of the planner and the main agent (intercept.LamplighterMatchTargetOnly).
// done reports that the call is decided: blocked, or refused at the approval.
func (g *Guard) lamplighterTargetOnly(ctx context.Context, ev hook.Event, cmd string) (hook.Result, bool) {
	dec, ok := g.interceptor.LamplighterMatchTargetOnly(ev.ToolName, ev.Input)
	if !ok {
		return hook.Result{}, false
	}
	ctx = intercept.WithCall(ctx, ev.ToolName, ev.Input)
	convID := intercept.ConvIDFromContext(ctx)
	if dec.Action == "deny" {
		g.interceptor.Log(ctx, convID, dec, ev.ToolName, ev.Input, "denied")
		return g.block(ev.ToolName, systemBlockMessage(dec.Message), cmd), true
	}
	if ctx.Err() != nil {
		return g.block(ev.ToolName, systemBlockMessage("work cancelled; platform safety controls blocked execution"), cmd), true
	}
	if !g.interceptor.HandleAsk(ctx, convID, dec, ev.ToolName, ev.Input) {
		return g.block(ev.ToolName, systemBlockMessage("manual approval not granted (user rejected or approval timed out)"), cmd), true
	}
	return hook.Result{}, false
}
