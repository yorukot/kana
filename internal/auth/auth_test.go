package auth

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"kana/internal/database"
)

func init() { bcryptCost = bcrypt.MinCost }

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func setup(t *testing.T) (*sql.DB, *clock) {
	t.Helper()
	db, err := database.Open(context.Background(), filepath.Join(t.TempDir(), "kana.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db, &clock{time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
}

func service(t *testing.T, db *sql.DB, c *clock, cfg Config) (*Service, string) {
	t.Helper()
	s, generated, err := New(context.Background(), db, cfg, c.now)
	if err != nil {
		t.Fatal(err)
	}
	return s, generated
}

func TestLoginSessionLogout(t *testing.T) {
	ctx := context.Background()
	db, c := setup(t)
	s, _ := service(t, db, c, Config{Password: "correct horse"})

	if _, _, err := s.Login(ctx, "ip", "wrong"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	token, _, err := s.Login(ctx, "ip", "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Validate(ctx, token); err != nil {
		t.Fatalf("fresh session: %v", err)
	}
	var leaked int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sessions WHERE CAST(token_hash AS TEXT) = ?`, token).Scan(&leaked); err != nil || leaked != 0 {
		t.Errorf("raw token stored in the database")
	}
	for _, bad := range []string{"", "nonsense", token + "x"} {
		if _, err := s.Validate(ctx, bad); !errors.Is(err, ErrNoSession) {
			t.Errorf("Validate(%q) = %v", bad, err)
		}
	}
	if err := s.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Validate(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Errorf("after logout: %v", err)
	}
}

func TestSessionExpiresAndRenews(t *testing.T) {
	ctx := context.Background()
	db, c := setup(t)
	s, _ := service(t, db, c, Config{Password: "pw"})
	idle, _, _ := s.Login(ctx, "ip", "pw")
	active, _, _ := s.Login(ctx, "ip", "pw")

	c.t = c.t.Add(SessionLifetime - time.Hour)
	sess, err := s.Validate(ctx, active)
	if err != nil || !sess.Renewed {
		t.Fatalf("active session: %+v %v", sess, err)
	}
	if sess, _ := s.Validate(ctx, active); sess.Renewed {
		t.Error("session renewed twice in a row")
	}
	c.t = c.t.Add(2 * time.Hour)
	if _, err := s.Validate(ctx, active); err != nil {
		t.Errorf("renewed session: %v", err)
	}
	if _, err := s.Validate(ctx, idle); !errors.Is(err, ErrNoSession) {
		t.Errorf("idle session should have expired: %v", err)
	}
}

func TestPasswordChangeRevokesSessions(t *testing.T) {
	ctx := context.Background()
	db, c := setup(t)
	s, _ := service(t, db, c, Config{Password: "old"})
	token, _, _ := s.Login(ctx, "ip", "old")

	s, _ = service(t, db, c, Config{Password: "old"})
	if _, err := s.Validate(ctx, token); err != nil {
		t.Errorf("restart with the same password dropped the session: %v", err)
	}
	s, _ = service(t, db, c, Config{Password: "new"})
	if _, err := s.Validate(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Errorf("session survived a password change: %v", err)
	}
}

func TestGeneratedPassword(t *testing.T) {
	ctx := context.Background()
	db, c := setup(t)
	s, generated := service(t, db, c, Config{})
	if len(generated) != 19 {
		t.Fatalf("generated = %q", generated)
	}
	if _, _, err := s.Login(ctx, "ip", generated); err != nil {
		t.Error(err)
	}
	s, again := service(t, db, c, Config{})
	if again != "" {
		t.Error("a second start must not generate another password")
	}
	if _, _, err := s.Login(ctx, "ip", generated); err != nil {
		t.Errorf("generated password stopped working after restart: %v", err)
	}
}

func TestPasswordHash(t *testing.T) {
	ctx := context.Background()
	db, c := setup(t)
	hash, err := HashPassword("pw")
	if err != nil {
		t.Fatal(err)
	}
	s, _ := service(t, db, c, Config{PasswordHash: hash})
	if _, _, err := s.Login(ctx, "ip", "pw"); err != nil {
		t.Error(err)
	}
	for _, cfg := range []Config{{PasswordHash: "plain"}, {Password: "a", PasswordHash: hash}, {Password: strings.Repeat("x", 73)}} {
		if _, _, err := New(ctx, db, cfg, c.now); err == nil {
			t.Errorf("New(%+v) should fail", cfg)
		}
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	ctx := context.Background()
	db, c := setup(t)
	s, _ := service(t, db, c, Config{Password: "pw"})
	for i := range freeAttempts {
		if _, _, err := s.Login(ctx, "attacker", "guess"); !errors.Is(err, ErrWrongPassword) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	var limited *LimitedError
	if _, _, err := s.Login(ctx, "attacker", "pw"); !errors.As(err, &limited) || limited.RetryAfter != baseLockout {
		t.Fatalf("locked out client: %v", err)
	}
	if _, _, err := s.Login(ctx, "owner", "pw"); err != nil {
		t.Errorf("other clients must not be affected: %v", err)
	}
	c.t = c.t.Add(baseLockout)
	if _, _, err := s.Login(ctx, "attacker", "guess"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("after waiting: %v", err)
	}
	if _, _, err := s.Login(ctx, "attacker", "guess"); !errors.As(err, &limited) || limited.RetryAfter != 2*baseLockout {
		t.Errorf("wait should double: %v", err)
	}
}
