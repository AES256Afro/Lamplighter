package report

import (
	"fmt"
	"strings"

	"github.com/Autumn-27/artex/db"
)

// Lamplighter: an honest task report (audit milestone M7).

// lamplighterRank orders severities, most severe first. ARTEX looked the
// stored text up as written, and an unknown or capitalised value got 0, the
// rank of critical (audit F-1, D-20). Severity is normalised when a finding is
// recorded now (db.NormalizeSeverity); this also covers rows written before.
func lamplighterRank(severity string) int {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "critical":
		return 0
	case "high":
		return 1
	case "medium":
		return 2
	case "low":
		return 3
	}
	return 4
}

// lamplighterExcludedStatus are the triage states that say a finding is not a
// confirmed vulnerability (audit F-2).
var lamplighterExcludedStatus = map[string]string{
	db.FindingFalsePositive: "false positive",
	db.FindingIgnored:       "ignored",
	db.FindingDuplicate:     "duplicate",
}

type lamplighterExcluded struct {
	Name, Severity, Status string
}

// lamplighterTriage splits the report's findings into those it reports and
// those triage set aside. ARTEX listed every finding node as confirmed,
// including ones marked false positive, ignored or duplicate.
func lamplighterTriage(findings []*db.Node, quality map[int64]db.FindingQuality) (kept []*db.Node, excluded []lamplighterExcluded) {
	for _, n := range findings {
		q, ok := quality[n.ID]
		label, out := lamplighterExcludedStatus[q.Status]
		if !ok || !out {
			kept = append(kept, n)
			continue
		}
		v := parseFinding(n)
		excluded = append(excluded, lamplighterExcluded{Name: nz(v.Name, nz(v.VulnClass, "Uncategorized")), Severity: v.Severity, Status: label})
	}
	return kept, excluded
}

// lamplighterExcludedSection lists the findings triage set aside.
func lamplighterExcludedSection(excluded []lamplighterExcluded) string {
	if len(excluded) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Set aside after triage\n\n")
	b.WriteString("Not counted above: these were marked as not confirmed vulnerabilities.\n\n")
	for _, e := range excluded {
		fmt.Fprintf(&b, "- %s [%s]: %s\n", e.Name, strings.ToUpper(nz(e.Severity, "low")), e.Status)
	}
	b.WriteString("\n")
	return b.String()
}

// lamplighterCodeBlock fences content with more backticks than its longest
// run. Evidence and PoC text come from the target; with a plain ``` fence, a
// ``` in it ended the block and the rest rendered as Markdown (audit F-5).
func lamplighterCodeBlock(content string) string {
	longest, run := 0, 0
	for _, r := range content {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", max(3, longest+1))
	return fence + "\n" + content + "\n" + fence
}
