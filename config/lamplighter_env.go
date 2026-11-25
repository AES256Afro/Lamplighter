package config

import (
	"os"
	"strings"
)

// Lamplighter: settings are named LAMPLIGHTER_* (ARTEX names them ARTEX_*).
//
// ApplyLamplighterEnv copies every LAMPLIGHTER_<NAME> in the environment to
// ARTEX_<NAME> when that is not set, so ARTEX's code, which reads the ARTEX_
// names, sees the Lamplighter ones unchanged. An ARTEX_ name already set wins:
// an install that still uses the old names keeps working as it was. It runs
// first thing in main, before anything reads a setting.
//
// For the secrets ARTEX scrubs from the environment once read
// (server/env_scrub.go), the LAMPLIGHTER_ copy is removed here, so that child
// processes see neither name.
func ApplyLamplighterEnv() {
	for _, kv := range os.Environ() {
		key, value, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(key, "LAMPLIGHTER_") {
			continue
		}
		artex := "ARTEX_" + strings.TrimPrefix(key, "LAMPLIGHTER_")
		if _, set := os.LookupEnv(artex); !set {
			_ = os.Setenv(artex, value)
		}
		if LamplighterSecretEnv[artex] {
			_ = os.Unsetenv(key)
		}
	}
}

// LamplighterSecretEnv are the ARTEX_ names of the settings that hold secrets.
var LamplighterSecretEnv = map[string]bool{
	"ARTEX_PG_DSN": true, "ARTEX_PG_PASSWORD": true, "ARTEX_SECRET_KEY": true,
	"ARTEX_LLM_PROXY": true, "ARTEX_LLM_BASE_URL": true,
	"ARTEX_ARCHIVE_S3_ACCESS_KEY_ID": true, "ARTEX_ARCHIVE_S3_SECRET_ACCESS_KEY": true, "ARTEX_ARCHIVE_S3_SESSION_TOKEN": true,
}
