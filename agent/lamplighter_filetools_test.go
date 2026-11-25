package agent

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// Audit C-7: a file past the cap is refused, without reading it.
func TestLamplighterReadRefusesHugeFile(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "huge"))
	if err != nil {
		t.Fatal(err)
	}
	// Sparse: no disk space is used.
	if err := f.Truncate(lamplighterMaxFileBytes + 1); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if err := os.WriteFile(filepath.Join(dir, "small"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	w := &workRoot{Root: r, dir: dir}
	if _, err := w.readFile("huge"); !errors.Is(err, errLamplighterTooLarge) {
		t.Errorf("huge file: %v, want the size refusal", err)
	}
	if data, err := w.readFile("small"); err != nil || string(data) != "ok" {
		t.Errorf("small file: %q, %v", data, err)
	}
}

// Audit C-14: a FIFO in place of a file fails at once instead of blocking.
func TestLamplighterReadDoesNotBlockOnFIFO(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no FIFOs")
	}
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, "pipe"), 0o644); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	w := &workRoot{Root: r, dir: dir}
	done := make(chan error, 1)
	go func() { _, err := w.readFile("pipe"); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a FIFO was read as a file")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("reading a FIFO blocked")
	}
}
