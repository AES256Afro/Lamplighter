package db

// Lamplighter: Porchlight scope import (docs/LAMPLIGHTER.md, "Porchlight scope
// import"). server/lamplighter_porchlight.go reads and checks the file; this
// writes it.
//
// One transaction under ARTEX's company-scope lock, so a file is written whole
// or not at all:
//   - the company is the one the owner picked, or a new one by the name given;
//   - each domain becomes a company scope rule (kind domain, reason
//     "porchlight") and a root_domain asset;
//   - each host other than its domain becomes a subdomain asset with no record
//     type, record value or address;
//   - every asset the file names is linked to the company (company_source
//     'explicit') unless another company already holds it by an explicit link,
//     and carries extra.porchlight: the domain it came under, verifiedAt or
//     checkedAt, the file's exportedAt and the import time.
//
// Nothing is deleted: a domain, host or rule missing from a later file stays.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PorchlightReason is the reason recorded on the company scope rules an import
// adds, and the source named in each asset's extra.porchlight.
const PorchlightReason = "porchlight"

// PorchlightHost is one host from a domain's latest Porchlight snapshot.
type PorchlightHost struct {
	Name      string
	CheckedAt *time.Time
}

// PorchlightDomain is one domain whose ownership Porchlight verified.
type PorchlightDomain struct {
	Name       string
	VerifiedAt time.Time
	Hosts      []PorchlightHost
}

// PorchlightImport is a checked Porchlight scope file plus the owner's choice
// of company: CompanyID for an existing one, otherwise CompanyName, which is
// created when no company has that name.
type PorchlightImport struct {
	CompanyID   int64
	CompanyName string
	ExportedAt  time.Time
	Domains     []PorchlightDomain
}

// PorchlightKept is an asset the file names that stays with another company,
// which holds it by an explicit link.
type PorchlightKept struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	CompanyID   int64  `json:"company_id"`
	CompanyName string `json:"company_name"`
}

// PorchlightImportResult counts what an import wrote.
type PorchlightImportResult struct {
	CompanyID      int64            `json:"company_id"`
	CompanyName    string           `json:"company_name"`
	CompanyCreated bool             `json:"company_created"`
	Domains        int              `json:"domains"`
	Hosts          int              `json:"hosts"`
	ScopeAdded     int              `json:"scope_added"`
	ScopeExisting  int              `json:"scope_existing"`
	RootDomains    int              `json:"root_domains"`
	Subdomains     int              `json:"subdomains"`
	Kept           []PorchlightKept `json:"kept"`
}

// ImportPorchlightScope writes a checked Porchlight scope file into one
// company. importedAt is recorded on every asset the file names.
func (s *CompanyStore) ImportPorchlightScope(in PorchlightImport, importedAt time.Time) (*PorchlightImportResult, error) {
	if len(in.Domains) == 0 {
		return nil, fmt.Errorf("no domains to import")
	}
	rules := make([]ParsedScope, 0, len(in.Domains))
	for _, d := range in.Domains {
		rule, err := ParseScopeInput(ScopeInput{Kind: "domain", Value: d.Name})
		if err != nil {
			return nil, &CompanyScopeValidationError{Message: fmt.Sprintf("domain %s: %v", d.Name, err)}
		}
		rules = append(rules, rule)
	}
	if err := validateParsedScopeBounds(rules); err != nil {
		return nil, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback() //nolint:errcheck
	if err := lockCompanyScopeMutation(tx); err != nil {
		return nil, err
	}

	res := &PorchlightImportResult{Kept: []PorchlightKept{}}
	if in.CompanyID > 0 {
		if err := tx.QueryRow(`SELECT name FROM companies WHERE id = $1`, in.CompanyID).Scan(&res.CompanyName); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrCompanyNotFound
			}
			return nil, err
		}
		res.CompanyID = in.CompanyID
	} else {
		name := strings.TrimSpace(in.CompanyName)
		if name == "" {
			return nil, &CompanyScopeValidationError{Message: "pick a company or give a name for a new one"}
		}
		err := tx.QueryRow(`
INSERT INTO companies(name, nkey) VALUES ($1, $2)
ON CONFLICT (nkey) DO UPDATE SET updated_at = companies.updated_at
RETURNING id, name, (xmax = 0)`, name, companyNKey(name)).Scan(&res.CompanyID, &res.CompanyName, &res.CompanyCreated)
		if err != nil {
			return nil, err
		}
	}

	added, skipped, needsAttribution, err := insertScopeRulesTx(tx, res.CompanyID, rules, PorchlightReason)
	if err != nil {
		return nil, err
	}
	res.ScopeAdded, res.ScopeExisting = added, skipped

	scoped := &AssetStore{db: s.db, company: s, tx: tx}
	exported := in.ExportedAt.UTC().Format(time.RFC3339Nano)
	imported := importedAt.UTC().Format(time.RFC3339Nano)
	for _, d := range in.Domains {
		res.Domains++
		id, err := scoped.UpsertRootDomain(UpsertRootDomainReq{Domain: d.Name})
		if err != nil {
			return nil, fmt.Errorf("root domain %s: %w", d.Name, err)
		}
		res.RootDomains++
		mark := map[string]any{
			"source":      PorchlightReason,
			"domain":      d.Name,
			"verified_at": d.VerifiedAt.UTC().Format(time.RFC3339Nano),
			"hosts":       len(d.Hosts),
			"exported_at": exported,
			"imported_at": imported,
		}
		if err := porchlightLinkTx(tx, res, id, d.Name, "root_domain", mark); err != nil {
			return nil, err
		}
		for _, h := range d.Hosts {
			res.Hosts++
			if h.Name == d.Name {
				continue // the domain's own name is its root_domain row
			}
			id, err := scoped.UpsertSubdomain(UpsertSubdomainReq{Domain: h.Name})
			if err != nil {
				return nil, fmt.Errorf("subdomain %s: %w", h.Name, err)
			}
			res.Subdomains++
			var checked any
			if h.CheckedAt != nil {
				checked = h.CheckedAt.UTC().Format(time.RFC3339Nano)
			}
			mark := map[string]any{
				"source":      PorchlightReason,
				"domain":      d.Name,
				"checked_at":  checked,
				"exported_at": exported,
				"imported_at": imported,
			}
			if err := porchlightLinkTx(tx, res, id, h.Name, "subdomain", mark); err != nil {
				return nil, err
			}
		}
	}

	// Rules the import added can also own assets that were already stored.
	if needsAttribution {
		warning, err := recomputeAttributionTx(tx)
		if err != nil {
			return nil, fmt.Errorf("failed to recompute company attribution: %w", err)
		}
		logAttributionWarning(warning)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return res, nil
}

