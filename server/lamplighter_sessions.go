package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"mime"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Lamplighter: console sessions (audit milestone M4).
//
// ARTEX's sign-out cleared the browser's copy of the token, and the token
// stayed valid on the server for its seven days; changing the password was the
// only way to end it. Lamplighter adds:
//
//   - POST /api/auth/logout ends the session that calls it: the token's hash
//     goes on a list that sessionOK refuses until the token would expire.
//   - POST /api/lamplighter/sessions/revoke-all ends every session, the
//     extension's included, by moving the password version on, as a password
//     change does.
//   - POST /api/lamplighter/extension-token issues the browser extension a
//     token that can only send captured traffic (POST /api/traffic/ingest).
//     ARTEX had the operator paste the console's own token into it.

const (
	lamplighterRevokedKey    = "lamplighter.revoked_sessions"
	lamplighterIngestAud     = "lamplighter-ingest"
	lamplighterIngestPath    = "/api/traffic/ingest"
	lamplighterExtensionTTL  = 30 * 24 * time.Hour
	lamplighterCORSOriginEnv = "LAMPLIGHTER_CORS_ORIGINS"
)

type lamplighterRevoked struct {
	mu     sync.Mutex
	loaded bool
	exp    map[string]int64 // sha256 of the token -> its expiry, unix seconds
}

var lamplighterRevocations sync.Map // *Server -> *lamplighterRevoked

func (s *Server) lamplighterRevokedSet() *lamplighterRevoked {
	v, _ := lamplighterRevocations.LoadOrStore(s, &lamplighterRevoked{exp: map[string]int64{}})
	return v.(*lamplighterRevoked)
}

func lamplighterTokenHash(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

// load reads the list once from settings. A read that fails is tried again on
// the next check; until then only revocations made by this process count.
func (rv *lamplighterRevoked) load(s *Server) {
	if rv.loaded || s.m == nil || s.m.pg == nil {
		return
	}
	raw, ok, err := s.m.pg.GetSetting(lamplighterRevokedKey)
	if err != nil {
		return
	}
	rv.loaded = true
	if !ok || raw == "" {
		return
	}
	stored := map[string]int64{}
	if err := json.Unmarshal([]byte(raw), &stored); err != nil {
		log.Printf("[auth] %s is not readable JSON; ignoring it: %v", lamplighterRevokedKey, err)
		return
	}
	for k, v := range stored {
		rv.exp[k] = v
	}
}

// lamplighterSessionRevoked reports whether tok was signed out.
func (s *Server) lamplighterSessionRevoked(tok string) bool {
	rv := s.lamplighterRevokedSet()
	rv.mu.Lock()
	defer rv.mu.Unlock()
	rv.load(s)
	_, revoked := rv.exp[lamplighterTokenHash(tok)]
	return revoked
}

// lamplighterRevoke adds tok to the list, drops entries past their expiry and
// saves the list.
func (s *Server) lamplighterRevoke(tok string, exp time.Time) error {
	rv := s.lamplighterRevokedSet()
	rv.mu.Lock()
	defer rv.mu.Unlock()
	rv.load(s)
	now := time.Now().Unix()
	for k, v := range rv.exp {
		if v < now {
			delete(rv.exp, k)
		}
	}
	rv.exp[lamplighterTokenHash(tok)] = exp.Unix()
	if s.m == nil || s.m.pg == nil {
		return nil
	}
	b, err := json.Marshal(rv.exp)
	if err != nil {
		return err
	}
	return s.m.pg.SetSetting(lamplighterRevokedKey, string(b))
}

// lamplighterClaims reads a token this server signed. ok is false for any
// token that does not verify.
func (s *Server) lamplighterClaims(tok string) (*sessionClaims, bool) {
	claims := &sessionClaims{}
	t, err := jwt.ParseWithClaims(tok, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtKey, nil
	})
	if err != nil || !t.Valid {
		return nil, false
	}
	return claims, true
}

// lamplighterScopeAllows reports whether tok may make request r. Console tokens
// carry no audience and may make any request; an extension token may only send
// captured traffic.
func (s *Server) lamplighterScopeAllows(tok string, r *http.Request) bool {
	claims, ok := s.lamplighterClaims(tok)
	if !ok {
		return false
	}
	if !slices.Contains(claims.Audience, lamplighterIngestAud) {
		return true
	}
	return r.Method == http.MethodPost && r.URL.Path == lamplighterIngestPath
}

