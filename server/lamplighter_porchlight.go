package server

// Lamplighter: import a Porchlight scope file on the Asset Sync page
// (docs/LAMPLIGHTER-PLAN.md section 7, docs/LAMPLIGHTER.md "Porchlight scope
// import"). Built after sync_scopesentry.go, but Porchlight is not called: the
// owner exports a file from Porchlight and uploads it here. No code passes
// between the two programs and no token is shared.
//
// The file holds only domains whose ownership Porchlight verified with a DNS
// TXT record, and the host names in each domain's latest snapshot:
//
//	{
//	  "format": "porchlight-scope",
//	  "version": 1,
//	  "exportedAt": "<ISO 8601 UTC>",
//	  "domains": [
//	    {
//	      "name": "example.com",
//	      "verifiedAt": "<ISO 8601 UTC>",
//	      "hosts": [ { "name": "www.example.com", "checkedAt": "<ISO 8601 UTC or null>" } ]
//	    }
//	  ]
//	}
//
// The whole file is refused, never repaired, when it is larger than 1 MiB, is
// not that shape (another format or version, a missing or unknown field, a
// time that is not ISO 8601 UTC), names a domain twice or a host twice under
// one domain, has a name that is not a valid lowercase hostname, has a host
// that is neither its domain nor a subdomain of it, or has a domain ARTEX's
// company scope refuses (a public suffix). Nothing is written for a refused
// file. The import itself is db.CompanyStore.ImportPorchlightScope.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

const (
	porchlightFormat     = "porchlight-scope"
	porchlightVersion    = 1
	porchlightMaxBytes   = 1 << 20 // 1 MiB, 1,048,576 bytes
	porchlightStaleAfter = 30 * 24 * time.Hour
)

// porchlightRefusal is a reason the whole file is refused.
type porchlightRefusal struct{ msg string }

func (e *porchlightRefusal) Error() string { return e.msg }

func porchlightRefuse(format string, args ...any) error {
	return &porchlightRefusal{msg: fmt.Sprintf(format, args...)}
}

// The file's shape. Pointers and raw values tell a missing field from an
// empty one; unknown fields are refused by the decoder.
type porchlightFile struct {
	Format     *string                 `json:"format"`
	Version    *int                    `json:"version"`
	ExportedAt *string                 `json:"exportedAt"`
	Domains    *[]porchlightFileDomain `json:"domains"`
}

type porchlightFileDomain struct {
	Name       *string               `json:"name"`
	VerifiedAt *string               `json:"verifiedAt"`
	Hosts      *[]porchlightFileHost `json:"hosts"`
}

type porchlightFileHost struct {
	Name      *string         `json:"name"`
	CheckedAt json.RawMessage `json:"checkedAt"`
}

// porchlightLabel is one DNS label as Porchlight's monitor accepts it
// (monitor/src/domain.ts): lowercase letters, digits and inner hyphens.
var porchlightLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// porchlightHostname reports whether name is a valid lowercase hostname: at
// most 253 characters, at least two labels, each a porchlightLabel, and a last
// label that is not all digits (so no IPv4 address passes). It does not
// normalise: a name with capitals, spaces or a trailing dot fails.
func porchlightHostname(name string) bool {
	if name == "" || len(name) > 253 {
		return false
	}
	labels := strings.Split(name, ".")
	if len(labels) < 2 {
		return false
	}
	for _, l := range labels {
		if !porchlightLabel.MatchString(l) {
			return false
		}
	}
	last := labels[len(labels)-1]
	return strings.Trim(last, "0123456789") != ""
}

