package db

import "testing"

func TestNormalizeSeverity(t *testing.T) {
	for in, want := range map[string]string{
		"critical": "critical", "Critical": "critical", " HIGH ": "high", "High": "high",
		"Medium": "medium", "moderate": "medium", "low": "low", "Low": "low",
		"info": "low", "Informational": "low", "": "low", "unknown": "low", "crit": "critical",
	} {
		if got := NormalizeSeverity(in); got != want {
			t.Errorf("NormalizeSeverity(%q) = %q, want %q", in, got, want)
		}
	}
}