// porchlightLinkTx records extra.porchlight on one asset and links it to the
// import's company, unless another company holds it by an explicit link.
func porchlightLinkTx(tx *sql.Tx, res *PorchlightImportResult, assetID int64, name, typ string, mark map[string]any) error {
	blob, err := json.Marshal(mark)
	if err != nil {
		return err
	}
	var owner int64
	err = tx.QueryRow(`
UPDATE assets SET
    extra = extra || jsonb_build_object('porchlight', $2::jsonb),
    company_id = CASE
        WHEN company_source = 'explicit' AND company_id IS NOT NULL AND company_id <> $3 THEN company_id
        ELSE $3
    END,
    company_source = 'explicit'
WHERE id = $1
RETURNING company_id`, assetID, string(blob), res.CompanyID).Scan(&owner)
	if err != nil {
		return fmt.Errorf("%s %s: %w", typ, name, err)
	}
	if owner != res.CompanyID {
		kept := PorchlightKept{Name: name, Type: typ, CompanyID: owner}
		if err := tx.QueryRow(`SELECT name FROM companies WHERE id = $1`, owner).Scan(&kept.CompanyName); err != nil {
			return err
		}
		res.Kept = append(res.Kept, kept)
	}
	return nil
}

// PorchlightDomainRow is one imported domain as the Asset Sync page lists it:
// its root_domain asset, the company that holds it and what the last import
// recorded.
type PorchlightDomainRow struct {
	AssetID     int64  `json:"asset_id"`
	Domain      string `json:"domain"`
	CompanyID   *int64 `json:"company_id"`
	CompanyName string `json:"company_name"`
	VerifiedAt  string `json:"verified_at"`
	Hosts       int    `json:"hosts"`
	ExportedAt  string `json:"exported_at"`
	ImportedAt  string `json:"imported_at"`
}

// ListPorchlightDomains lists every root_domain asset an import has marked,
// by name.
func (s *CompanyStore) ListPorchlightDomains() ([]PorchlightDomainRow, error) {
	rows, err := s.db.Query(`
SELECT a.id, a.domain, a.company_id, COALESCE(c.name, ''),
       COALESCE(a.extra->'porchlight'->>'verified_at', ''),
       COALESCE((a.extra->'porchlight'->>'hosts')::int, 0),
       COALESCE(a.extra->'porchlight'->>'exported_at', ''),
       COALESCE(a.extra->'porchlight'->>'imported_at', '')
FROM assets a
LEFT JOIN companies c ON c.id = a.company_id
WHERE a.type = 'root_domain' AND a.extra->'porchlight' IS NOT NULL
ORDER BY a.domain`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PorchlightDomainRow{}
	for rows.Next() {
		var r PorchlightDomainRow
		if err := rows.Scan(&r.AssetID, &r.Domain, &r.CompanyID, &r.CompanyName,
			&r.VerifiedAt, &r.Hosts, &r.ExportedAt, &r.ImportedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
