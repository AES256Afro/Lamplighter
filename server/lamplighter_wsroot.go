package server

import (
	"errors"
	"io"
	"io/fs"
	"mime/multipart"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The workspace file manager runs in the server, which is root in the image,
// inside directories the agents' executor user can write. resolveWithinRoot
// checks a path and returns it as a string; an operation that then reopens the
// string by name follows whatever an agent's shell put there in between
// (`mv dir dir2; ln -s / dir`). The helpers below do the operation without
// that gap: they walk the checked path one component at a time from the
// workspace root, holding each directory open (os.Root), and refuse any
// component that is a symlink at the moment it is opened.
//
// cp.realPath has every symlink already resolved, so a symlink met here was
// swapped in after the check.

var errLamplighterWSSwapped = errors.New("path changed while it was being used")

// lamplighterWSSegments returns target's path components below cp.realRoot.
func lamplighterWSSegments(cp confinedPath, target string) ([]string, error) {
	rel, err := filepath.Rel(cp.realRoot, target)
	if err != nil {
		return nil, errPathEscape
	}
	if rel == "." {
		return nil, nil
	}
	segs := strings.Split(rel, string(filepath.Separator))
	for _, seg := range segs {
		if seg == "" || seg == "." || seg == ".." {
			return nil, errPathEscape
		}
	}
	return segs, nil
}

// lamplighterWSOpenDir opens the directory realRoot/segs... without following
// a symlink in any component. With create, missing directories are made.
// The caller closes the returned root.
func lamplighterWSOpenDir(realRoot string, segs []string, create bool) (*os.Root, error) {
	cur, err := os.OpenRoot(realRoot)
	if err != nil {
		return nil, err
	}
	for _, seg := range segs {
		fi, err := cur.Lstat(seg)
		if create && errors.Is(err, fs.ErrNotExist) {
			if mkErr := cur.Mkdir(seg, 0o755); mkErr != nil && !errors.Is(mkErr, fs.ErrExist) {
				cur.Close()
				return nil, mkErr
			}
			fi, err = cur.Lstat(seg)
		}
		if err != nil {
			cur.Close()
			return nil, err
		}
		if !fi.IsDir() {
			// A symlink reports its own mode here, never the directory's.
			cur.Close()
			return nil, errLamplighterWSSwapped
		}
		next, err := cur.OpenRoot(seg)
		if err != nil {
			cur.Close()
			return nil, err
		}
		// OpenRoot follows a symlink that stays inside the root. The directory
		// it opened must be the one Lstat just saw, not a link's target that
		// took its place between the two calls.
		if runtime.GOOS != "windows" {
			nfi, err := next.Stat(".")
			if err != nil || !os.SameFile(fi, nfi) {
				next.Close()
				cur.Close()
				return nil, errLamplighterWSSwapped
			}
		}
		cur.Close()
		cur = next
	}
	return cur, nil
}

// lamplighterWSCreate opens cp.realPath for writing, truncated, creating its
// parent directories. The caller closes the file.
func lamplighterWSCreate(cp confinedPath) (*os.File, error) {
	segs, err := lamplighterWSSegments(cp, cp.realPath)
	if err != nil || len(segs) == 0 {
		return nil, errPathEscape
	}
	base := segs[len(segs)-1]
	parent, err := lamplighterWSOpenDir(cp.realRoot, segs[:len(segs)-1], true)
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	// Only a regular file, or nothing, may be at the name: opening a symlink
	// would write through it, and opening a FIFO would block.
	if fi, err := parent.Lstat(base); err == nil {
		if !fi.Mode().IsRegular() {
			return nil, errLamplighterWSSwapped
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	// No O_TRUNC yet: the file is emptied only once it is known to be the one
	// at this name.
	f, err := parent.OpenFile(base, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	now, err := parent.Lstat(base)
	if err != nil || !now.Mode().IsRegular() || !opened.Mode().IsRegular() ||
		(runtime.GOOS != "windows" && !os.SameFile(opened, now)) {
		f.Close()
		return nil, errLamplighterWSSwapped
	}
	if err := f.Truncate(0); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// lamplighterWSWrite writes content to cp.realPath.
func lamplighterWSWrite(cp confinedPath, content []byte) error {
	f, err := lamplighterWSCreate(cp)
	if err != nil {
		return err
	}
	if _, err := f.Write(content); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// lamplighterWSMkdir makes the directory cp.realPath and its parents.
func lamplighterWSMkdir(cp confinedPath) error {
	segs, err := lamplighterWSSegments(cp, cp.realPath)
	if err != nil || len(segs) == 0 {
		return errPathEscape
	}
	dir, err := lamplighterWSOpenDir(cp.realRoot, segs, true)
	if err != nil {
		return err
	}
	return dir.Close()
}

// lamplighterWSRemove removes cp.entryPath: a symlink as a link, a directory
// with everything beneath it.
func lamplighterWSRemove(cp confinedPath) error {
	segs, err := lamplighterWSSegments(cp, cp.entryPath)
	if err != nil || len(segs) == 0 {
		return errPathEscape
	}
	parent, err := lamplighterWSOpenDir(cp.realRoot, segs[:len(segs)-1], false)
	if err != nil {
		return err
	}
	defer parent.Close()
	return parent.RemoveAll(segs[len(segs)-1])
}

// lamplighterSaveUpload writes an uploaded file to cp.realPath.
func lamplighterSaveUpload(hdr *multipart.FileHeader, cp confinedPath) error {
	src, err := hdr.Open()
	if err != nil {
		return err
	}
	defer src.Close()
	out, err := lamplighterWSCreate(cp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, src); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
