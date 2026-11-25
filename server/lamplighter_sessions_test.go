package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func lamplighterTestServer(t *testing.T) *Server {
	t.Helper()
	s := &Server{jwtKey: []byte("0123456789abcdef0123456789abcdef")}
	t.Cleanup(func() { lamplighterRevocations.Delete(s) })
	return s
}

func lamplighterCall(h http.Handler, method, path, token, contentType, body string) int {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		r.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code
}

func TestLamplighterLogoutEndsTheSession(t *testing.T) {
	s := lamplighterTestServer(t)
	tok, err := signJWT(s.jwtKey)
	if err != nil {
		t.Fatal(err)
	}
	other, _ := signJWTVersion(s.jwtKey, 0)
	time.Sleep(1100 * time.Millisecond) // a second token with a different iat
	other, _ = signJWTVersion(s.jwtKey, 0)
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	h := s.requireAuth(inner)

	if got := lamplighterCall(h, "GET", "/api/stats", tok, "", ""); got != 204 {
		t.Fatalf("before logout: %d", got)
	}
	r := httptest.NewRequest("POST", "/api/auth/logout", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	s.lamplighterLogout(w, r)
	if w.Code != 204 {
		t.Fatalf("logout: %d %s", w.Code, w.Body)
	}
	if got := lamplighterCall(h, "GET", "/api/stats", tok, "", ""); got != 401 {
		t.Errorf("after logout the token still works: %d", got)
	}
	if got := lamplighterCall(h, "GET", "/api/stats", other, "", ""); got != 204 {
		t.Errorf("logout ended another session: %d", got)
	}

	// A cookie logout from a foreign page is refused.
	r = httptest.NewRequest("POST", "/api/auth/logout", nil)
	r.AddCookie(&http.Cookie{Name: "artex_token", Value: other})
	r.Header.Set("Origin", "https://evil.example")
	w = httptest.NewRecorder()
	s.lamplighterLogout(w, r)
	if w.Code != 403 {
		t.Errorf("cross-origin cookie logout: %d", w.Code)
	}
}

func TestLamplighterExtensionTokenScope(t *testing.T) {
	s := lamplighterTestServer(t)
	w := httptest.NewRecorder()
	s.lamplighterExtensionToken(w, httptest.NewRequest("POST", "/api/lamplighter/extension-token", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"token"`) {
		t.Fatalf("issue: %d %s", w.Code, w.Body)
	}
	tok := strings.Split(strings.Split(w.Body.String(), `"token":"`)[1], `"`)[0]
	claims := &sessionClaims{}
	if _, err := jwt.ParseWithClaims(tok, claims, func(*jwt.Token) (any, error) { return s.jwtKey, nil }); err != nil {
		t.Fatal(err)
	}
	if d := time.Until(claims.ExpiresAt.Time); d < 29*24*time.Hour {
		t.Errorf("extension token lasts %s, want 30 days", d)
	}

	h := s.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{"POST", "/api/traffic/ingest", 204},
		{"GET", "/api/stats", 403},
		{"GET", "/api/traffic/ingest", 403},
		{"POST", "/api/lamplighter/extension-token", 403},
		{"POST", "/api/lamplighter/sessions/revoke-all", 403},
	} {
		if got := lamplighterCall(h, c.method, c.path, tok, "", ""); got != c.want {
			t.Errorf("extension token %s %s: %d, want %d", c.method, c.path, got, c.want)
		}
	}
	// A console token still reaches everything.
	console, _ := signJWT(s.jwtKey)
	if got := lamplighterCall(h, "GET", "/api/stats", console, "", ""); got != 204 {
		t.Errorf("console token: %d", got)
	}
}

func TestLamplighterAuthNeedsJSON(t *testing.T) {
	s := lamplighterTestServer(t)
	h := s.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for _, c := range []struct {
		path, ct string
		want     int
	}{
		{"/api/auth/login", "text/plain", 415},
		{"/api/auth/login", "", 415},
		{"/api/auth/init", "application/x-www-form-urlencoded", 415},
		{"/api/auth/change-password", "multipart/form-data; boundary=x", 415},
		{"/api/auth/login", "application/json", 204},
		{"/api/auth/login", "application/json; charset=utf-8", 204},
		{"/api/auth/logout", "", 204},
	} {
		if got := lamplighterCall(h, "POST", c.path, "", c.ct, `{"username":"ARTEX","password":"x"}`); got != c.want {
			t.Errorf("POST %s as %q: %d, want %d", c.path, c.ct, got, c.want)
		}
	}
}

func TestLamplighterCORS(t *testing.T) {
	h := cors(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	get := func(origin string) string {
		r := httptest.NewRequest("GET", "/api/health", nil)
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Header().Get("Access-Control-Allow-Origin")
	}
	t.Setenv(lamplighterCORSOriginEnv, "")
	if got := get("https://evil.example"); got != "" {
		t.Errorf("default: ACAO %q, want none", got)
	}
	t.Setenv(lamplighterCORSOriginEnv, "*")
	if got := get("http://localhost:5173"); got != "*" {
		t.Errorf("*: ACAO %q", got)
	}
	t.Setenv(lamplighterCORSOriginEnv, "http://localhost:5173, http://10.0.0.5:5173/")
	if got := get("http://10.0.0.5:5173"); got != "http://10.0.0.5:5173" {
		t.Errorf("listed origin: ACAO %q", got)
	}
	if got := get("https://evil.example"); got != "" {
		t.Errorf("unlisted origin: ACAO %q", got)
	}
}

func TestLamplighterLimitKey(t *testing.T) {
	for in, want := range map[string]string{
		"192.0.2.7":                 "192.0.2.7",
		"::ffff:192.0.2.7":          "192.0.2.7",
		"2001:db8:1:2:aaaa::1":      "2001:db8:1:2::/64",
		"2001:db8:1:2:bbbb:cccc::9": "2001:db8:1:2::/64",
		"2001:db8:1:3::1":           "2001:db8:1:3::/64",
		"not-an-ip":                 "not-an-ip",
	} {
		if got := lamplighterLimitKey(in); got != want {
			t.Errorf("lamplighterLimitKey(%q) = %q, want %q", in, got, want)
		}
	}
}
