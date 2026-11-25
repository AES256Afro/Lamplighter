package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
)

func lamplighterNode(id int64, name, severity, poc string) *db.Node {
	p, _ := json.Marshal(map[string]any{"name": name, "severity": severity, "summary": "s", "evidence": map[string]string{"poc": poc}})
	return &db.Node{ID: id, Kind: db.KindFinding, Payload: p}
}

func TestLamplighterReportTriageRankAndFence(t *testing.T) {
	quality := map[int64]db.FindingQuality{
		1: {FindingMeta: db.FindingMeta{Status: db.FindingConfirmed}},
		2: {FindingMeta: db.FindingMeta{Status: db.FindingFalsePositive}},
		3: {FindingMeta: db.FindingMeta{Status: db.FindingPending}},
		4: {FindingMeta: db.FindingMeta{Status: db.FindingDuplicate}},
	}
	md := Markdown(Input{
		Title: "t", GeneratedAt: time.Now(),
		Findings: []*db.Node{
			lamplighterNode(1, "Medium one", "Medium", "x"),
			lamplighterNode(2, "Not real", "critical", "x"),
			lamplighterNode(3, "High one", "High", "a ``` b\n# not a heading"),
			lamplighterNode(4, "Again", "low", "x"),
		},
		Quality: quality,
	})
	if !strings.Contains(md, "Confirmed findings: **2**") {
		t.Errorf("confirmed count: %s", md)
	}
	if strings.Index(md, "High one") > strings.Index(md, "Medium one") {
		t.Error(`"High" sorted after "Medium"`)
	}
	set := md[strings.Index(md, "## Set aside after triage"):]
	if !strings.Contains(set, "Not real [CRITICAL]: false positive") || !strings.Contains(set, "Again [LOW]: duplicate") {
		t.Errorf("set-aside section: %s", set)
	}
	if !strings.Contains(md, "````\na ``` b\n# not a heading\n````") {
		t.Errorf("the PoC is not fenced past its own backticks: %s", md)
	}
}

func TestLamplighterRank(t *testing.T) {
	for _, c := range []struct {
		s    string
		want int
	}{{"critical", 0}, {"Critical", 0}, {" HIGH", 1}, {"medium", 2}, {"low", 3}, {"info", 4}, {"", 4}} {
		if got := lamplighterRank(c.s); got != c.want {
			t.Errorf("lamplighterRank(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}
