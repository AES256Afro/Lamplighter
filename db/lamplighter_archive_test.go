package db

import (
	"bytes"
	"testing"
	"time"
)

// Audit D-3: a task's retests survive archiving and restoring it. A retest
// that was still running comes back stopped. Needs PostgreSQL.
func TestLamplighterArchiveKeepsRetests(t *testing.T) {
	d, err := Open(testDSN(t))
	if err != nil {
		SkipPGUnavailable(t, err)
	}
	defer d.Close()
	if err := d.EnsureLLMRecordsTable(); err != nil {
		t.Fatal(err)
	}
	if err := d.EnsureLLMUsageTable(); err != nil {
		t.Fatal(err)
	}
	task, err := d.CreateTaskWithOptions("archive retests", "keep retests", TaskCreateOptions{Name: "retest task"})
	if err != nil {
		t.Fatal(err)
	}
	var findingID int64
	defer func() {
		_, _ = d.DeleteFindingsByTask(task.ID)
		_, _ = d.Exec(`DELETE FROM task_archives WHERE task_id=$1`, task.ID)
		_ = d.DeleteTask(task.ID)
	}()
	if err := d.SetPaused(task.ID, true); err != nil {
		t.Fatal(err)
	}
	store := d.Exploration(task.ExplorationID)
	nodeID, err := store.AddNode(KindFinding, map[string]any{"name": "retested"}, 1, "confirmed", "worker", nil)
	if err != nil {
		t.Fatal(err)
	}
	if findingID, err = d.AddFinding(task.ID, nodeID, "xss", "retested", SeverityHigh, "summary", "evidence", "worker", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO finding_retests(finding_id,status,verdict,notes,snapshot,summary,evidence,finished_at)
VALUES ($1,'completed','reproduced','still there','{}','confirmed again','GET / 200',now()),
       ($1,'running','','', '{}','','',NULL)`, findingID); err != nil {
		t.Fatal(err)
	}

	archive, err := d.QueueTaskArchive(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := d.ClaimTaskArchiveJob(t.Context()); err != nil || claimed == nil {
		t.Fatalf("claim = %+v, %v", claimed, err)
	}
	var llmRecords bytes.Buffer
	snapshot, err := d.SnapshotTaskArchiveWithLLMRecords(task.ID, &llmRecords)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.DataCounts["finding_retests"] != 2 {
		t.Fatalf("snapshot holds %d retests, want 2", snapshot.DataCounts["finding_retests"])
	}
	if err := d.CompleteTaskArchive(archive.ID, snapshot, "/tmp/test-retests.tar.zst", "abc", 100, 50); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := d.QueryRow(`SELECT count(*) FROM finding_retests WHERE finding_id=$1`, findingID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after archiving: %d retests in the hot database, %v", n, err)
	}

	if _, err := d.QueueTaskArchiveRestore(archive.ID); err != nil {
		t.Fatal(err)
	}
	if claimed, err := d.ClaimTaskArchiveJob(t.Context()); err != nil || claimed == nil || claimed.State != Restoring {
		t.Fatalf("restore claim = %+v, %v", claimed, err)
	}
	if _, err := d.RestoreTaskArchiveWithLLMRecords(archive.ID, snapshot, int64((10 * time.Minute).Seconds()), bytes.NewReader(llmRecords.Bytes())); err != nil {
		t.Fatal(err)
	}
	rows, err := d.Query(`SELECT status, verdict, notes, error FROM finding_retests WHERE finding_id=$1 ORDER BY id`, findingID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got [][4]string
	for rows.Next() {
		var r [4]string
		if err := rows.Scan(&r[0], &r[1], &r[2], &r[3]); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	if len(got) != 2 {
		t.Fatalf("restored %d retests, want 2: %v", len(got), got)
	}
	if got[0] != [4]string{"completed", "reproduced", "still there", ""} {
		t.Errorf("finished retest = %v", got[0])
	}
	if got[1][0] != "stopped" || got[1][3] != "stopped when the task was archived" {
		t.Errorf("running retest = %v, want stopped", got[1])
	}
	// A new retest still gets a fresh id.
	if _, err := d.Exec(`INSERT INTO finding_retests(finding_id,status,snapshot) VALUES ($1,'pending','{}')`, findingID); err != nil {
		t.Fatalf("a new retest after the restore: %v", err)
	}
}
