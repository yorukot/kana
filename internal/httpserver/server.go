// Package httpserver exposes the JSON API and the embedded frontend.
package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kana/internal/auth"
	"kana/internal/review"
)

const (
	cookieName    = "kana_session"
	maxBodyBytes  = 1 << 20
	maxEvents     = 500
	maxExtraCards = 46
)

// Config holds the dependencies and deployment settings of the server.
type Config struct {
	Auth   *auth.Service
	Review *review.Service
	Assets fs.FS
	Log    *slog.Logger
	// PublicURL is the address users type, if it differs from the listen
	// address. An https URL makes the session cookie Secure.
	PublicURL *url.URL
	// TrustProxy honours X-Forwarded-For and X-Forwarded-Proto. Only enable it
	// behind a reverse proxy that sets them.
	TrustProxy bool
	Version    string
}

type server struct{ Config }

// New returns the complete HTTP handler.
func New(cfg Config) (http.Handler, error) {
	s := &server{cfg}
	static, err := newStatic(cfg.Assets)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": s.Version})
	})
	mux.Handle("GET /api/session", s.handle(s.session))
	mux.Handle("POST /api/login", s.handle(s.login))
	mux.Handle("POST /api/logout", s.handle(s.logout))

	mux.Handle("GET /api/dashboard", s.private(s.dashboard))
	mux.Handle("GET /api/kana", s.private(s.reference))
	mux.Handle("GET /api/kana/{id}", s.private(s.character))
	mux.Handle("GET /api/queue", s.private(s.queue))
	mux.Handle("POST /api/reviews", s.private(s.reviews))
	mux.Handle("GET /api/stats", s.private(s.stats))
	mux.Handle("GET /api/settings", s.private(s.settings))
	mux.Handle("PATCH /api/settings", s.private(s.saveSettings))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "No such API endpoint.")
	})
	mux.Handle("/", static)

	// Reject cross-site writes using Sec-Fetch-Site and Origin. Together with
	// the SameSite cookie and the JSON content type this covers CSRF.
	csrf := http.NewCrossOriginProtection()
	if cfg.PublicURL != nil {
		if err := csrf.AddTrustedOrigin(cfg.PublicURL.Scheme + "://" + cfg.PublicURL.Host); err != nil {
			return nil, fmt.Errorf("public URL: %w", err)
		}
	}
	csrf.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusForbidden, "cross_origin", "Cross-origin requests are not allowed.")
	}))
	return s.headers(csrf.Handler(mux)), nil
}

func (s *server) headers(next http.Handler) http.Handler {
	const csp = "default-src 'none'; script-src 'self'; style-src 'self'; style-src-attr 'unsafe-inline'; " +
		"img-src 'self' data:; font-src 'self'; connect-src 'self'; media-src 'self'; manifest-src 'self'; " +
		"worker-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		if s.secure(r) {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

// apiFunc handles an API request and returns the value to encode.
type apiFunc func(w http.ResponseWriter, r *http.Request) (any, error)

// apiError is an error the client is meant to see.
type apiError struct {
	status        int
	code, message string
	field         string
}

func (e *apiError) Error() string { return e.message }

func (s *server) handle(fn apiFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		v, err := fn(w, r)
		var visible *apiError
		var invalid *review.ValidationError
		switch {
		case err == nil && v == nil:
			w.WriteHeader(http.StatusNoContent)
		case err == nil:
			writeJSON(w, http.StatusOK, v)
		case errors.As(err, &visible):
			writeJSON(w, visible.status, errorBody{errorInfo{visible.code, visible.message, visible.field}})
		case errors.As(err, &invalid):
			writeJSON(w, http.StatusUnprocessableEntity, errorBody{errorInfo{"invalid", invalid.Message, invalid.Field}})
		case errors.Is(err, context.Canceled) && r.Context().Err() != nil:
			// The client has gone; there is nobody to answer.
		default:
			s.Log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
			writeError(w, http.StatusInternalServerError, "internal", "Something went wrong on the server.")
		}
	})
}

