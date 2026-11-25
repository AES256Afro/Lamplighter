package config

import (
	"os"
	"testing"
)

func TestApplyLamplighterEnv(t *testing.T) {
	t.Setenv("LAMPLIGHTER_NOISE_PROFILE", "quiet")
	t.Setenv("LAMPLIGHTER_TRUSTED_PROXIES", "10.0.0.0/8")
	t.Setenv("ARTEX_TRUSTED_PROXIES", "192.168.0.0/16")
	t.Setenv("LAMPLIGHTER_PG_PASSWORD", "s3cret")
	t.Setenv("LAMPLIGHTER_CORS_ORIGINS", "*")
	// t.Setenv restores these after the test; the names it sets here start unset.
	for _, k := range []string{"ARTEX_NOISE_PROFILE", "ARTEX_PG_PASSWORD", "ARTEX_CORS_ORIGINS"} {
		t.Setenv(k, "")
		os.Unsetenv(k)
	}
	ApplyLamplighterEnv()
	for k, want := range map[string]string{
		"ARTEX_NOISE_PROFILE":       "quiet",          // copied
		"ARTEX_TRUSTED_PROXIES":     "192.168.0.0/16", // an old name already set wins
		"ARTEX_PG_PASSWORD":         "s3cret",         // copied
		"LAMPLIGHTER_NOISE_PROFILE": "quiet",          // kept
		"LAMPLIGHTER_CORS_ORIGINS":  "*",              // Lamplighter's own settings stay
	} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if _, set := os.LookupEnv("LAMPLIGHTER_PG_PASSWORD"); set {
		t.Error("the LAMPLIGHTER_ copy of a secret is still in the environment")
	}
}
