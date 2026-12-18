package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"kana/internal/auth"
	"kana/internal/database"
	"kana/internal/review"
)

type client struct {
	*testing.T
	handler http.Handler
	cookie  *http.Cookie
	header  http.Header
}

func newClient(t *testing.T, change func(*Config)) *client {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "kana.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a, _, err := auth.New(ctx, db, auth.Config{Password: "secret"}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{
		Auth: a, Review: review.NewService(db, time.Now), Log: slog.New(slog.DiscardHandler), Version: "test",
		Assets: fstest.MapFS{
			"index.html":       {Data: []byte("<!doctype html><title>Kana</title>" + strings.Repeat(" ", 500))},
			"assets/app-x1.js": {Data: []byte(strings.Repeat("console.log(1);", 100))},
			"audio/a.mp3":      {Data: bytes.Repeat([]byte{1, 2, 3, 4}, 100)},
		},
	}
	if change != nil {
		change(&cfg)
	}
	h, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return &client{T: t, handler: h, header: http.Header{}}
}

func (c *client) do(method, path string, body any) *httptest.ResponseRecorder {
	c.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			c.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	r := httptest.NewRequest(method, path, reader)
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.header {
		r.Header[k] = v
	}
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, r)
	return w
}

func (c *client) expect(w *httptest.ResponseRecorder, status int) map[string]any {
	c.Helper()
	if w.Code != status {
		c.Fatalf("status = %d, want %d: %s", w.Code, status, w.Body)
	}
	var v map[string]any
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
			c.Fatal(err)
		}
	}
	return v
}

func (c *client) login() {
	c.Helper()
	w := c.do("POST", "/api/login", map[string]string{"password": "secret"})
	c.expect(w, 200)
	c.cookie = w.Result().Cookies()[0]
}

func TestPrivateEndpointsRequireASession(t *testing.T) {
	c := newClient(t, nil)
	for _, e := range []string{"GET /api/dashboard", "GET /api/kana", "GET /api/kana/a", "GET /api/queue",
		"POST /api/reviews", "GET /api/stats", "GET /api/settings", "PATCH /api/settings"} {
		method, path, _ := strings.Cut(e, " ")
		if w := c.do(method, path, map[string]any{}); w.Code != http.StatusUnauthorized {
			t.Errorf("%s = %d", e, w.Code)
		}
	}
	if v := c.expect(c.do("GET", "/api/session", nil), 200); v["authenticated"] != false {
		t.Errorf("session = %v", v)
	}
}

func TestLoginAndLogout(t *testing.T) {
	c := newClient(t, nil)
	c.expect(c.do("POST", "/api/login", map[string]string{"password": "nope"}), 401)
	c.login()
	if !c.cookie.HttpOnly || c.cookie.SameSite != http.SameSiteLaxMode || c.cookie.Secure {
		t.Errorf("cookie = %+v", c.cookie)
	}
	if v := c.expect(c.do("GET", "/api/session", nil), 200); v["authenticated"] != true {
		t.Errorf("session = %v", v)
	}
	w := c.do("GET", "/api/dashboard", nil)
	c.expect(w, 200)
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("private responses must not be cached")
	}
	w = c.do("POST", "/api/logout", map[string]any{})
	c.expect(w, 204)
	if got := w.Result().Cookies()[0]; got.MaxAge != -1 {
		t.Errorf("logout cookie = %+v", got)
	}
	c.expect(c.do("GET", "/api/dashboard", nil), 401) // the old cookie is dead
}

func TestLoginRateLimit(t *testing.T) {
	c := newClient(t, nil)
	var w *httptest.ResponseRecorder
	for range 6 {
		w = c.do("POST", "/api/login", map[string]string{"password": "nope"})
	}
	c.expect(w, 429)
	if w.Header().Get("Retry-After") != "30" {
		t.Errorf("Retry-After = %q", w.Header().Get("Retry-After"))
	}
	// Without TrustProxy, a forged header must not reset the limit.
	c.header.Set("X-Forwarded-For", "203.0.113.9")
	c.expect(c.do("POST", "/api/login", map[string]string{"password": "secret"}), 429)
}

func TestSecureCookieBehindHTTPS(t *testing.T) {
	public, _ := url.Parse("https://kana.example.com")
	c := newClient(t, func(cfg *Config) { cfg.PublicURL = public })
	c.login()
	if !c.cookie.Secure {
		t.Error("cookie must be Secure when the public URL is https")
	}
}

func TestCrossOriginWritesAreRejected(t *testing.T) {
	c := newClient(t, nil)
	c.login()
	c.header.Set("Sec-Fetch-Site", "cross-site")
	c.expect(c.do("PATCH", "/api/settings", map[string]any{"newPerDay": 1}), 403)
	c.header = http.Header{"Origin": {"https://evil.example"}}
	c.expect(c.do("POST", "/api/logout", map[string]any{}), 403)
	c.header = http.Header{"Content-Type": {"text/plain"}}
	c.expect(c.do("PATCH", "/api/settings", map[string]any{"newPerDay": 1}), 415)
	c.header = http.Header{"Sec-Fetch-Site": {"same-origin"}}
	c.expect(c.do("PATCH", "/api/settings", map[string]any{"newPerDay": 1}), 200)
}

