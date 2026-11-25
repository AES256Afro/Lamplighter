package config

import (
	"strings"
	"testing"
)

// Audit B-18: an IPv6 host gets brackets in the DSN.
func TestLamplighterDSNIPv6(t *testing.T) {
	dsn := Database{Host: "fd00::5", Port: 5432, DBName: "artex", User: "artex"}.buildDSN()
	if !strings.Contains(dsn, "@[fd00::5]:5432/") {
		t.Errorf("dsn = %q, want the IPv6 host in brackets", dsn)
	}
	dsn = Database{Host: "db.example", Port: 5432, DBName: "artex", User: "artex"}.buildDSN()
	if !strings.Contains(dsn, "@db.example:5432/") {
		t.Errorf("dsn = %q", dsn)
	}
}