// porchlightTime parses an ISO 8601 time in UTC as JavaScript's toISOString
// writes it (RFC 3339, with or without fractional seconds, offset zero).
func porchlightTime(s string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, false
	}
	if _, offset := t.Zone(); offset != 0 {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// parsePorchlightScope reads and checks a Porchlight scope file. It returns
// the domains in file order, or a *porchlightRefusal naming the first problem.
func parsePorchlightScope(data []byte) (exportedAt time.Time, domains []db.PorchlightDomain, err error) {
	if len(data) > porchlightMaxBytes {
		return time.Time{}, nil, porchlightRefuse("the file is %d bytes; the limit is 1 MiB (1,048,576 bytes)", len(data))
	}
	var f porchlightFile
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return time.Time{}, nil, porchlightRefuse("the file is not a Porchlight scope file: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return time.Time{}, nil, porchlightRefuse("the file has more after its JSON object")
	}
	if f.Format == nil || *f.Format != porchlightFormat {
		got := "missing"
		if f.Format != nil {
			got = strconv.Quote(*f.Format)
		}
		return time.Time{}, nil, porchlightRefuse(`format must be %q; it is %s`, porchlightFormat, got)
	}
	if f.Version == nil || *f.Version != porchlightVersion {
		got := "missing"
		if f.Version != nil {
			got = strconv.Itoa(*f.Version)
		}
		return time.Time{}, nil, porchlightRefuse("version must be %d; it is %s", porchlightVersion, got)
	}
	if f.ExportedAt == nil {
		return time.Time{}, nil, porchlightRefuse("exportedAt is missing")
	}
	exportedAt, ok := porchlightTime(*f.ExportedAt)
	if !ok {
		return time.Time{}, nil, porchlightRefuse("exportedAt %q is not an ISO 8601 UTC time", *f.ExportedAt)
	}
	if f.Domains == nil {
		return time.Time{}, nil, porchlightRefuse("domains is missing")
	}
	if len(*f.Domains) == 0 {
		return time.Time{}, nil, porchlightRefuse("the file lists no domains")
	}

	seen := map[string]bool{}
	for i, d := range *f.Domains {
		if d.Name == nil {
			return time.Time{}, nil, porchlightRefuse("domain %d has no name", i+1)
		}
		name := *d.Name
		if !porchlightHostname(name) {
			return time.Time{}, nil, porchlightRefuse("domain %d: %q is not a valid lowercase hostname", i+1, name)
		}
		if seen[name] {
			return time.Time{}, nil, porchlightRefuse("domain %s is listed twice", name)
		}
		seen[name] = true
		if _, err := db.ParseScopeInput(db.ScopeInput{Kind: "domain", Value: name}); err != nil {
			return time.Time{}, nil, porchlightRefuse("domain %s cannot be a company scope: %v", name, err)
		}
		if d.VerifiedAt == nil {
			return time.Time{}, nil, porchlightRefuse("domain %s: verifiedAt is missing", name)
		}
		verified, ok := porchlightTime(*d.VerifiedAt)
		if !ok {
			return time.Time{}, nil, porchlightRefuse("domain %s: verifiedAt %q is not an ISO 8601 UTC time", name, *d.VerifiedAt)
		}
		if d.Hosts == nil {
			return time.Time{}, nil, porchlightRefuse("domain %s: hosts is missing", name)
		}
		out := db.PorchlightDomain{Name: name, VerifiedAt: verified, Hosts: make([]db.PorchlightHost, 0, len(*d.Hosts))}
		hostSeen := map[string]bool{}
		for j, h := range *d.Hosts {
			if h.Name == nil {
				return time.Time{}, nil, porchlightRefuse("domain %s: host %d has no name", name, j+1)
			}
			host := *h.Name
			if !porchlightHostname(host) {
				return time.Time{}, nil, porchlightRefuse("domain %s: host %q is not a valid lowercase hostname", name, host)
			}
			if host != name && !strings.HasSuffix(host, "."+name) {
				return time.Time{}, nil, porchlightRefuse("domain %s: host %s is neither %s nor a subdomain of it", name, host, name)
			}
			if hostSeen[host] {
				return time.Time{}, nil, porchlightRefuse("domain %s: host %s is listed twice", name, host)
			}
			hostSeen[host] = true
			ph := db.PorchlightHost{Name: host}
			switch raw := bytes.TrimSpace(h.CheckedAt); {
			case len(raw) == 0:
				return time.Time{}, nil, porchlightRefuse("domain %s: host %s: checkedAt is missing", name, host)
			case string(raw) == "null":
			default:
				var s string
				if json.Unmarshal(raw, &s) != nil {
					return time.Time{}, nil, porchlightRefuse("domain %s: host %s: checkedAt must be an ISO 8601 UTC time or null", name, host)
				}
				checked, ok := porchlightTime(s)
				if !ok {
					return time.Time{}, nil, porchlightRefuse("domain %s: host %s: checkedAt %q is not an ISO 8601 UTC time", name, host, s)
				}
				ph.CheckedAt = &checked
			}
			out.Hosts = append(out.Hosts, ph)
		}
		domains = append(domains, out)
	}
	return exportedAt, domains, nil
}

// porchlightAge says how long ago ownership was verified, for the page.
type porchlightAge struct {
	DaysSinceVerified int  `json:"days_since_verified"`
	Stale             bool `json:"stale"` // verified more than 30 days ago
}

func porchlightAgeOf(verifiedAt, now time.Time) porchlightAge {
	age := now.Sub(verifiedAt)
	a := porchlightAge{Stale: age > porchlightStaleAfter}
	if age > 0 {
		a.DaysSinceVerified = int(age / (24 * time.Hour))
	}
	return a
}

// ---------- POST /api/lamplighter/porchlight/import ----------
// Body: the file, as uploaded. Query: company_id (an existing company) or
// company_name (created when no company has that name).

func (s *Server) lamplighterPorchlightImport(w http.ResponseWriter, r *http.Request) {
	cs := s.companyStore()
	if cs == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	in := db.PorchlightImport{}
	q := r.URL.Query()
	if v := strings.TrimSpace(q.Get("company_id")); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err != nil || id <= 0 {
			writeErr(w, 400, "company_id must be a company's id")
			return
		}
		in.CompanyID = id
	} else {
		in.CompanyName = strings.TrimSpace(q.Get("company_name"))
		if in.CompanyName == "" {
			writeErr(w, 400, "pick a company or give a name for a new one")
			return
		}
	}

	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, porchlightMaxBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeErr(w, http.StatusRequestEntityTooLarge, "the file is larger than 1 MiB (1,048,576 bytes)")
			return
		}
		writeErr(w, 400, "could not read the file: "+err.Error())
		return
	}
	exportedAt, domains, err := parsePorchlightScope(data)
	if err != nil {
		writeErr(w, 400, "Refused the whole file: "+err.Error())
		return
	}
	in.ExportedAt, in.Domains = exportedAt, domains

	now := time.Now().UTC()
	res, err := cs.ImportPorchlightScope(in, now)
	if err != nil {
		if errors.Is(err, db.ErrCompanyNotFound) {
			writeErr(w, 404, "company not found")
			return
		}
		var validationErr *db.CompanyScopeValidationError
		if errors.As(err, &validationErr) {
			writeErr(w, 400, "Refused the whole file: "+validationErr.Error())
			return
		}
		writeErr(w, 500, err.Error())
		return
	}
	stale := []map[string]any{}
	for _, d := range domains {
		if age := porchlightAgeOf(d.VerifiedAt, now); age.Stale {
			stale = append(stale, map[string]any{
				"domain": d.Name, "verified_at": d.VerifiedAt.Format(time.RFC3339Nano), "days_since_verified": age.DaysSinceVerified,
			})
		}
	}
	writeJSON(w, 200, map[string]any{
		"result":      res,
		"exported_at": exportedAt.Format(time.RFC3339Nano),
		"stale":       stale,
	})
}

// ---------- GET /api/lamplighter/porchlight/domains ----------

func (s *Server) lamplighterPorchlightDomains(w http.ResponseWriter, r *http.Request) {
	cs := s.companyStore()
	if cs == nil {
		writeErr(w, 503, "database unavailable")
		return
	}
	rows, err := cs.ListPorchlightDomains()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	now := time.Now().UTC()
	type row struct {
		db.PorchlightDomainRow
		porchlightAge
	}
	out := make([]row, 0, len(rows))
	for _, r := range rows {
		item := row{PorchlightDomainRow: r}
		if t, err := time.Parse(time.RFC3339Nano, r.VerifiedAt); err == nil {
			item.porchlightAge = porchlightAgeOf(t, now)
		}
		out = append(out, item)
	}
	writeJSON(w, 200, map[string]any{"domains": out, "stale_after_days": int(porchlightStaleAfter / (24 * time.Hour))})
}

func (s *Server) registerLamplighterPorchlightRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/lamplighter/porchlight/import", s.lamplighterPorchlightImport)
	mux.HandleFunc("GET /api/lamplighter/porchlight/domains", s.lamplighterPorchlightDomains)
}