// POST /api/auth/logout — ends the calling session. Exempt from requireAuth
// like the other /api/auth routes; a token that does not verify is simply
// cleared. A cookie session must come from the console's own origin, so a
// foreign page cannot sign the operator out.
func (s *Server) lamplighterLogout(w http.ResponseWriter, r *http.Request) {
	if cookieAuthenticated(r) && !sameOrigin(r) {
		writeErr(w, 403, "cross-origin request refused")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "artex_token", Value: "", Path: "/", MaxAge: -1, SameSite: http.SameSiteLaxMode, Secure: s.isHTTPS(r)})
	tok := extractToken(r)
	if tok == "" || !s.sessionOK(tok) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	claims, ok := s.lamplighterClaims(tok)
	exp := time.Now().Add(lamplighterExtensionTTL)
	if ok && claims.ExpiresAt != nil {
		exp = claims.ExpiresAt.Time
	}
	if err := s.lamplighterRevoke(tok, exp); err != nil {
		writeErr(w, 503, "the session could not be ended: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/lamplighter/sessions/revoke-all — ends every session by moving the
// password version on. The caller signs in again.
func (s *Server) lamplighterRevokeAll(w http.ResponseWriter, r *http.Request) {
	pg := s.pg(w)
	if pg == nil {
		return
	}
	hash, ok, err := pg.GetSetting(s.passwordHashKey())
	if err != nil || !ok || hash == "" {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	version, err := pg.RotatePassword(s.passwordHashKey(), hash, s.passwordVersionKey())
	if err != nil {
		writeErr(w, 500, "the sessions could not be ended: "+err.Error())
		return
	}
	s.applyPasswordVersion(version)
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/lamplighter/extension-token — a 30-day token for the browser
// extension that can only send captured traffic.
func (s *Server) lamplighterExtensionToken(w http.ResponseWriter, r *http.Request) {
	if s.pwdState.Load() == pwdUnreadable {
		writeErr(w, 503, errDataSourceUnavailable)
		return
	}
	now := time.Now()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, sessionClaims{
		Pwd: s.pwdVersion.Load(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "ARTEX",
			Audience:  jwt.ClaimStrings{lamplighterIngestAud},
			ExpiresAt: jwt.NewNumericDate(now.Add(lamplighterExtensionTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}).SignedString(s.jwtKey)
	if err != nil {
		writeErr(w, 500, "token generation failed")
		return
	}
	writeJSON(w, 200, map[string]any{"token": tok, "expires_at": now.Add(lamplighterExtensionTTL).UTC().Format(time.RFC3339)})
}

// lamplighterAuthBodyOK requires a JSON body on the sign-in routes. A foreign
// page can send a "simple" text/plain POST without the browser asking first;
// it cannot send application/json that way.
func lamplighterAuthBodyOK(r *http.Request) bool {
	if r.Method != http.MethodPost {
		return true
	}
	switch r.URL.Path {
	case "/api/auth/login", "/api/auth/init", "/api/auth/change-password":
	default:
		return true
	}
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mt == "application/json"
}

// lamplighterCORSOrigin returns the Access-Control-Allow-Origin value for r,
// or "" for none. ARTEX sent "*" on every /api response, sign-in included. The
// console is served from the API's own origin and needs no CORS; only
// "next dev", whose event streams go straight to :8787, does. dev.sh sets
// LAMPLIGHTER_CORS_ORIGINS for that.
func lamplighterCORSOrigin(r *http.Request) string {
	allowed := strings.TrimSpace(os.Getenv(lamplighterCORSOriginEnv))
	if allowed == "" {
		return ""
	}
	if allowed == "*" {
		return "*"
	}
	origin := r.Header.Get("Origin")
	for _, a := range strings.Split(allowed, ",") {
		if a = strings.TrimRight(strings.TrimSpace(a), "/"); a != "" && strings.EqualFold(a, origin) {
			return origin
		}
	}
	return ""
}

// lamplighterLimitKey is the bucket a sign-in attempt counts against: the
// address, or for IPv6 its /64. One host on a LAN can take many addresses in
// its /64 (SLAAC, privacy addresses) and would otherwise get a fresh bucket
// with each.
func lamplighterLimitKey(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	a = a.Unmap()
	if !a.Is6() {
		return a.String()
	}
	p, err := a.Prefix(64)
	if err != nil {
		return ip
	}
	return p.String()
}

func (s *Server) registerLamplighterSessionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/logout", s.lamplighterLogout)
	mux.HandleFunc("POST /api/lamplighter/sessions/revoke-all", s.lamplighterRevokeAll)
	mux.HandleFunc("POST /api/lamplighter/extension-token", s.lamplighterExtensionToken)
}
