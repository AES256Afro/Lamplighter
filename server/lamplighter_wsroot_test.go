package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// wsResolve resolves rel in root the way the workspace handlers do.
func wsResolve(t *testing.T, root, rel string) confinedPath {
	t.Helper()
	cp, err := resolveWithinRoot(root, rel, true)
	if err != nil {
		t.Fatalf("resolveWithinRoot(%q): %v", rel, err)
	}
	return cp
}

func TestLamplighterWSWriteMkdirRemove(t *testing.T) {
	root := t.TempDir()

	cp := wsResolve(t, root, "a/b/note.txt")
	if err := lamplighterWSWrite(cp, []byte("one")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := lamplighterWSWrite(wsResolve(t, root, "a/b/note.txt"), []byte("2")); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(root, "a", "b", "note.txt"))
	if err != nil || string(got) != "2" {
		t.Fatalf("content = %q, %v; want \"2\"", got, err)
	}

	if err := lamplighterWSMkdir(wsResolve(t, root, "x/y/z")); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if fi, err := os.Stat(filepath.Join(root, "x", "y", "z")); err != nil || !fi.IsDir() {
		t.Fatalf("mkdir did not make x/y/z: %v", err)
	}

	if err := lamplighterWSRemove(wsResolve(t, root, "a")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "a")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a still exists: %v", err)
	}
}

// The executor swaps a checked directory for a symlink before the server acts.
func TestLamplighterWSRefusesSwappedDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink swap needs a Unix file system")
	}
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "victim.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "task", "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(root, "elsewhere")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inside, "victim.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, target := range []string{outside, inside} {
		write := wsResolve(t, root, "task/dir/victim.txt")
		mkdir := wsResolve(t, root, "task/dir/new")
		remove := wsResolve(t, root, "task/dir/victim.txt")

		// The swap, after the check.
		dir := filepath.Join(root, "task", "dir")
		if err := os.Rename(dir, dir+".moved"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, dir); err != nil {
			t.Fatal(err)
		}

		if err := lamplighterWSWrite(write, []byte("overwritten")); err == nil {
			t.Errorf("write followed a swapped directory to %s", target)
		}
		if err := lamplighterWSMkdir(mkdir); err == nil {
			t.Errorf("mkdir followed a swapped directory to %s", target)
		}
		if err := lamplighterWSRemove(remove); err == nil {
			t.Errorf("remove followed a swapped directory to %s", target)
		}
		got, err := os.ReadFile(filepath.Join(target, "victim.txt"))
		if err != nil || string(got) != "keep" {
			t.Errorf("victim in %s = %q, %v; want untouched", target, got, err)
		}
		if _, err := os.Lstat(filepath.Join(target, "new")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("mkdir made a directory in %s", target)
		}

		// Put the directory back for the next target.
		if err := os.Remove(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(dir+".moved", dir); err != nil {
			t.Fatal(err)
		}
	}
}

// The executor swaps the checked file itself for a symlink.
func TestLamplighterWSRefusesSwappedFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink swap needs a Unix file system")
	}
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "victim.txt")
	if err := os.WriteFile(outside, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "report.txt")
	if err := os.WriteFile(file, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	cp := wsResolve(t, root, "report.txt")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, file); err != nil {
		t.Fatal(err)
	}

	if err := lamplighterWSWrite(cp, []byte("overwritten")); err == nil {
		t.Error("write followed a swapped file")
	}
	if got, _ := os.ReadFile(outside); string(got) != "keep" {
		t.Errorf("victim = %q; want untouched", got)
	}

	// Removing it removes the link, not what it points to.
	if err := lamplighterWSRemove(cp); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := os.Lstat(file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("link still exists: %v", err)
	}
	if got, _ := os.ReadFile(outside); string(got) != "keep" {
		t.Errorf("victim after remove = %q; want untouched", got)
	}
}

// A FIFO at the name would block the server's open.
func TestLamplighterWSRefusesNonRegularFile(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "adir"), 0o755); err != nil {
		t.Fatal(err)
	}
	cp := wsResolve(t, root, "adir")
	if err := lamplighterWSWrite(cp, []byte("x")); err == nil {
		t.Error("write accepted a directory as its target")
	}
}

func TestLamplighterConsoleCSP(t *testing.T) {
	handler := (&Server{}).Handler()
	for path, want := range map[string]bool{"/": true, "/settings/": true, "/api/health": false} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		got := false
		for _, v := range res.Result().Header.Values("Content-Security-Policy") {
			if v == lamplighterConsoleCSP {
				got = true
			}
		}
		if got != want {
			t.Errorf("%s: image policy sent = %v, want %v", path, got, want)
		}
	}
}
