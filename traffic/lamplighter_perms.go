package traffic

import (
	"log"
	"os"
	"path/filepath"
)

// lamplighterTightenIndexPerms restricts the SQLite index to the server's own
// user. The index keeps every recorded request and response head, Cookie and
// Authorization included, for every task. ARTEX restricts the blob store and
// the CA key but made this directory 0755 and left the files to the umask, so
// the agents' executor user could read all of it. Nothing but this process
// opens the index.
func lamplighterTightenIndexPerms(indexDir string) {
	if err := os.Chmod(indexDir, 0o700); err != nil {
		log.Printf("[traffic] failed to restrict the index directory %s: %v", indexDir, err)
	}
	entries, err := os.ReadDir(indexDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			continue
		}
		p := filepath.Join(indexDir, e.Name())
		if err := os.Chmod(p, 0o600); err != nil {
			log.Printf("[traffic] failed to restrict %s: %v", p, err)
		}
	}
}
