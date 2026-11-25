package server

import (
	"context"
	"testing"
	"time"
)

// The pruner deletes server log rows past their days and keeps the rest.
// Needs PostgreSQL.
func TestLamplighterRetentionPrunesLogs(t *testing.T) {
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		t.Skipf("PostgreSQL unavailable: %v", err)
	}
	t.Cleanup(func() { _ = m.Close() })
	if m.pg == nil {
		t.Skip("PostgreSQL unavailable")
	}
	s := &Server{m: m}
	old, recent := "lamplighter-retention-old", "lamplighter-retention-recent"
	t.Cleanup(func() { _, _ = m.pg.Exec(`DELETE FROM server_logs WHERE tag IN ($1,$2)`, old, recent) })
	if _, err := m.pg.Exec(`INSERT INTO server_logs(created_at, tag, text) VALUES ($1,$2,'x'), (now(),$3,'y')`,
		time.Now().Add(-40*24*time.Hour), old, recent); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LAMPLIGHTER_RETAIN_SERVER_LOGS_DAYS", "30")
	t.Setenv("LAMPLIGHTER_RETAIN_NOTIFICATIONS_DAYS", "0")
	s.lamplighterPrune(context.Background())
	var nOld, nRecent int
	_ = m.pg.QueryRow(`SELECT count(*) FROM server_logs WHERE tag=$1`, old).Scan(&nOld)
	_ = m.pg.QueryRow(`SELECT count(*) FROM server_logs WHERE tag=$1`, recent).Scan(&nRecent)
	if nOld != 0 || nRecent != 1 {
		t.Errorf("after pruning: %d old and %d recent rows, want 0 and 1", nOld, nRecent)
	}
}

func TestLamplighterRetentionDays(t *testing.T) {
	r := lamplighterRetention{env: "LAMPLIGHTER_TEST_DAYS", defaultDays: 30}
	for v, want := range map[string]int{"": 30, "7": 7, "0": 0, "-1": 30, "x": 30} {
		t.Setenv("LAMPLIGHTER_TEST_DAYS", v)
		if got := r.days(); got != want {
			t.Errorf("%q: %d, want %d", v, got, want)
		}
	}
}
