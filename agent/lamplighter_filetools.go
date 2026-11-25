package agent

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// Lamplighter: bounded file tools (audit C-7, C-14).
//
// The confined Read, Edit, MultiEdit and Grep tools run inside the server
// process, which hosts every task, and read the whole file with io.ReadAll. A
// file made huge in the working directory (truncate -s 50G f) took the server's
// memory with it. They now refuse a file over lamplighterMaxFileBytes, and Grep
// stops after lamplighterGrepMaxBytes in all. Files are opened non-blocking, so
// a FIFO swapped in between the check and the open fails instead of hanging a
// server goroutine.

const (
	lamplighterMaxFileBytes = 64 << 20  // per file
	lamplighterGrepMaxBytes = 512 << 20 // per Grep call
)

var errLamplighterTooLarge = errors.New("file too large")

// lamplighterReadOpened reads an opened, checked file up to the cap.
func lamplighterReadOpened(f *os.File) ([]byte, error) {
	if fi, err := f.Stat(); err == nil && fi.Size() > lamplighterMaxFileBytes {
		return nil, fmt.Errorf("%w: %d bytes; the file tools read up to %d MiB, so use Bash (head, tail, grep) for this file",
			errLamplighterTooLarge, fi.Size(), lamplighterMaxFileBytes>>20)
	}
	data, err := io.ReadAll(io.LimitReader(f, lamplighterMaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > lamplighterMaxFileBytes {
		return nil, fmt.Errorf("%w: it grew past %d MiB while it was read", errLamplighterTooLarge, lamplighterMaxFileBytes>>20)
	}
	return data, nil
}
