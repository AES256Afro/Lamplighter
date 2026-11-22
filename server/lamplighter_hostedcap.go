package server

// Lamplighter: hosted-token cap (docs/LAMPLIGHTER.md, "Hosted-token cap").
//
// ARTEX's run budget (ARTEX_TASK_BUDGET_TOKENS, agent/budget.go) counts every
// token in a task, so local workers use it up. This cap counts only calls
// served by hosted profiles: those in the anthropic, openai and
// openai-responses formats. Calls to ollama-format profiles (local servers)
// are neither counted nor refused.
//
// Counting reads ARTEX's llm_usage ledger: llmrec.Recorder wraps every
// profile's provider and writes one row per call with the profile's name, so a
// row's profile_name says which profile served the call, including a failover
// pool member. A task's hosted tokens are input plus output of its rows whose
// profile_name is a hosted profile, the same sum ARTEX's budget uses.
//
// One hook connects it to ARTEX's code: task_llm.go streamHooks passes every
// provider selection through (*taskLLMRuntime).lamplighterHostedGate, which
// runs before each planner, goals, main agent and worker call. Escalation
// checks the cap before it starts (lamplighter_escalate.go).

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/llmpool"
)

// settingLamplighterHostedCap is the settings row holding the cap: hosted
// tokens per task as a decimal number; 0 or no row is off.
const settingLamplighterHostedCap = "lamplighter_hosted_tokens_per_task"

// hostedFormats are the profile formats whose calls count against the cap.
// The fourth format ARTEX has, ollama, is the keyless one used for LM Studio,
// Ollama and other local servers.
var hostedFormats = []string{"anthropic", "openai", "openai-responses"}

func hostedFormat(format string) bool {
	for _, f := range hostedFormats {
		if format == f {
			return true
		}
	}
	return false
}

// hostedSpendSQL sums a task's llm_usage rows served by profiles that are in a
// hosted format now. Profile names are unique (llm_profiles.name UNIQUE).
var hostedSpendSQL = `SELECT COALESCE(SUM(input_tokens + output_tokens), 0), COUNT(*)
FROM llm_usage
WHERE task_id = $1
  AND profile_name IN (SELECT name FROM llm_profiles WHERE format IN ('` + strings.Join(hostedFormats, "', '") + `'))`

// hostedSpend returns the task's hosted tokens (input plus output) and the
// number of calls they came from.
func hostedSpend(pg *db.DB, taskID string) (tokens, calls int64, err error) {
	err = pg.QueryRow(hostedSpendSQL, taskID).Scan(&tokens, &calls)
	return tokens, calls, err
}

func loadHostedCap(pg *db.DB) (int64, error) {
	raw, ok, err := pg.GetSetting(settingLamplighterHostedCap)
	if err != nil || !ok || strings.TrimSpace(raw) == "" {
		return 0, err
	}
	n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", settingLamplighterHostedCap, err)
	}
	return max(n, 0), nil
}

func saveHostedCap(pg *db.DB, n int64) error {
	return pg.SetSetting(settingLamplighterHostedCap, strconv.FormatInt(n, 10))
}

// hostedCapCheck is one reading of a task against the cap.
type hostedCapCheck struct {
	Cap    int64 // tokens per task; 0 = off
	Tokens int64 // hosted tokens the task has used
	Calls  int64 // hosted calls they came from
}

func (c hostedCapCheck) reached() bool { return c.Cap > 0 && c.Tokens >= c.Cap }

// checkHostedCap reads the cap and, when it is on, the task's hosted spend.
func checkHostedCap(pg *db.DB, taskID string) (hostedCapCheck, error) {
	var c hostedCapCheck
	var err error
	if c.Cap, err = loadHostedCap(pg); err != nil || c.Cap == 0 {
		return c, err
	}
	c.Tokens, c.Calls, err = hostedSpend(pg, taskID)
	return c, err
}

// profileFormat returns a profile's name and format without reading its key.
// ok is false when the profile does not exist.
func profileFormat(pg *db.DB, id int64) (name, format string, ok bool, err error) {
	err = pg.QueryRow(`SELECT name, format FROM llm_profiles WHERE id = $1`, id).Scan(&name, &format)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", false, nil
	}
	return name, format, err == nil, err
}

