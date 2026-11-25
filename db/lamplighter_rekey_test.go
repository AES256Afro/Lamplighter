package db

import (
	"encoding/base64"
	"strings"
	"testing"
)

// A changed secret key, with the old one named as previous, re-seals the
// stored secrets instead of refusing to start.
func TestLamplighterRekey(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	t.Cleanup(func() { d.Close() })
	r := secretFixture(t, d, false)
	oldKey := base64.StdEncoding.EncodeToString(testSecretKey)
	newKey := base64.StdEncoding.EncodeToString([]byte("lamplighter-rekey-test-key-32byt"))
	// Whatever happens below, the shared test database ends up sealed under
	// testSecretKey again, as the other tests expect.
	defer func() {
		t.Setenv(secretKeyEnv, oldKey)
		t.Setenv(lamplighterPreviousKeyEnv, newKey)
		if err := d.InitSecrets(t.TempDir()); err != nil {
			t.Errorf("rekey back to the test key: %v", err)
		}
	}()

	t.Setenv(secretKeyEnv, oldKey)
	if err := d.InitSecrets(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	before := rawSecrets(t, d, r)

	// The new key alone: ARTEX's refusal, unchanged.
	t.Setenv(secretKeyEnv, newKey)
	if err := d.InitSecrets(t.TempDir()); err == nil || !strings.Contains(err.Error(), "secret key check") {
		t.Fatalf("want the wrong-key refusal without a previous key, got %v", err)
	}

	// A previous key that is not the one that sealed the data: refused, and
	// nothing rewritten.
	t.Setenv(lamplighterPreviousKeyEnv, base64.StdEncoding.EncodeToString([]byte("ffffffffffffffffffffffffffffffff")))
	if err := d.InitSecrets(t.TempDir()); err == nil || !strings.Contains(err.Error(), "sealed under neither") {
		t.Fatalf("want a refusal for a wrong previous key, got %v", err)
	}
	if rawSecrets(t, d, r) != before {
		t.Fatal("a failed rekey rewrote stored values")
	}

	// The real previous key: startup succeeds, every value is sealed anew and
	// reads back as before.
	t.Setenv(lamplighterPreviousKeyEnv, oldKey)
	if err := d.InitSecrets(t.TempDir()); err != nil {
		t.Fatalf("rekey: %v", err)
	}
	after := rawSecrets(t, d, r)
	if after == before {
		t.Fatal("rekey left the ciphertexts as they were")
	}
	assertPlainReads(t, d, r)

	// Again with the previous key still set: nothing left to do.
	if err := d.InitSecrets(t.TempDir()); err != nil || rawSecrets(t, d, r) != after {
		t.Fatalf("a second start must leave the ciphertexts untouched (%v)", err)
	}

	// A malformed previous key is named in the error.
	t.Setenv(lamplighterPreviousKeyEnv, "not-a-key")
	if err := d.InitSecrets(t.TempDir()); err == nil || !strings.Contains(err.Error(), lamplighterPreviousKeyEnv) {
		t.Fatalf("want an error naming %s, got %v", lamplighterPreviousKeyEnv, err)
	}
}
