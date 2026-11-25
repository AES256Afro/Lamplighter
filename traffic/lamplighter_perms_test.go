package traffic

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOpenRestrictsIndex(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX file permissions not enforced on Windows")
	}
	dir := t.TempDir()
	indexDir := filepath.Join(dir, "_index")
	// An index directory an earlier version made world-readable.
	if err := os.MkdirAll(indexDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(indexDir, 0o755); err != nil {
		t.Fatal(err)
	}

	tr, err := Open(dir, "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Close()

	info, err := os.Stat(indexDir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o700 {
		t.Fatalf("index directory mode %o, want 0700", info.Mode().Perm())
	}
	db, err := os.Stat(filepath.Join(indexDir, "index.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if db.Mode().Perm() != 0o600 {
		t.Fatalf("index.sqlite mode %o, want 0600", db.Mode().Perm())
	}
}
