package db

import (
	"strings"
	"testing"
)

func lamplighterWhere(t *testing.T, q string) (string, []any, error) {
	t.Helper()
	ast, err := ParseDSL(q)
	if err != nil {
		return "", nil, err
	}
	return buildDSLWhere(ast)
}

// Audit D-13: a negated filter keeps assets that have no value at all.
func TestLamplighterDSLNegationKeepsNulls(t *testing.T) {
	for q, want := range map[string]string{
		"domain!=login":   "domain IS NULL OR domain NOT ILIKE",
		"port!=443":       "port IS DISTINCT FROM",
		"technology!=php": "NOT COALESCE(",
	} {
		where, _, err := lamplighterWhere(t, q)
		if err != nil || !strings.Contains(where, want) {
			t.Errorf("%s: %q, %v; want it to contain %q", q, where, err, want)
		}
	}
}

// Audit D-14: an unknown field is an error, not a silent full-text search; a
// quoted term is still text; % and _ match themselves.
func TestLamplighterDSLUnknownFieldAndWildcards(t *testing.T) {
	if _, _, err := lamplighterWhere(t, "hostname=example.com"); err == nil || !strings.Contains(err.Error(), "unknown field: hostname") {
		t.Errorf("hostname=…: %v, want an unknown-field error", err)
	}
	if _, _, err := lamplighterWhere(t, `"id=5"`); err != nil {
		t.Errorf(`a quoted "id=5" must stay a text search: %v`, err)
	}
	if _, _, err := lamplighterWhere(t, "example"); err != nil {
		t.Errorf("a plain word: %v", err)
	}
	_, args, err := lamplighterWhere(t, "domain=a_b%c")
	if err != nil || len(args) != 1 || args[0] != `%a\_b\%c%` {
		t.Errorf("domain=a_b%%c: args %v, %v; want the wildcards escaped", args, err)
	}
}