// private wraps fn so that it only runs with a valid session.
func (s *server) private(fn apiFunc) http.Handler {
	return s.handle(func(w http.ResponseWriter, r *http.Request) (any, error) {
		if _, err := s.authenticate(w, r); err != nil {
			return nil, err
		}
		return fn(w, r)
	})
}

func (s *server) authenticate(w http.ResponseWriter, r *http.Request) (auth.Session, error) {
	var token string
	if c, err := r.Cookie(cookieName); err == nil {
		token = c.Value
	}
	sess, err := s.Auth.Validate(r.Context(), token)
	if errors.Is(err, auth.ErrNoSession) {
		return sess, &apiError{status: http.StatusUnauthorized, code: "unauthenticated", message: "Please log in."}
	}
	if err == nil && sess.Renewed {
		s.setCookie(w, r, token, sess.Expires)
	}
	return sess, err
}

func (s *server) setCookie(w http.ResponseWriter, r *http.Request, token string, expires time.Time) {
	c := &http.Cookie{
		Name: cookieName, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: s.secure(r), SameSite: http.SameSiteLaxMode,
	}
	if token == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (s *server) secure(r *http.Request) bool {
	return r.TLS != nil ||
		s.PublicURL != nil && s.PublicURL.Scheme == "https" ||
		s.TrustProxy && r.Header.Get("X-Forwarded-Proto") == "https"
}

// clientKey identifies a caller for rate limiting. IPv6 clients are grouped by
// /64, since one client usually controls a whole prefix.
func (s *server) clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if s.TrustProxy {
		// The last entry is the one our own proxy added.
		if parts := strings.Split(r.Header.Get("X-Forwarded-For"), ","); strings.TrimSpace(parts[len(parts)-1]) != "" {
			host = strings.TrimSpace(parts[len(parts)-1])
		}
	}
	ip, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	ip = ip.Unmap().WithZone("")
	if ip.Is6() {
		if p, err := ip.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip.String()
}

// --- handlers ---

type sessionInfo struct {
	Authenticated bool       `json:"authenticated"`
	ExpiresAt     *time.Time `json:"expiresAt"`
	ServerTime    time.Time  `json:"serverTime"`
	Version       string     `json:"version"`
}

func (s *server) session(w http.ResponseWriter, r *http.Request) (any, error) {
	info := sessionInfo{ServerTime: time.Now().UTC(), Version: s.Version}
	sess, err := s.authenticate(w, r)
	var denied *apiError
	if errors.As(err, &denied) {
		return info, nil // "not logged in" is a valid answer here
	}
	if err != nil {
		return nil, err
	}
	expires := sess.Expires.UTC()
	info.Authenticated, info.ExpiresAt = true, &expires
	return info, nil
}

func (s *server) login(w http.ResponseWriter, r *http.Request) (any, error) {
	var body struct {
		Password string `json:"password"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return nil, err
	}
	client := s.clientKey(r)
	token, expires, err := s.Auth.Login(r.Context(), client, body.Password)
	var limited *auth.LimitedError
	switch {
	case errors.As(err, &limited):
		seconds := int(math.Ceil(limited.RetryAfter.Seconds()))
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		return nil, &apiError{status: http.StatusTooManyRequests, code: "rate_limited",
			message: fmt.Sprintf("Too many attempts. Try again in %s.", humanWait(seconds))}
	case errors.Is(err, auth.ErrWrongPassword):
		s.Log.Warn("failed login", "client", client)
		return nil, &apiError{status: http.StatusUnauthorized, code: "wrong_password", message: "That password is not right."}
	case err != nil:
		return nil, err
	}
	s.setCookie(w, r, token, expires)
	expires = expires.UTC()
	return sessionInfo{Authenticated: true, ExpiresAt: &expires, ServerTime: time.Now().UTC(), Version: s.Version}, nil
}

func humanWait(seconds int) string {
	if seconds < 90 {
		return fmt.Sprintf("%d seconds", seconds)
	}
	return fmt.Sprintf("%d minutes", (seconds+59)/60)
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) (any, error) {
	if c, err := r.Cookie(cookieName); err == nil {
		if err := s.Auth.Logout(r.Context(), c.Value); err != nil {
			return nil, err
		}
	}
	s.setCookie(w, r, "", time.Unix(0, 0))
	return nil, nil
}

func (s *server) dashboard(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.Review.Dashboard(r.Context())
}

func (s *server) reference(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.Review.Reference(r.Context())
}

func (s *server) character(_ http.ResponseWriter, r *http.Request) (any, error) {
	d, err := s.Review.Character(r.Context(), r.PathValue("id"))
	if errors.Is(err, review.ErrNotFound) {
		return nil, &apiError{status: http.StatusNotFound, code: "not_found", message: "No such character."}
	}
	return d, err
}

func (s *server) queue(_ http.ResponseWriter, r *http.Request) (any, error) {
	mode := review.Mode(r.URL.Query().Get("mode"))
	if mode == "" {
		mode = review.ModeMixed
	}
	if !mode.Valid() {
		return nil, &review.ValidationError{Field: "mode", Message: "must be mixed, hiragana, katakana or listening"}
	}
	extra, err := intParam(r, "extra", 0, 0, maxExtraCards)
	if err != nil {
		return nil, err
	}
	return s.Review.Queue(r.Context(), mode, extra)
}

func (s *server) reviews(w http.ResponseWriter, r *http.Request) (any, error) {
	var body struct {
		Events []review.Event `json:"events"`
	}
	if err := readJSON(w, r, &body); err != nil {
		return nil, err
	}
	if len(body.Events) == 0 || len(body.Events) > maxEvents {
		return nil, &review.ValidationError{Field: "events", Message: fmt.Sprintf("must contain between 1 and %d events", maxEvents)}
	}
	results, err := s.Review.Submit(r.Context(), body.Events)
	return map[string]any{"results": results}, err
}

func (s *server) stats(_ http.ResponseWriter, r *http.Request) (any, error) {
	days, err := intParam(r, "days", 30, 7, 365)
	if err != nil {
		return nil, err
	}
	return s.Review.Stats(r.Context(), days)
}

func (s *server) settings(_ http.ResponseWriter, r *http.Request) (any, error) {
	return s.Review.Settings(r.Context())
}

// saveSettings merges the given fields into the stored settings.
func (s *server) saveSettings(w http.ResponseWriter, r *http.Request) (any, error) {
	v, err := s.Review.Settings(r.Context())
	if err != nil {
		return nil, err
	}
	if err := readJSON(w, r, &v); err != nil {
		return nil, err
	}
	return v, s.Review.SaveSettings(r.Context(), v)
}

// --- helpers ---

type errorBody struct {
	Error errorInfo `json:"error"`
}

type errorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{errorInfo{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // a failure here means the client went away
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
		return &apiError{status: http.StatusUnsupportedMediaType, code: "unsupported_media_type", message: "Send JSON."}
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	err := dec.Decode(v)
	if err == nil {
		if _, extra := dec.Token(); extra != io.EOF {
			err = errors.New("unexpected data after the JSON value")
		}
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return &apiError{status: http.StatusRequestEntityTooLarge, code: "too_large", message: "The request is too large."}
	}
	if err != nil {
		return &apiError{status: http.StatusBadRequest, code: "bad_json", message: "The request body is not valid: " + err.Error()}
	}
	return nil
}

func intParam(r *http.Request, name string, fallback, low, high int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < low || n > high {
		return 0, &review.ValidationError{Field: name, Message: fmt.Sprintf("must be between %d and %d", low, high)}
	}
	return n, nil
}
