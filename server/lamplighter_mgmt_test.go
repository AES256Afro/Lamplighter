package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Audit B-17: a JSON route keeps its body cap when the client calls the body
// multipart; an upload route still takes a large multipart body.
func TestLamplighterBodyLimitMultipart(t *testing.T) {
	var read int64
	h := limitRequestBody(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		read, _ = io.Copy(io.Discard, r.Body)
	}))
	big := strings.Repeat("x", decodeMaxBytes+1024)
	for path, wantAll := range map[string]bool{"/api/notify/channels": false, "/api/workspace/upload": true} {
		r := httptest.NewRequest("POST", path, strings.NewReader(big))
		r.Header.Set("Content-Type", "multipart/form-data; boundary=x")
		h.ServeHTTP(httptest.NewRecorder(), r)
		if got := read == int64(len(big)); got != wantAll {
			t.Errorf("%s: read %d of %d bytes", path, read, len(big))
		}
	}
}

// Audit B-19: a failed install keeps the old skill.
func TestLamplighterSwapSkill(t *testing.T) {
	dir := t.TempDir()
	dst := filepath.Join(dir, "recon")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "SKILL.md"), []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := lamplighterSwapSkill(filepath.Join(dir, "missing-tmp"), dst, true); err == nil {
		t.Fatal("a missing new skill was installed")
	}
	if b, err := os.ReadFile(filepath.Join(dst, "SKILL.md")); err != nil || string(b) != "old" {
		t.Fatalf("the old skill was lost: %q, %v", b, err)
	}
	tmp := filepath.Join(dir, "tmp")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "SKILL.md"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := lamplighterSwapSkill(tmp, dst, true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "SKILL.md")); string(b) != "new" {
		t.Errorf("SKILL.md = %q, want new", b)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("left behind: %v", entries)
	}
}