// hostedCapFor reports whether a call by taskID on profile id must be refused:
// the profile is hosted and the task has reached the cap. It is what
// escalation asks before it starts.
func hostedCapFor(pg *db.DB, taskID string, id int64) (check hostedCapCheck, refuse bool, err error) {
	if check.Cap, err = loadHostedCap(pg); err != nil || check.Cap == 0 {
		return check, false, err
	}
	_, format, ok, err := profileFormat(pg, id)
	if err != nil || !ok || !hostedFormat(format) {
		return check, false, err
	}
	if check.Tokens, check.Calls, err = hostedSpend(pg, taskID); err != nil {
		return check, false, err
	}
	return check, check.reached(), nil
}

// hostedCapError is the refusal of one call. streamTaskLLM and
// completeTaskLLM return it before any provider is called, so it never counts
// as a provider failure: no same-provider retry, no breaker trip, no chain
// advance. It travels inside taskLLMError, so a worker step that gets it is not
// rerun as a model_error (retryableWorkerModelError).
type hostedCapError struct {
	TaskID  string
	Profile string // "name (#id)"
	Check   hostedCapCheck
}

func (e *hostedCapError) Error() string {
	return fmt.Sprintf("Lamplighter: hosted-token cap reached: task %s has used %s of %s hosted tokens, so the call to hosted profile %s was not sent",
		e.TaskID, groupDigits(e.Check.Tokens), groupDigits(e.Check.Cap), e.Profile)
}

// lamplighterHostedGate is the hook in streamHooks: it receives currentFor's
// selection and, once the task has reached the cap, refuses a selection on a
// hosted profile. A failover pool is rebuilt without its hosted members, so
// its local members still serve the call; a pool of hosted members only is
// refused. A selection with no profile (an environment-only configuration)
// passes. A database error lets the call through and is logged, as ARTEX's
// budget does when it cannot read llm_usage.
func (r *taskLLMRuntime) lamplighterHostedGate(sel taskLLMSelection, err error) (taskLLMSelection, error) {
	if err != nil || r == nil || r.s == nil || r.s.m == nil || r.s.m.pg == nil {
		return sel, err
	}
	pg := r.s.m.pg
	capTokens, cerr := loadHostedCap(pg)
	if cerr != nil {
		log.Printf("[lamplighter] task %s: cannot read the hosted-token cap, call allowed: %v", r.taskID, cerr)
		return sel, nil
	}
	if capTokens == 0 {
		return sel, nil
	}

	if pool, ok := sel.provider.(*llmpool.Pool); ok {
		local, hosted := splitPoolMembers(pool.Members())
		if len(hosted) == 0 {
			return sel, nil
		}
		check, ok := r.hostedCheck(pg)
		if !ok || !check.reached() {
			return sel, nil
		}
		r.noteHostedCap(sel.task, check)
		if len(local) == 0 {
			return sel, r.refuseHosted(check, fmt.Sprintf("%s (#%d)", hosted[0].Name, hosted[0].ID))
		}
		log.Printf("[lamplighter] task %s: hosted-token cap reached (%s of %s); agent %s's failover chain skips %d hosted profile(s)",
			r.taskID, groupDigits(check.Tokens), groupDigits(check.Cap), r.agentKey, len(hosted))
		sel.provider = llmpool.New(local, r.s.llmHealth)
		return sel, nil
	}

	id := sel.healthProfileID
	if id == 0 {
		id = sel.profileID
	}
	if id == 0 {
		return sel, nil // no profile: an environment-only configuration
	}
	name, format, ok, ferr := profileFormat(pg, id)
	if ferr != nil {
		log.Printf("[lamplighter] task %s: cannot read profile #%d, call allowed: %v", r.taskID, id, ferr)
		return sel, nil
	}
	if !ok || !hostedFormat(format) {
		return sel, nil
	}
	check, ok := r.hostedCheck(pg)
	if !ok || !check.reached() {
		return sel, nil
	}
	r.noteHostedCap(sel.task, check)
	return sel, r.refuseHosted(check, fmt.Sprintf("%s (#%d)", name, id))
}

