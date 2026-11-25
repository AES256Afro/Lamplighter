package notify

import "testing"

func TestLamplighterPlaintextAllowed(t *testing.T) {
	for _, c := range []struct {
		host  string
		cfg   map[string]any
		allow bool
	}{
		{"smtp.example.com", map[string]any{}, false},
		{"smtp.example.com", map[string]any{"allow_plaintext": true}, true},
		{"smtp.example.com", map[string]any{"allow_plaintext": "true"}, true},
		{"localhost", map[string]any{}, true},
		{"127.0.0.1", map[string]any{}, true},
		{"::1", map[string]any{}, true},
		{"10.0.0.5", map[string]any{}, false},
	} {
		if got := lamplighterPlaintextAllowed(c.cfg, c.host) == nil; got != c.allow {
			t.Errorf("%s %v: allowed = %v, want %v", c.host, c.cfg, got, c.allow)
		}
	}
}
