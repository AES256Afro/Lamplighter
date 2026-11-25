package server

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// lamplighterUploadRoute reports whether a route takes a multipart upload
// larger than the JSON body cap. ARTEX exempted any request that said it was
// multipart, so about 30 JSON handlers that decode r.Body directly read an
// unbounded body when a client sent that Content-Type (audit B-17).
func lamplighterUploadRoute(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return false
	}
	switch r.URL.Path {
	case "/api/workspace/upload", "/api/chat/upload", "/api/skills/upload":
		return true
	}
	return false
}

// lamplighterSwapSkill puts the extracted skill in tmp at dst. With overwrite,
// an existing skill is renamed aside first and put back if the rename of the
// new one fails; ARTEX deleted it first, so a failed rename lost both.
func lamplighterSwapSkill(tmp, dst string, overwrite bool) error {
	aside := ""
	if overwrite {
		if _, err := os.Lstat(dst); err == nil {
			aside = fmt.Sprintf("%s.replaced-%d", dst, time.Now().UnixNano())
			if err := os.Rename(dst, aside); err != nil {
				return err
			}
		}
	}
	if err := os.Rename(tmp, dst); err != nil {
		if aside != "" {
			_ = os.Rename(aside, dst)
		}
		return err
	}
	if aside != "" {
		_ = os.RemoveAll(aside)
	}
	return nil
}
