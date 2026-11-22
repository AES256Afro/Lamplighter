package server

// Lamplighter: Find models (docs/LAMPLIGHTER-PLAN.md section 5, item 2).
//
// One button asks a short list of model servers what they serve: four fixed
// addresses (LM Studio and Ollama on this computer, and the same two ports on
// host.docker.internal, which is the computer running Docker, or Big Box's
// Ollama under BoxPilot) and the addresses the owner adds. It never sweeps a
// network: it asks only these.
//
// The fixed addresses are code-owned, like ARTEX's own default Ollama address
// in pgListModels, so their exact host:port may be dialled. Owner-added
// addresses go through ARTEX's model URL guard: a public address is allowed, a
// private or loopback one only when its host:port is listed in
// ARTEX_LLM_PRIVATE_ENDPOINTS. Every dial still passes the guard's check.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

const settingLamplighterModelAddresses = "lamplighter_model_addresses"

// lamplighterFixedModelAddresses are always checked, in this order.
var lamplighterFixedModelAddresses = []string{
	"http://127.0.0.1:1234",
	"http://127.0.0.1:11434",
	"http://host.docker.internal:1234",
	"http://host.docker.internal:11434",
}

// maxLamplighterModelAddresses caps the owner's list; it is a list of servers
// the owner knows, not a range.
const maxLamplighterModelAddresses = 32

// normalizeModelAddress reduces a server address to scheme://host:port with no
// path, so "http://box:8000/v1/" and "http://box:8000" are one entry. The /v1
// API root is added back where it is needed.
func normalizeModelAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("empty address")
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("invalid address %q", raw)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("address %q must use http or https", raw)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", fmt.Errorf("address %q must be scheme://host:port only", raw)
	}
	path := strings.TrimRight(u.Path, "/")
	if path != "" && path != "/v1" {
		return "", fmt.Errorf("address %q must have no path other than /v1", raw)
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || strings.ContainsAny(host, "*/") {
		return "", fmt.Errorf("address %q has no host", raw)
	}
	port, ok := urlEffectivePort(u)
	if !ok {
		return "", fmt.Errorf("address %q has an invalid port", raw)
	}
	return scheme + "://" + net.JoinHostPort(host, strconv.Itoa(port)), nil
}

func loadLamplighterModelAddresses(pg *db.DB) ([]string, error) {
	raw, ok, err := pg.GetSetting(settingLamplighterModelAddresses)
	if err != nil || !ok || raw == "" {
		return nil, err
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, fmt.Errorf("%s: %w", settingLamplighterModelAddresses, err)
	}
	return out, nil
}

// cleanModelAddresses normalizes, removes duplicates and the fixed addresses,
// and keeps the owner's order.
func cleanModelAddresses(in []string) ([]string, error) {
	fixed := map[string]bool{}
	for _, a := range lamplighterFixedModelAddresses {
		fixed[a] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, raw := range in {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		a, err := normalizeModelAddress(raw)
		if err != nil {
			return nil, err
		}
		if fixed[a] || seen[a] {
			continue
		}
		seen[a] = true
		out = append(out, a)
	}
	if len(out) > maxLamplighterModelAddresses {
		return nil, fmt.Errorf("at most %d addresses", maxLamplighterModelAddresses)
	}
	return out, nil
}

func (s *Server) lamplighterGetModelAddresses(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	added, err := loadLamplighterModelAddresses(pg)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"fixed": lamplighterFixedModelAddresses, "added": nonNilStrings(added)})
}

