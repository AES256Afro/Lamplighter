package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strings"
)

// lamplighterPreviousKeyEnv names the key that sealed the stored secrets before
// the current one. ARTEX refuses to start when a sealed value does not open
// under its key, and it knows one key, so a changed secret.key stopped the
// whole program, the pages for re-entering the secrets included. With this
// set, startup opens such values under the previous key and seals them again
// under the current one. Remove it once a start has logged the count.
const lamplighterPreviousKeyEnv = "LAMPLIGHTER_SECRET_KEY_PREVIOUS"

// lamplighterRekey re-seals, under box, every stored secret that opens only
// under the previous key. It runs inside InitSecrets, under the schema
// advisory lock and before the key check. A value that opens under neither
// key is an error: nothing is dropped.
func lamplighterRekey(ctx context.Context, conn *sql.Conn, box *secretBox) error {
	raw := strings.TrimSpace(os.Getenv(lamplighterPreviousKeyEnv))
	if raw == "" {
		return nil
	}
	prevKey, err := parseSecretKey(raw)
	if err != nil {
		return fmt.Errorf("%s %w", lamplighterPreviousKeyEnv, err)
	}
	prev, err := newSecretBox(prevKey)
	if err != nil {
		return err
	}
	total := 0
	for _, c := range secretColumns {
		var ids []any
		var olds, news []string
		rows, err := conn.QueryContext(ctx, `SELECT `+c.idCol()+`, `+c.col+`::text FROM `+c.table+` WHERE `+c.col+` IS NOT NULL`+c.rowFilter())
		if err != nil {
			return err
		}
		for rows.Next() {
			var id any
			var old string
			if err = rows.Scan(&id, &old); err != nil {
				break
			}
			if !isSealed(c, old) {
				continue
			}
			if _, openErr := box.open(c, old); openErr == nil {
				continue
			}
			plain, openErr := prev.open(c, old)
			if openErr != nil {
				err = fmt.Errorf("rekey %s id=%v: sealed under neither the current key nor %s", c.aad(), id, lamplighterPreviousKeyEnv)
				break
			}
			nv, sealErr := box.seal(c, plain)
			if sealErr != nil {
				err = fmt.Errorf("rekey %s id=%v: %w", c.aad(), id, sealErr)
				break
			}
			ids, olds, news = append(ids, id), append(olds, old), append(news, nv)
		}
		rows.Close()
		if err == nil {
			err = rows.Err()
		}
		if err != nil {
			return err
		}
		cast := ""
		if c.json {
			cast = "::jsonb"
		}
		for i, id := range ids {
			res, err := conn.ExecContext(ctx, `UPDATE `+c.table+` SET `+c.col+`=$1`+cast+` WHERE `+c.idCol()+`=$2 AND `+c.col+`::text=$3`, news[i], id, olds[i])
			if err != nil {
				return fmt.Errorf("rekey %s id=%v: %w", c.aad(), id, err)
			}
			if n, _ := res.RowsAffected(); n > 0 {
				total++
			}
		}
	}
	log.Printf("[secrets] %s is set: re-sealed %d value(s) under the current key; remove it once this reads 0", lamplighterPreviousKeyEnv, total)
	return nil
}
