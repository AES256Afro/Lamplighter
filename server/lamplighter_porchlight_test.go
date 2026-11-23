package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
)

func TestPorchlightHostname(t *testing.T) {
	for _, ok := range []string{"example.com", "www.example.com", "a.b.c.example.co.uk", "xn--bcher-kva.example", "a1-b2.example.com", "x.y"} {
		if !porchlightHostname(ok) {
			t.Errorf("%q refused", ok)
		}
	}
	long := strings.Repeat("a.", 126) + "com" // 255 characters
	for _, bad := range []string{
		"", "com", "Example.com", "example.com.", " example.com", "example .com", "*.example.com",
		"_dmarc.example.com", "-a.example.com", "a-.example.com", "a..example.com", "1.2.3.4",
		"example.123", strings.Repeat("a", 64) + ".com", long, "exa_mple.com", "例子.com", "https://example.com",
	} {
		if porchlightHostname(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}

// porchlightSample is a valid file; tests change one thing in it at a time.
const porchlightSample = `{
  "format": "porchlight-scope",
  "version": 1,
  "exportedAt": "2026-11-23T04:00:00.123Z",
  "domains": [
    {
      "name": "example.com",
      "verifiedAt": "2026-11-20T10:00:00Z",
      "hosts": [
        { "name": "example.com", "checkedAt": "2026-11-22T00:00:00Z" },
        { "name": "www.example.com", "checkedAt": null }
      ]
    },
    {
      "name": "lab.example.org",
      "verifiedAt": "2026-09-01T00:00:00+00:00",
      "hosts": []
    }
  ]
}`

func TestParsePorchlightScopeAccepts(t *testing.T) {
	exported, domains, err := parsePorchlightScope([]byte(porchlightSample))
	if err != nil {
		t.Fatal(err)
	}
	if got := exported.Format(time.RFC3339Nano); got != "2026-11-23T04:00:00.123Z" {
		t.Errorf("exportedAt = %s", got)
	}
	if len(domains) != 2 || domains[0].Name != "example.com" || domains[1].Name != "lab.example.org" {
		t.Fatalf("domains = %+v", domains)
	}
	d := domains[0]
	if d.VerifiedAt.Format(time.RFC3339Nano) != "2026-11-20T10:00:00Z" || len(d.Hosts) != 2 {
		t.Fatalf("domain 1 = %+v", d)
	}
	if d.Hosts[0].CheckedAt == nil || d.Hosts[0].CheckedAt.Format(time.RFC3339Nano) != "2026-11-22T00:00:00Z" {
		t.Errorf("host 1 checkedAt = %v", d.Hosts[0].CheckedAt)
	}
	if d.Hosts[1].CheckedAt != nil {
		t.Errorf("host 2 checkedAt = %v, want null", d.Hosts[1].CheckedAt)
	}
	if domains[1].VerifiedAt.Format(time.RFC3339Nano) != "2026-09-01T00:00:00Z" || len(domains[1].Hosts) != 0 {
		t.Errorf("domain 2 = %+v", domains[1])
	}
	// Exactly 1 MiB is accepted: the sample padded with trailing whitespace.
	padded := porchlightSample + strings.Repeat(" ", porchlightMaxBytes-len(porchlightSample))
	if _, _, err := parsePorchlightScope([]byte(padded)); err != nil {
		t.Errorf("a file of exactly 1 MiB: %v", err)
	}
}

// porchlightEdit returns the sample with one replacement, failing the test if
// the text to replace is not in it.
func porchlightEdit(t *testing.T, old, new string) string {
	t.Helper()
	if !strings.Contains(porchlightSample, old) {
		t.Fatalf("sample has no %q", old)
	}
	return strings.Replace(porchlightSample, old, new, 1)
}

func TestParsePorchlightScopeRefusals(t *testing.T) {
	www := `{ "name": "www.example.com", "checkedAt": null }`
	cases := []struct {
		name, file, want string
	}{
		{"over 1 MiB", porchlightSample + strings.Repeat(" ", porchlightMaxBytes-len(porchlightSample)+1), "the limit is 1 MiB"},
		{"not JSON", "format: porchlight-scope", "not a Porchlight scope file"},
		{"empty", "", "not a Porchlight scope file"},
		{"an array", `[]`, "not a Porchlight scope file"},
		{"more after the object", porchlightSample + `{}`, "more after its JSON object"},
		{"format missing", porchlightEdit(t, `"format": "porchlight-scope",`, ``), `format must be "porchlight-scope"; it is missing`},
		{"another format", porchlightEdit(t, `"porchlight-scope"`, `"porchlight-report"`), `it is "porchlight-report"`},
		{"format in capitals", porchlightEdit(t, `"porchlight-scope"`, `"Porchlight-Scope"`), `format must be`},
		{"version missing", porchlightEdit(t, `"version": 1,`, ``), "version must be 1; it is missing"},
		{"version 2", porchlightEdit(t, `"version": 1`, `"version": 2`), "version must be 1; it is 2"},
		{"version 0", porchlightEdit(t, `"version": 1`, `"version": 0`), "version must be 1; it is 0"},
		{"version as a string", porchlightEdit(t, `"version": 1`, `"version": "1"`), "not a Porchlight scope file"},
		{"version 1.5", porchlightEdit(t, `"version": 1`, `"version": 1.5`), "not a Porchlight scope file"},
		{"exportedAt missing", porchlightEdit(t, `"exportedAt": "2026-11-23T04:00:00.123Z",`, ``), "exportedAt is missing"},
		{"exportedAt not UTC", porchlightEdit(t, `2026-11-23T04:00:00.123Z`, `2026-11-23T06:00:00.123+02:00`), "is not an ISO 8601 UTC time"},
		{"exportedAt a date only", porchlightEdit(t, `2026-11-23T04:00:00.123Z`, `2026-11-23`), "is not an ISO 8601 UTC time"},
		{"exportedAt a number", porchlightEdit(t, `"2026-11-23T04:00:00.123Z"`, `1795000000`), "not a Porchlight scope file"},
		{"domains missing", `{"format":"porchlight-scope","version":1,"exportedAt":"2026-11-23T04:00:00Z"}`, "domains is missing"},
		{"domains null", `{"format":"porchlight-scope","version":1,"exportedAt":"2026-11-23T04:00:00Z","domains":null}`, "domains is missing"},
		{"no domains", `{"format":"porchlight-scope","version":1,"exportedAt":"2026-11-23T04:00:00Z","domains":[]}`, "lists no domains"},
		{"an admin token", porchlightEdit(t, `"version": 1,`, `"version": 1, "adminToken": "x",`), `unknown field "adminToken"`},
		{"a domain's challenge token", porchlightEdit(t, `"name": "lab.example.org",`, `"name": "lab.example.org", "challengeToken": "x",`), `unknown field "challengeToken"`},
		{"a domain's addresses", porchlightEdit(t, `"name": "lab.example.org",`, `"name": "lab.example.org", "addresses": ["192.0.2.1"],`), `unknown field "addresses"`},
		{"a host's address", porchlightEdit(t, www, `{ "name": "www.example.com", "checkedAt": null, "ip": "192.0.2.1" }`), `unknown field "ip"`},
		{"a host's DNS records", porchlightEdit(t, www, `{ "name": "www.example.com", "checkedAt": null, "records": [] }`), `unknown field "records"`},
		{"findings", porchlightEdit(t, `"hosts": []`, `"hosts": [], "findings": []`), `unknown field "findings"`},
		{"domain name missing", porchlightEdit(t, `"name": "lab.example.org",`, ``), "domain 2 has no name"},
		{"domain in capitals", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "Lab.example.org"`), `domain 2: "Lab.example.org" is not a valid lowercase hostname`},
		{"domain with a trailing dot", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "lab.example.org."`), "is not a valid lowercase hostname"},
		{"domain with a space", porchlightEdit(t, `"name": "lab.example.org"`, `"name": " lab.example.org"`), "is not a valid lowercase hostname"},
		{"domain of one label", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "localhost"`), "is not a valid lowercase hostname"},
		{"domain an address", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "192.0.2.1"`), "is not a valid lowercase hostname"},
		{"domain a wildcard", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "*.example.org"`), "is not a valid lowercase hostname"},
		{"domain a URL", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "https://lab.example.org"`), "is not a valid lowercase hostname"},
		{"domain empty", porchlightEdit(t, `"name": "lab.example.org"`, `"name": ""`), "is not a valid lowercase hostname"},
		{"domain listed twice", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "example.com"`), "domain example.com is listed twice"},
		{"domain a public suffix", porchlightEdit(t, `"name": "lab.example.org"`, `"name": "co.uk"`), "domain co.uk cannot be a company scope"},
		{"verifiedAt missing", porchlightEdit(t, `"verifiedAt": "2026-11-20T10:00:00Z",`, ``), "domain example.com: verifiedAt is missing"},
		{"verifiedAt null", porchlightEdit(t, `"verifiedAt": "2026-11-20T10:00:00Z"`, `"verifiedAt": null`), "domain example.com: verifiedAt is missing"},
		{"verifiedAt not UTC", porchlightEdit(t, `2026-11-20T10:00:00Z`, `2026-11-20T10:00:00-05:00`), `verifiedAt "2026-11-20T10:00:00-05:00" is not an ISO 8601 UTC time`},
		{"verifiedAt not a time", porchlightEdit(t, `2026-11-20T10:00:00Z`, `yesterday`), "is not an ISO 8601 UTC time"},
		{"hosts missing", porchlightEdit(t, `,
      "hosts": []`, ``), "domain lab.example.org: hosts is missing"},
		{"host name missing", porchlightEdit(t, www, `{ "checkedAt": null }`), "domain example.com: host 2 has no name"},
		{"host in capitals", porchlightEdit(t, `"www.example.com"`, `"WWW.example.com"`), `host "WWW.example.com" is not a valid lowercase hostname`},
		{"host an address", porchlightEdit(t, `"www.example.com"`, `"192.0.2.1"`), `host "192.0.2.1" is not a valid lowercase hostname`},
		{"host a wildcard", porchlightEdit(t, `"www.example.com"`, `"*.example.com"`), "is not a valid lowercase hostname"},
		{"host in another domain", porchlightEdit(t, `"www.example.com"`, `"www.example.net"`), "host www.example.net is neither example.com nor a subdomain of it"},
		{"host that only ends like the domain", porchlightEdit(t, `"www.example.com"`, `"badexample.com"`), "host badexample.com is neither example.com nor a subdomain of it"},
		{"host the domain's parent", porchlightEdit(t, `"name": "lab.example.org",
      "verifiedAt": "2026-09-01T00:00:00+00:00",
      "hosts": []`, `"name": "lab.example.org",
      "verifiedAt": "2026-09-01T00:00:00+00:00",
      "hosts": [ { "name": "example.org", "checkedAt": null } ]`), "host example.org is neither lab.example.org nor a subdomain of it"},
		{"host listed twice", porchlightEdit(t, www, www+`, `+www), "host www.example.com is listed twice"},
		{"checkedAt missing", porchlightEdit(t, www, `{ "name": "www.example.com" }`), "host www.example.com: checkedAt is missing"},
		{"checkedAt a number", porchlightEdit(t, www, `{ "name": "www.example.com", "checkedAt": 0 }`), "checkedAt must be an ISO 8601 UTC time or null"},
		{"checkedAt not UTC", porchlightEdit(t, `"checkedAt": "2026-11-22T00:00:00Z"`, `"checkedAt": "2026-11-22T01:00:00+01:00"`), `checkedAt "2026-11-22T01:00:00+01:00" is not an ISO 8601 UTC time`},
		{"checkedAt empty", porchlightEdit(t, `"checkedAt": "2026-11-22T00:00:00Z"`, `"checkedAt": ""`), `checkedAt "" is not an ISO 8601 UTC time`},
	}
	for _, c := range cases {
		_, domains, err := parsePorchlightScope([]byte(c.file))
		if err == nil {
			t.Errorf("%s: accepted (%d domains)", c.name, len(domains))
			continue
		}
		if _, ok := err.(*porchlightRefusal); !ok {
			t.Errorf("%s: error %T, want a refusal", c.name, err)
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %q does not say %q", c.name, err, c.want)
		}
		if domains != nil {
			t.Errorf("%s: refused but returned %d domains", c.name, len(domains))
		}
	}
}

func TestPorchlightAge(t *testing.T) {
	now := time.Date(2026, 11, 23, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		verified time.Time
		days     int
		stale    bool
	}{
		{now, 0, false},
		{now.Add(-30 * 24 * time.Hour), 30, false},
		{now.Add(-30*24*time.Hour - time.Second), 30, true},
		{now.Add(-45 * 24 * time.Hour), 45, true},
		{now.Add(time.Hour), 0, false}, // a clock ahead of this one
	}
	for _, c := range cases {
		if got := porchlightAgeOf(c.verified, now); got.DaysSinceVerified != c.days || got.Stale != c.stale {
			t.Errorf("verified %s: %+v, want %d days, stale %v", c.verified, got, c.days, c.stale)
		}
	}
}

// porchlightFileFor builds a file for the import test.
func porchlightFileFor(exportedAt time.Time, domains ...map[string]any) string {
	blob, _ := json.Marshal(map[string]any{
		"format": "porchlight-scope", "version": 1,
		"exportedAt": exportedAt.UTC().Format(time.RFC3339Nano), "domains": domains,
	})
	return string(blob)
}

func porchlightDomainFor(name string, verifiedAt time.Time, hosts ...string) map[string]any {
	hs := []map[string]any{}
	for _, h := range hosts {
		hs = append(hs, map[string]any{"name": h, "checkedAt": nil})
	}
	return map[string]any{"name": name, "verifiedAt": verifiedAt.UTC().Format(time.RFC3339Nano), "hosts": hs}
}

// PG: an import makes the company, its scope rules and its assets (names only),
// a task created on that company has those assets in its scope, a second import
// adds and updates without deleting, and a refused file writes nothing.
func TestLamplighterPorchlightImport(t *testing.T) {
	skipWithoutDSN(t)
	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		db.SkipPGUnavailable(t, err)
	}
	t.Cleanup(func() { m.Close() })
	pg := m.pg
	cs := pg.Companies()
	s := &Server{m: m}
	mux := http.NewServeMux()
	s.registerLamplighterRoutes(mux)
	call := func(method, path, body string) (int, map[string]any) {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		out := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}

	stamp := time.Now().UnixNano()
	apex := fmt.Sprintf("pl%d.test", stamp)      // a registrable domain
	zone := fmt.Sprintf("lab.plz%d.test", stamp) // a domain below a registrable one
	company := fmt.Sprintf("Porchlight test %d", stamp)
	other := fmt.Sprintf("Porchlight other %d", stamp)
	now := time.Now().UTC()
	var companyIDs []int64
	t.Cleanup(func() {
		for _, id := range companyIDs {
			_, _ = cs.DeleteCompanyWithAssets(id, true)
		}
		_, _ = pg.Exec(`DELETE FROM assets WHERE domain LIKE $1 OR domain LIKE $2`, "%pl"+fmt.Sprint(stamp)+".test", "%plz"+fmt.Sprint(stamp)+".test")
	})

	// A refused file creates no company and writes nothing.
	bad := porchlightFileFor(now, porchlightDomainFor(apex, now, "www."+apex, "evil.example"))
	code, out := call("POST", "/api/lamplighter/porchlight/import?company_name="+url.QueryEscape(company), bad)
	if code != 400 || !strings.Contains(fmt.Sprint(out["error"]), "Refused the whole file: domain "+apex+": host evil.example is neither") {
		t.Fatalf("refused file: %d %v", code, out)
	}
	if c, _ := cs.GetCompanyByName(company); c != nil {
		t.Fatalf("a refused file created company %d", c.ID)
	}
	var n int
	if err := pg.QueryRow(`SELECT count(*) FROM assets WHERE domain LIKE $1`, "%"+apex).Scan(&n); err != nil || n != 0 {
		t.Fatalf("a refused file wrote %d assets (%v)", n, err)
	}
	// Neither a company nor a name: 400. An unknown company: 404.
	if code, out := call("POST", "/api/lamplighter/porchlight/import", porchlightSample); code != 400 {
		t.Errorf("no company: %d %v", code, out)
	}
	if code, out := call("POST", "/api/lamplighter/porchlight/import?company_id=999999999", porchlightSample); code != 404 {
		t.Errorf("unknown company: %d %v", code, out)
	}
	// Over 1 MiB through HTTP: 413.
	big := porchlightSample + strings.Repeat(" ", porchlightMaxBytes)
	if code, out := call("POST", "/api/lamplighter/porchlight/import?company_name=x", big); code != http.StatusRequestEntityTooLarge {
		t.Errorf("over 1 MiB: %d %v", code, out)
	}

	// Another company holds www.<apex> by an explicit link; the import leaves it there.
	otherID, _, err := cs.UpsertCompany(other, "")
	if err != nil {
		t.Fatal(err)
	}
	companyIDs = append(companyIDs, otherID)
	heldID, err := pg.Assets().UpsertSubdomain(db.UpsertSubdomainReq{Domain: "held." + apex})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pg.Exec(`UPDATE assets SET company_id=$1, company_source='explicit' WHERE id=$2`, otherID, heldID); err != nil {
		t.Fatal(err)
	}

	// First import, into a new company.
	old := now.Add(-45 * 24 * time.Hour)
	file1 := porchlightFileFor(now,
		porchlightDomainFor(apex, now, apex, "www."+apex, "api."+apex, "held."+apex),
		porchlightDomainFor(zone, old, "www."+zone),
	)
	code, out = call("POST", "/api/lamplighter/porchlight/import?company_name="+url.QueryEscape(company), file1)
	if code != 200 {
		t.Fatalf("import 1: %d %v", code, out)
	}
	res := out["result"].(map[string]any)
	cid := int64(res["company_id"].(float64))
	companyIDs = append(companyIDs, cid)
	if res["company_created"] != true || res["domains"].(float64) != 2 || res["hosts"].(float64) != 5 ||
		res["scope_added"].(float64) != 2 || res["root_domains"].(float64) != 2 || res["subdomains"].(float64) != 4 {
		t.Fatalf("import 1 result: %v", res)
	}
	kept := res["kept"].([]any)
	if len(kept) != 1 || kept[0].(map[string]any)["name"] != "held."+apex || kept[0].(map[string]any)["company_name"] != other {
		t.Fatalf("kept = %v", kept)
	}
	stale := out["stale"].([]any)
	if len(stale) != 1 || stale[0].(map[string]any)["domain"] != zone || stale[0].(map[string]any)["days_since_verified"].(float64) != 45 {
		t.Fatalf("stale = %v", stale)
	}

	// The company's scope: one domain rule per domain, reason porchlight.
	scope, err := cs.GetScope(cid)
	if err != nil {
		t.Fatal(err)
	}
	rules := map[string]string{}
	for _, r := range scope {
		rules[r.Domain] = r.Kind + "/" + r.Reason
	}
	if len(scope) != 2 || rules[apex] != "domain/porchlight" || rules[zone] != "domain/porchlight" {
		t.Fatalf("scope = %+v", scope)
	}

	// The assets: names only, linked to the company, marked with the source.
	type assetRow struct {
		typ, company, source, verified, checked, ip, recordType string
		records                                                 int
	}
	read := func(typ, name string) *assetRow {
		t.Helper()
		var r assetRow
		var cidRow *int64
		err := pg.QueryRow(`
SELECT type, company_id, COALESCE(extra->'porchlight'->>'source',''), COALESCE(extra->'porchlight'->>'verified_at',''),
       COALESCE(extra->'porchlight'->>'checked_at',''), COALESCE(ip,''), COALESCE(record_type,''), COALESCE(array_length(record_value,1),0)
FROM assets WHERE type=$1 AND domain=$2`, typ, name).Scan(&r.typ, &cidRow, &r.source, &r.verified, &r.checked, &r.ip, &r.recordType, &r.records)
		if err != nil {
			t.Fatalf("%s %s: %v", typ, name, err)
		}
		if cidRow != nil {
			r.company = fmt.Sprint(*cidRow)
		}
		return &r
	}
	for _, a := range []struct{ typ, name string }{
		{"root_domain", apex}, {"subdomain", "www." + apex}, {"subdomain", "api." + apex},
		{"root_domain", zone}, {"subdomain", "www." + zone},
	} {
		r := read(a.typ, a.name)
		if r.company != fmt.Sprint(cid) || r.source != "porchlight" || r.ip != "" || r.recordType != "" || r.records != 0 {
			t.Errorf("%s %s = %+v", a.typ, a.name, r)
		}
	}
	if r := read("root_domain", apex); r.verified != now.Format(time.RFC3339Nano) {
		t.Errorf("verified_at = %q, want %q", r.verified, now.Format(time.RFC3339Nano))
	}
	if r := read("subdomain", "held."+apex); r.company != fmt.Sprint(otherID) || r.source != "porchlight" {
		t.Errorf("held host = %+v, want it kept by company %d", r, otherID)
	}
	if err := pg.QueryRow(`SELECT count(*) FROM assets WHERE type='subdomain' AND domain=$1`, apex).Scan(&n); err != nil || n != 0 {
		t.Errorf("the domain's own name became %d subdomain rows (%v)", n, err)
	}
	if err := pg.QueryRow(`SELECT count(*) FROM assets WHERE type='ip' AND $1 = ANY(bound_domains)`, "www."+apex).Scan(&n); err != nil || n != 0 {
		t.Errorf("%d ip assets were written (%v)", n, err)
	}

	// A task created on the company has the imported names in its scope.
	task, err := pg.CreateTaskWithOptions("porchlight scope", "test", db.TaskCreateOptions{CompanyIDs: []int64{cid}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pg.Exec(`DELETE FROM tasks WHERE id=$1`, task.ID) })
	inScope, _, err := pg.Assets().ListUntestedAssetsWithSources(task.ID, "", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	labels := map[string]bool{}
	for _, a := range inScope {
		labels[a.Type+" "+a.Label] = true
	}
	for _, want := range []string{"root_domain " + apex, "subdomain www." + apex, "subdomain api." + apex, "root_domain " + zone, "subdomain www." + zone} {
		if !labels[want] {
			t.Errorf("task scope lacks %s; has %v", want, labels)
		}
	}
	if labels["subdomain held."+apex] {
		t.Errorf("task scope has the host another company holds")
	}

	// Second import into the same company, by id: api.<apex> is gone from the
	// file, new.<apex> is new, and apex was verified again. Nothing is deleted.
	later := now.Add(time.Hour)
	file2 := porchlightFileFor(later, porchlightDomainFor(apex, later, "www."+apex, "new."+apex))
	code, out = call("POST", fmt.Sprintf("/api/lamplighter/porchlight/import?company_id=%d", cid), file2)
	if code != 200 {
		t.Fatalf("import 2: %d %v", code, out)
	}
	res = out["result"].(map[string]any)
	if res["company_created"] != false || res["scope_added"].(float64) != 0 || res["scope_existing"].(float64) != 1 || res["subdomains"].(float64) != 2 {
		t.Fatalf("import 2 result: %v", res)
	}
	if r := read("root_domain", apex); r.verified != later.Format(time.RFC3339Nano) {
		t.Errorf("verified_at after import 2 = %q, want %q", r.verified, later.Format(time.RFC3339Nano))
	}
	read("subdomain", "api."+apex) // still there
	read("subdomain", "new."+apex)
	read("root_domain", zone)
	if scope, _ := cs.GetScope(cid); len(scope) != 2 {
		t.Errorf("scope after import 2 = %+v", scope)
	}
	// Importing by name again finds the same company.
	code, out = call("POST", "/api/lamplighter/porchlight/import?company_name="+url.QueryEscape(strings.ToUpper(company)), file2)
	if code != 200 || out["result"].(map[string]any)["company_id"].(float64) != float64(cid) || out["result"].(map[string]any)["company_created"] != false {
		t.Fatalf("import by an existing name: %d %v", code, out)
	}

	// The list shows each domain's verification date and whether it is stale.
	code, out = call("GET", "/api/lamplighter/porchlight/domains", "")
	if code != 200 {
		t.Fatalf("domains: %d %v", code, out)
	}
	found := 0
	for _, raw := range out["domains"].([]any) {
		d := raw.(map[string]any)
		switch d["domain"] {
		case apex:
			found++
			if d["verified_at"] != later.Format(time.RFC3339Nano) || d["stale"] != false || d["hosts"].(float64) != 2 || d["company_name"] != company {
				t.Errorf("listed %s = %v", apex, d)
			}
		case zone:
			found++
			if d["stale"] != true || d["days_since_verified"].(float64) != 45 {
				t.Errorf("listed %s = %v", zone, d)
			}
		}
	}
	if found != 2 || out["stale_after_days"].(float64) != 30 {
		t.Errorf("domains list: %v", out)
	}
}
