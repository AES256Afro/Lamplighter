package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/notify"
)

// lamplighterHostedProfile reports whether calls to a profile count against
// the hosted-token cap: a hosted format (anthropic, openai, openai-responses)
// at an address that is not this machine or a private network. ARTEX's form
// creates profiles as openai, the format LM Studio speaks (docs/LAMPLIGHTER.md,
// patch 8), so a local server reached that way was counted as hosted and
// refused at the cap (audit E-3). An empty address is the vendor's own
// endpoint, so hosted.
func lamplighterHostedProfile(format, baseURL string) bool {
	if !hostedFormat(format) {
		return false
	}
	if lamplighterHostedAddressesForTest[strings.TrimSpace(baseURL)] {
		return true
	}
	return !lamplighterLocalAddress(baseURL)
}

// lamplighterHostedAddressesForTest lists base URLs that count as hosted
// although they are local: tests stand a fake hosted API up on 127.0.0.1.
// Always empty outside tests.
var lamplighterHostedAddressesForTest = map[string]bool{}

var lamplighterPrivateNets = []netip.Prefix{
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("100.64.0.0/10"), // carrier-grade NAT, which Tailscale addresses use
	netip.MustParsePrefix("fc00::/7"),
	netip.MustParsePrefix("fd7a:115c:a1e0::/48"), // Tailscale
}

// lamplighterLocalAddress reports whether a base URL points at this machine,
// a private network or a tailnet.
func lamplighterLocalAddress(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		u, err = url.Parse("http://" + raw)
		if err != nil {
			return false
		}
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	switch {
	case host == "localhost", strings.HasSuffix(host, ".localhost"),
		host == "host.docker.internal", strings.HasSuffix(host, ".local"),
		strings.HasSuffix(host, ".lan"), strings.HasSuffix(host, ".home.arpa"),
		strings.HasSuffix(host, ".ts.net"):
		return true
	}
	if !strings.Contains(host, ".") && net.ParseIP(host) == nil {
		return true // a bare name such as "bigbox" resolves on the local network
	}
	a, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	a = a.Unmap()
	if a.IsLoopback() || a.IsLinkLocalUnicast() {
		return true
	}
	for _, p := range lamplighterPrivateNets {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

// hostedTaskSpend is one task's hosted tokens, for the Model tiers page.
type hostedTaskSpend struct {
	TaskID string `json:"task_id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Tokens int64  `json:"tokens"`
	Calls  int64  `json:"calls"`
	Last   string `json:"last"`
}

func lamplighterHostedCapView(pg *db.DB, capTokens int64) (hostedCapView, error) {
	v := hostedCapView{TokensPerTask: capTokens, HostedFormats: hostedFormats, HostedProfileIDs: []int64{}, Tasks: []hostedTaskSpend{}}
	rows, err := pg.Query(`SELECT id, format, COALESCE(base_url, '') FROM llm_profiles ORDER BY id`)
	if err != nil {
		return v, err
	}
	for rows.Next() {
		var id int64
		var format, base string
		if err := rows.Scan(&id, &format, &base); err != nil {
			rows.Close()
			return v, err
		}
		if lamplighterHostedProfile(format, base) {
			v.HostedProfileIDs = append(v.HostedProfileIDs, id)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return v, err
	}
	names, err := hostedProfileNames(pg)
	if err != nil || len(names) == 0 {
		return v, err
	}
	trows, err := pg.Query(`SELECT u.task_id, COALESCE(t.name, ''), COALESCE(t.status, ''),
       SUM(u.input_tokens + u.output_tokens), COUNT(*), MAX(u.ts)
FROM llm_usage u LEFT JOIN tasks t ON t.id::text = u.task_id
WHERE u.task_id IS NOT NULL AND u.profile_name = ANY($1)
GROUP BY u.task_id, t.name, t.status
ORDER BY MAX(u.ts) DESC
LIMIT 20`, mapKeys(names))
	if err != nil {
		return v, err
	}
	defer trows.Close()
	for trows.Next() {
		var s hostedTaskSpend
		var last time.Time
		if err := trows.Scan(&s.TaskID, &s.Name, &s.Status, &s.Tokens, &s.Calls, &last); err != nil {
			return v, err
		}
		s.Last = last.UTC().Format(time.RFC3339)
		v.Tasks = append(v.Tasks, s)
	}
	return v, trows.Err()
}

// lamplighterAlertHostedCap tells every enabled notification channel that a
// task reached the cap (audit A-19). A task with no timeout whose planner is
// hosted otherwise waits without a word outside its activity log. It runs once
// per task and cap, alongside the activity note.
func (s *Server) lamplighterAlertHostedCap(taskID string, check hostedCapCheck) {
	if s == nil || s.m == nil || s.m.pg == nil {
		return
	}
	pg := s.m.pg
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	channels, err := pg.ListNotificationChannels(ctx)
	if err != nil {
		log.Printf("[lamplighter] task %s: cannot list notification channels for the cap alert: %v", taskID, err)
		return
	}
	base := s.notifierBaseURL(pg)
	detail := ""
	if base != "" {
		detail = base + "/function/tasks/detail?id=" + url.QueryEscape(taskID)
	}
	msg := notify.Message{
		Items: []notify.Item{{
			Name:      fmt.Sprintf("Hosted-token cap reached · task %s", taskID),
			VulnClass: "Lamplighter",
			Severity:  "medium",
			Summary: fmt.Sprintf("Task %s has used %s of its %s hosted tokens. Its calls to hosted profiles are now refused; "+
				"calls to local profiles continue. Raise the cap on System > Model tiers to let it go on.",
				taskID, groupDigits(check.Tokens), groupDigits(check.Cap)),
			DetailURL: detail,
		}},
		HomeURL: base,
	}
	limits := notifyLimits(pg)
	msg.Limits = &limits
	for _, ch := range channels {
		if !ch.IsEnabled() {
			continue
		}
		channel, ok := notify.Get(ch.Kind)
		if !ok {
			continue
		}
		var cfg map[string]any
		if len(ch.Config) > 0 {
			_ = json.Unmarshal(ch.Config, &cfg)
		}
		if cfg == nil {
			cfg = map[string]any{}
		}
		if _, err := channel.Send(ctx, cfg, msg); err != nil {
			log.Printf("[lamplighter] task %s: the cap alert to channel %q failed: %v", taskID, ch.Name, err)
		}
	}
}