// hostedCheck reads the task's spend; ok is false (and the call allowed) when
// the database cannot be read.
func (r *taskLLMRuntime) hostedCheck(pg *db.DB) (hostedCapCheck, bool) {
	check, err := checkHostedCap(pg, r.taskID)
	if err != nil {
		log.Printf("[lamplighter] task %s: cannot read hosted tokens from llm_usage, call allowed: %v", r.taskID, err)
		return check, false
	}
	return check, true
}

func (r *taskLLMRuntime) refuseHosted(check hostedCapCheck, profile string) error {
	cause := &hostedCapError{TaskID: r.taskID, Profile: profile, Check: check}
	log.Printf("[lamplighter] task %s: refused a call by agent %s: %v", r.taskID, r.agentKey, cause)
	return &taskLLMError{taskID: r.taskID, cause: cause}
}

func splitPoolMembers(members []*llmpool.Member) (local, hosted []*llmpool.Member) {
	for _, m := range members {
		if hostedFormat(m.Format) {
			hosted = append(hosted, m)
		} else {
			local = append(local, m)
		}
	}
	return local, hosted
}

// hostedCapNotes remembers, per task id, the cap its note was written for, so
// a task gets one note each time it reaches a cap (again after the cap is
// raised and reached, and once after a restart).
var hostedCapNotes sync.Map // task id -> int64

// noteHostedCap writes the task's activity note the first time a call is
// refused or redirected at this cap.
func (r *taskLLMRuntime) noteHostedCap(t *Task, check hostedCapCheck) {
	if t == nil || r.s.engine == nil {
		return
	}
	if prev, loaded := hostedCapNotes.Swap(r.taskID, check.Cap); loaded && prev.(int64) == check.Cap {
		return
	}
	summary := fmt.Sprintf("Lamplighter: hosted-token cap reached (%s of %s hosted tokens).",
		groupDigits(check.Tokens), groupDigits(check.Cap))
	formats := strings.Join(hostedFormats[:len(hostedFormats)-1], ", ") + " or " + hostedFormats[len(hostedFormats)-1]
	detail := fmt.Sprintf("This task has used %s hosted tokens (input plus output) in %s calls to profiles in the %s format; the cap is %s per task. "+
		"From here on, its calls to hosted profiles are refused, escalation included, and a failover chain skips its hosted profiles. "+
		"Calls to local profiles continue. Raising the cap on System > Model tiers lets the next call through.",
		groupDigits(check.Tokens), groupDigits(check.Calls), formats, groupDigits(check.Cap))
	meta, _ := json.Marshal(map[string]any{
		"lamplighter":    "hosted_cap",
		"cap":            check.Cap,
		"hosted_tokens":  check.Tokens,
		"hosted_calls":   check.Calls,
		"hosted_formats": hostedFormats,
		"first_refused":  r.agentKey,
	})
	r.s.engine.emitActivity(t, db.Activity{Worker: "system", Kind: "text", Summary: summary, Detail: detail, Metadata: meta})
	log.Printf("[lamplighter] task %s: %s", r.taskID, summary)
}

// groupDigits writes n with commas between thousands: 1314427 -> 1,314,427.
func groupDigits(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// hostedCapView is what the Model tiers page reads and writes.
type hostedCapView struct {
	TokensPerTask int64    `json:"tokens_per_task"`
	HostedFormats []string `json:"hosted_formats"`
}

func (s *Server) lamplighterGetHostedCap(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	n, err := loadHostedCap(pg)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, hostedCapView{TokensPerTask: n, HostedFormats: hostedFormats})
}

func (s *Server) lamplighterPutHostedCap(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var v struct {
		TokensPerTask *int64 `json:"tokens_per_task"`
	}
	if err := decode(w, r, &v); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if v.TokensPerTask == nil || *v.TokensPerTask < 0 {
		writeErr(w, 400, "tokens_per_task must be a whole number, 0 or more (0 turns the cap off)")
		return
	}
	if err := saveHostedCap(pg, *v.TokensPerTask); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, hostedCapView{TokensPerTask: *v.TokensPerTask, HostedFormats: hostedFormats})
}