func TestPracticeRoundTrip(t *testing.T) {
	c := newClient(t, nil)
	c.login()
	q := c.expect(c.do("GET", "/api/queue?mode=hiragana", nil), 200)
	cards := q["cards"].([]any)
	if len(cards) != 5 {
		t.Fatalf("queue has %d cards", len(cards))
	}
	first := cards[0].(map[string]any)
	event := map[string]any{"id": "5b7c1c1e-0000-4000-8000-000000000001", "cardId": first["id"], "baseVersion": first["version"],
		"answer": "A ", "responseMs": 1200, "reviewedAt": time.Now().UTC().Format(time.RFC3339Nano)}
	send := func() map[string]any {
		v := c.expect(c.do("POST", "/api/reviews", map[string]any{"events": []any{event}}), 200)
		return v["results"].([]any)[0].(map[string]any)
	}
	if r := send(); r["outcome"] != "applied" || r["correct"] != true || r["duplicate"] != false {
		t.Errorf("first = %v", r)
	}
	if r := send(); r["duplicate"] != true {
		t.Errorf("retry = %v", r)
	}
	// The client cannot smuggle in scheduling state.
	event["stability"] = 999
	c.expect(c.do("POST", "/api/reviews", map[string]any{"events": []any{event}}), 400)

	d := c.expect(c.do("GET", "/api/kana/a", nil), 200)
	if len(d["history"].([]any)) != 1 {
		t.Errorf("history = %v", d["history"])
	}
	s := c.expect(c.do("GET", "/api/stats?days=7", nil), 200)
	if s["observed"].(map[string]any)["reviews"] != 1.0 {
		t.Errorf("stats = %v", s["observed"])
	}
}

func TestInputValidation(t *testing.T) {
	c := newClient(t, nil)
	c.login()
	c.expect(c.do("GET", "/api/queue?mode=kanji", nil), 422)
	c.expect(c.do("GET", "/api/queue?extra=9999", nil), 422)
	c.expect(c.do("GET", "/api/stats?days=zero", nil), 422)
	c.expect(c.do("GET", "/api/kana/ga", nil), 404)
	c.expect(c.do("GET", "/api/nothing", nil), 404)
	c.expect(c.do("POST", "/api/reviews", map[string]any{"events": []any{}}), 422)
	c.expect(c.do("POST", "/api/reviews", map[string]any{"events": strings.Repeat("x", maxBodyBytes)}), 413)

	v := c.expect(c.do("PATCH", "/api/settings", map[string]any{"desiredRetention": 1.5}), 422)
	if v["error"].(map[string]any)["field"] != "desiredRetention" {
		t.Errorf("error = %v", v)
	}
	v = c.expect(c.do("PATCH", "/api/settings", map[string]any{"newPerDay": 8}), 200)
	if v["newPerDay"] != 8.0 || v["timezone"] != "Asia/Taipei" {
		t.Errorf("a partial update must keep other fields: %v", v)
	}
}

func TestStaticFiles(t *testing.T) {
	c := newClient(t, nil)
	for path, want := range map[string]struct {
		status       int
		contentType  string
		cacheControl string
	}{
		"/":                 {200, "text/html; charset=utf-8", "no-cache"},
		"/chart":            {200, "text/html; charset=utf-8", "no-cache"},
		"/assets/app-x1.js": {200, "text/javascript; charset=utf-8", "public, max-age=31536000, immutable"},
		"/audio/a.mp3":      {200, "audio/mpeg", "no-cache"},
		"/missing.js":       {404, "text/plain; charset=utf-8", ""},
	} {
		w := c.do("GET", path, nil)
		if w.Code != want.status || w.Header().Get("Content-Type") != want.contentType || w.Header().Get("Cache-Control") != want.cacheControl {
			t.Errorf("%s = %d %v", path, w.Code, w.Header())
		}
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s has no CSP", path)
		}
	}

	c.header.Set("Accept-Encoding", "gzip")
	w := c.do("GET", "/assets/app-x1.js", nil)
	if w.Header().Get("Content-Encoding") != "gzip" {
		t.Error("scripts should be compressed")
	}
	c.header.Set("If-None-Match", w.Header().Get("ETag"))
	if w := c.do("GET", "/assets/app-x1.js", nil); w.Code != http.StatusNotModified {
		t.Errorf("revalidation = %d", w.Code)
	}
	c.header = http.Header{"Range": {"bytes=0-3"}}
	if w := c.do("GET", "/audio/a.mp3", nil); w.Code != http.StatusPartialContent || w.Body.Len() != 4 {
		t.Errorf("range = %d, %d bytes", w.Code, w.Body.Len())
	}
	c.header = http.Header{}
	if w := c.do("POST", "/", nil); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST / = %d", w.Code)
	}
}

func TestClientKey(t *testing.T) {
	direct, proxied := &server{}, &server{Config{TrustProxy: true}}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "[2001:db8:1:2:3:4:5:6]:999"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.7")
	if got := direct.clientKey(r); got != "2001:db8:1:2::/64" {
		t.Errorf("direct = %s", got)
	}
	if got := proxied.clientKey(r); got != "203.0.113.7" {
		t.Errorf("proxied = %s", got)
	}
}
