package server

import (
	"github.com/Autumn-27/artex/db"
)

// Lamplighter: the task report's inputs (audit F-3, F-4).

// lamplighterReportFindings reads every finding node of the task, a page at a
// time. ARTEX read the newest 1000 and ignored a failed read, which rendered
// "No vulnerabilities confirmed" in place of the error.
func lamplighterReportFindings(store *db.ExplorationStore) ([]*db.Node, error) {
	var all []*db.Node
	var before int64
	for {
		page, more, err := store.ListByKindPage(db.KindFinding, before, 500)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if !more || len(page) == 0 {
			return all, nil
		}
		before = page[len(page)-1].ID
	}
}

// lamplighterTaskAssetCounts counts the task's own assets by type. ARTEX
// counted every asset on the platform, so one client's report showed how many
// assets the other engagements had, and it read up to 100,000 full rows per
// type to do it.
func lamplighterTaskAssetCounts(pg *db.DB, taskID int64) (map[string]int, error) {
	counts := map[string]int{}
	if pg == nil || taskID <= 0 {
		return counts, nil
	}
	rows, err := pg.Query(`SELECT type, count(*) FROM assets WHERE task_ids @> ARRAY[$1]::bigint[] GROUP BY type`, taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var typ string
		var n int
		if err := rows.Scan(&typ, &n); err != nil {
			return nil, err
		}
		counts[typ] = n
	}
	return counts, rows.Err()
}
