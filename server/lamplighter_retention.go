package server

import (
	"context"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Lamplighter: retention (audit B-16, D-10).
//
// ARTEX deletes none of these, so they grow for as long as the program runs:
// every backend log line, every notification event and delivery, and, when
// recording is on, every LLM call with its full context, credentials in prompts
// included. A pruner deletes rows older than a number of days, once an hour.
// Each kind is set in days by an environment variable; 0 keeps everything.
type lamplighterRetention struct {
	env, table, column, extra string
	defaultDays               int
}

var lamplighterRetentions = []lamplighterRetention{
	{env: "LAMPLIGHTER_RETAIN_SERVER_LOGS_DAYS", table: "server_logs", column: "created_at", defaultDays: 30},
	// Events go once their deliveries are older (ON DELETE CASCADE); a delivery
	// still waiting to be sent is kept.
	{env: "LAMPLIGHTER_RETAIN_NOTIFICATIONS_DAYS", table: "notification_events", column: "created_at", defaultDays: 90,
		extra: ` AND NOT EXISTS (SELECT 1 FROM notification_deliveries d WHERE d.event_id = notification_events.id AND d.state = 'pending')`},
	// Off by default: the records are the transcript of each call, and task
	// archives carry them.
	{env: "LAMPLIGHTER_RETAIN_LLM_RECORDS_DAYS", table: "llm_records", column: "ts", defaultDays: 0},
}

func (r lamplighterRetention) days() int {
	v := strings.TrimSpace(os.Getenv(r.env))
	if v == "" {
		return r.defaultDays
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		log.Printf("[retention] %s=%q is not a whole number of days; using %d", r.env, v, r.defaultDays)
		return r.defaultDays
	}
	return n
}

// lamplighterPrune deletes, for each kind, the rows older than its days, in
// batches so a large first prune does not hold one long transaction.
func (s *Server) lamplighterPrune(ctx context.Context) {
	if s.m == nil || s.m.pg == nil {
		return
	}
	for _, r := range lamplighterRetentions {
		days := r.days()
		if days == 0 {
			continue
		}
		cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
		var total int64
		for ctx.Err() == nil {
			res, err := s.m.pg.ExecContext(ctx, `DELETE FROM `+r.table+` WHERE ctid IN (SELECT ctid FROM `+r.table+
				` WHERE `+r.column+` < $1`+r.extra+` LIMIT 5000)`, cutoff)
			if err != nil {
				log.Printf("[retention] %s: %v", r.table, err)
				break
			}
			n, _ := res.RowsAffected()
			total += n
			if n < 5000 {
				break
			}
		}
		if total > 0 {
			log.Printf("[retention] deleted %d row(s) from %s older than %d day(s)", total, r.table, days)
		}
	}
}

// lamplighterRunRetention prunes a minute after start and then every hour.
func (s *Server) lamplighterRunRetention(ctx context.Context) {
	t := time.NewTimer(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.lamplighterPrune(ctx)
			t.Reset(time.Hour)
		}
	}
}