func (s *Server) lamplighterPutModelAddresses(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Added []string `json:"added"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	added, err := cleanModelAddresses(req.Added)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	raw, _ := json.Marshal(nonNilStrings(added))
	if err := pg.SetSetting(settingLamplighterModelAddresses, string(raw)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"fixed": lamplighterFixedModelAddresses, "added": nonNilStrings(added)})
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

// foundModel is one model a server lists, with the profile already made for it.
type foundModel struct {
	ID        string `json:"id"`
	ProfileID *int64 `json:"profile_id"`
}

// modelSourceResult is what one address answered.
type modelSourceResult struct {
	Address string       `json:"address"`
	Source  string       `json:"source"` // "fixed" | "added"
	OK      bool         `json:"ok"`
	Error   string       `json:"error,omitempty"`
	API     string       `json:"api,omitempty"` // which list answered: "v1/models" | "api/tags"
	Models  []foundModel `json:"models"`
}

// lamplighterModelClient builds the HTTP client for one address: no proxy, no
// redirects, every dial checked by ARTEX's model URL guard.
func (s *Server) lamplighterModelClient(ctx context.Context, address string, fixed bool) (*http.Client, error) {
	guard := newModelURLGuard(s)
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	port, _ := urlEffectivePort(u)
	if fixed {
		addrs, err := s.lookupModelIPs(ctx, u.Hostname())
		if err != nil || len(addrs) == 0 {
			return nil, fmt.Errorf("cannot resolve %s", u.Hostname())
		}
		for _, a := range addrs {
			guard.allowDialAddr(a, port)
		}
	} else if _, err := guard.validateURL(ctx, address+"/v1/models", "endpoint"); err != nil {
		return nil, fmt.Errorf("%w (a private address must be listed in %s)", err, LLMPrivateEndpointsEnv)
	}
	transport := &http.Transport{Proxy: nil}
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		transport = base.Clone()
		transport.Proxy = nil
	}
	dialCtx := (&net.Dialer{Timeout: 3 * time.Second, Control: guard.blockDial}).DialContext
	if s.modelDialContext != nil {
		dialCtx = s.modelDialContext
	}
	transport.DialContext = dialCtx
	return &http.Client{
		Transport: transport,
		Timeout:   8 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errors.New("redirects are not followed")
		},
	}, nil
}

// listServerModels asks one address for its models: the OpenAI-compatible
// /v1/models (LM Studio, Ollama, vLLM, llama.cpp, Unsloth Studio), then
// Ollama's own /api/tags.
func listServerModels(ctx context.Context, client *http.Client, address string) (api string, ids []string, err error) {
	type attempt struct {
		path  string
		parse func([]byte) ([]string, error)
	}
	attempts := []attempt{
		{"v1/models", func(b []byte) ([]string, error) {
			var body struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			if err := json.Unmarshal(b, &body); err != nil {
				return nil, err
			}
			var out []string
			for _, m := range body.Data {
				out = append(out, m.ID)
			}
			return out, nil
		}},
		{"api/tags", func(b []byte) ([]string, error) {
			var body struct {
				Models []struct {
					Name string `json:"name"`
				} `json:"models"`
			}
			if err := json.Unmarshal(b, &body); err != nil {
				return nil, err
			}
			var out []string
			for _, m := range body.Models {
				out = append(out, m.Name)
			}
			return out, nil
		}},
	}
	var errs []string
	for _, a := range attempts {
		req, rerr := http.NewRequestWithContext(ctx, http.MethodGet, address+"/"+a.path, nil)
		if rerr != nil {
			return "", nil, rerr
		}
		resp, derr := client.Do(req)
		if derr != nil {
			errs = append(errs, a.path+": "+derr.Error())
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			errs = append(errs, fmt.Sprintf("%s: HTTP %d", a.path, resp.StatusCode))
			continue
		}
		list, perr := a.parse(body)
		if perr != nil {
			errs = append(errs, a.path+": unexpected response")
			continue
		}
		var clean []string
		for _, id := range list {
			if id = strings.TrimSpace(id); id != "" {
				clean = append(clean, id)
			}
		}
		sort.Strings(clean)
		return a.path, clean, nil
	}
	return "", nil, errors.New(strings.Join(errs, "; "))
}

// profileBaseURL is the base URL Find models stores for an address: ARTEX's
// keyless "ollama" format appends /chat/completions to a /v1 root.
func profileBaseURL(address string) string { return address + "/v1" }

func sameModelProfile(p *db.LLMProfile, address, model string) bool {
	if p == nil || p.Model != model {
		return false
	}
	a, err := normalizeModelAddress(p.BaseURL)
	return err == nil && a == address
}

func (s *Server) lamplighterFindModels(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	added, err := loadLamplighterModelAddresses(pg)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	profiles, err := pg.ListProfiles()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	type candidate struct {
		address string
		fixed   bool
	}
	var cands []candidate
	for _, a := range lamplighterFixedModelAddresses {
		cands = append(cands, candidate{a, true})
	}
	for _, a := range added {
		cands = append(cands, candidate{a, false})
	}
	results := make([]modelSourceResult, 0, len(cands))
	for _, c := range cands {
		res := modelSourceResult{Address: c.address, Source: "added", Models: []foundModel{}}
		if c.fixed {
			res.Source = "fixed"
		}
		client, cerr := s.lamplighterModelClient(r.Context(), c.address, c.fixed)
		if cerr != nil {
			res.Error = cerr.Error()
			results = append(results, res)
			continue
		}
		api, ids, lerr := listServerModels(r.Context(), client, c.address)
		client.CloseIdleConnections()
		if lerr != nil {
			res.Error = lerr.Error()
			results = append(results, res)
			continue
		}
		res.OK, res.API = true, api
		for _, id := range ids {
			fm := foundModel{ID: id}
			for _, p := range profiles {
				if sameModelProfile(p, c.address, id) {
					pid := p.ID
					fm.ProfileID = &pid
					break
				}
			}
			res.Models = append(res.Models, fm)
		}
		results = append(results, res)
	}
	writeJSON(w, 200, map[string]any{"results": results})
}

// lamplighterCreateFoundProfiles makes a keyless profile for each chosen
// model. It only accepts addresses Find models checks, and skips a model that
// already has a profile at that address.
func (s *Server) lamplighterCreateFoundProfiles(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	var req struct {
		Items []struct {
			Address string `json:"address"`
			Model   string `json:"model"`
		} `json:"items"`
	}
	if err := decode(w, r, &req); err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	added, err := loadLamplighterModelAddresses(pg)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	known := map[string]bool{}
	for _, a := range append(append([]string{}, lamplighterFixedModelAddresses...), added...) {
		known[a] = true
	}
	profiles, err := pg.ListProfiles()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	type created struct {
		Address   string `json:"address"`
		Model     string `json:"model"`
		ProfileID int64  `json:"profile_id"`
		Existing  bool   `json:"existing"`
	}
	var out []created
	for _, it := range req.Items {
		address, err := normalizeModelAddress(it.Address)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		model := strings.TrimSpace(it.Model)
		if !known[address] || model == "" {
			writeErr(w, 400, fmt.Sprintf("%s is not one of the addresses Find models checks, or the model is empty", address))
			return
		}
		var existing *db.LLMProfile
		for _, p := range profiles {
			if sameModelProfile(p, address, model) {
				existing = p
				break
			}
		}
		if existing != nil {
			out = append(out, created{address, model, existing.ID, true})
			continue
		}
		u, _ := url.Parse(address)
		p := &db.LLMProfile{
			Name:      fmt.Sprintf("%s @ %s", model, u.Host),
			Format:    "ollama", // ARTEX's keyless local-server format; OpenAI protocol on the wire
			BaseURL:   profileBaseURL(address),
			Model:     model,
			Streaming: true,
		}
		id, err := pg.SaveProfile(p)
		if err != nil {
			writeErr(w, 500, err.Error())
			return
		}
		p.ID = id
		profiles = append(profiles, p)
		out = append(out, created{address, model, id, false})
	}
	if len(out) > 0 {
		s.invalidateProfileAgents()
		s.reapplyActiveProfile()
	}
	writeJSON(w, 200, map[string]any{"profiles": out})
}
