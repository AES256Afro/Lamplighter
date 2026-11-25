package db

import (
	"database/sql"
	"encoding/json"
)

// Lamplighter: retests survive archiving (audit D-3).
//
// Archiving deletes the task's findings, and finding_retests cascades from
// them, but ARTEX's snapshot did not include it: the verdicts (reproduced,
// fixed), notes and evidence of every retest were gone even after a restore.

// lamplighterArchiveRetestsQuery is the snapshot query for finding_retests.
const lamplighterArchiveRetestsQuery = `SELECT r.* FROM finding_retests r JOIN findings f ON f.id=r.finding_id WHERE f.task_id=$1 ORDER BY r.id`

// lamplighterRestoreRetests inserts the archived retests after their findings.
// A retest whose chat session no longer exists keeps its record without the
// link, and one that was still pending or running is marked stopped: nothing
// runs it after a restore.
func lamplighterRestoreRetests(tx *sql.Tx, raw json.RawMessage) error {
	if rawRowCount(raw) == 0 {
		return nil
	}
	_, err := tx.Exec(`INSERT INTO finding_retests
  (id, finding_id, conversation_id, status, verdict, notes, snapshot, summary, evidence, error, created_at, started_at, finished_at)
SELECT r.id, r.finding_id,
       CASE WHEN EXISTS (SELECT 1 FROM conversations c WHERE c.id = r.conversation_id) THEN r.conversation_id END,
       CASE WHEN r.status IN ('pending','running') THEN 'stopped' ELSE r.status END,
       r.verdict, r.notes, r.snapshot, r.summary, r.evidence,
       CASE WHEN r.status IN ('pending','running') THEN 'stopped when the task was archived' ELSE r.error END,
       r.created_at, r.started_at,
       CASE WHEN r.status IN ('pending','running') THEN COALESCE(r.finished_at, now()) ELSE r.finished_at END
FROM json_populate_recordset(NULL::finding_retests, $1::json) r`, string(raw))
	if err != nil {
		return err
	}
	// The ids came from this sequence, but keep it ahead of them anyway.
	_, err = tx.Exec(`SELECT setval(pg_get_serial_sequence('finding_retests','id'), GREATEST((SELECT COALESCE(MAX(id),0) FROM finding_retests), 1))`)
	return err
}
