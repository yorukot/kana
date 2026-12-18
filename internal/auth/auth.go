// Package auth implements password-only login with server-side sessions.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"kana/internal/database"
)

const (
	// SessionLifetime is how long a session lasts without being used.
	SessionLifetime = 60 * 24 * time.Hour
	// sessionRenewAfter limits how often an active session is written back.
	sessionRenewAfter = 12 * time.Hour

	maxPasswordBytes = 72 // bcrypt's limit
	passwordHashKey  = "password_hash"
)

// bcryptCost is a variable so tests can lower it.
var bcryptCost = 12

var (
	// ErrWrongPassword is returned by Login for a failed attempt.
	ErrWrongPassword = errors.New("wrong password")
	// ErrNoSession means the token is unknown or has expired.
	ErrNoSession = errors.New("no valid session")
)

// LimitedError is returned by Login while a client is locked out.
type LimitedError struct{ RetryAfter time.Duration }

func (e *LimitedError) Error() string { return "too many login attempts" }

// Service verifies the owner's password and manages sessions.
type Service struct {
	db      *sql.DB
	now     func() time.Time
	hash    []byte
	limiter *limiter
	// verify bounds concurrent bcrypt work so a login flood cannot use every core.
	verify chan struct{}
}

// Config says where the password comes from. At most one field may be set.
type Config struct {
	Password     string
	PasswordHash string // bcrypt
}

// New prepares the service. If no password is configured and the database has
// none either, it generates one and returns it so it can be shown exactly once.
//
// The active hash is remembered in the database; when the configured password
// changes, every existing session is revoked.
func New(ctx context.Context, db *sql.DB, cfg Config, now func() time.Time) (s *Service, generated string, err error) {
	if cfg.Password != "" && cfg.PasswordHash != "" {
		return nil, "", errors.New("set either a password or a password hash, not both")
	}
	var stored string
	err = db.QueryRowContext(ctx, `SELECT value FROM meta WHERE key = ?`, passwordHashKey).Scan(&stored)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, "", err
	}

	active := stored
	switch {
	case cfg.PasswordHash != "":
		if _, err := bcrypt.Cost([]byte(cfg.PasswordHash)); err != nil {
			return nil, "", fmt.Errorf("password hash is not a bcrypt hash: %w", err)
		}
		active = cfg.PasswordHash
	case cfg.Password != "":
		if stored == "" || bcrypt.CompareHashAndPassword([]byte(stored), []byte(cfg.Password)) != nil {
			if active, err = HashPassword(cfg.Password); err != nil {
				return nil, "", err
			}
		}
	case stored == "":
		generated = randomPassword()
		if active, err = HashPassword(generated); err != nil {
			return nil, "", err
		}
	}

	if active != stored {
		err = database.InTx(ctx, db, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, `INSERT INTO meta (key, value) VALUES (?, ?)
				ON CONFLICT (key) DO UPDATE SET value = excluded.value`, passwordHashKey, active); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, `DELETE FROM sessions`)
			return err
		})
		if err != nil {
			return nil, "", err
		}
	}
	return &Service{db: db, now: now, hash: []byte(active), limiter: newLimiter(), verify: make(chan struct{}, 2)}, generated, nil
}

// HashPassword returns the bcrypt hash of password.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password is empty")
	}
	if len(password) > maxPasswordBytes {
		return "", fmt.Errorf("password is longer than %d bytes", maxPasswordBytes)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(h), err
}

// randomPassword returns four groups of four unambiguous characters (~79 bits).
func randomPassword() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	var groups []string
	for range 4 {
		var g strings.Builder
		for g.Len() < 4 {
			var b [1]byte
			rand.Read(b[:])
			// Reject the tail so every character is equally likely.
			if int(b[0]) < 256-256%len(alphabet) {
				g.WriteByte(alphabet[int(b[0])%len(alphabet)])
			}
		}
		groups = append(groups, g.String())
	}
	return strings.Join(groups, "-")
}

// Login checks the password and, on success, returns a new session token.
// client identifies the caller for rate limiting.
func (s *Service) Login(ctx context.Context, client, password string) (token string, expires time.Time, err error) {
	if wait := s.limiter.reserve(client, s.now()); wait > 0 {
		return "", time.Time{}, &LimitedError{RetryAfter: wait}
	}
	select {
	case s.verify <- struct{}{}:
	case <-ctx.Done():
		return "", time.Time{}, ctx.Err()
	}
	ok := len(password) <= maxPasswordBytes && bcrypt.CompareHashAndPassword(s.hash, []byte(password)) == nil
	<-s.verify
	if !ok {
		return "", time.Time{}, ErrWrongPassword
	}
	s.limiter.reset(client)

	var raw [32]byte
	rand.Read(raw[:])
	token = base64.RawURLEncoding.EncodeToString(raw[:])
	now := s.now()
	expires = now.Add(SessionLifetime)
	err = database.InTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.UnixMilli()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO sessions (token_hash, created_at, last_seen_at, expires_at) VALUES (?, ?, ?, ?)`,
			tokenHash(token), now.UnixMilli(), now.UnixMilli(), expires.UnixMilli())
		return err
	})
	return token, expires, err
}

// Session describes a valid session. Renewed is set when its expiry has just
// been pushed back and the cookie should be reissued.
type Session struct {
	Expires time.Time
	Renewed bool
}

// Validate checks a session token.
func (s *Service) Validate(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrNoSession
	}
	hash := tokenHash(token)
	now := s.now()
	var found []byte
	var seen, expires int64
	err := s.db.QueryRowContext(ctx, `SELECT token_hash, last_seen_at, expires_at FROM sessions WHERE token_hash = ?`, hash).
		Scan(&found, &seen, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, ErrNoSession
	}
	if err != nil {
		return Session{}, err
	}
	if subtle.ConstantTimeCompare(found, hash) != 1 || now.UnixMilli() >= expires {
		return Session{}, ErrNoSession
	}
	sess := Session{Expires: time.UnixMilli(expires)}
	if now.Sub(time.UnixMilli(seen)) >= sessionRenewAfter {
		sess = Session{Expires: now.Add(SessionLifetime), Renewed: true}
		if _, err := s.db.ExecContext(ctx, `UPDATE sessions SET last_seen_at = ?, expires_at = ? WHERE token_hash = ?`,
			now.UnixMilli(), sess.Expires.UnixMilli(), hash); err != nil {
			return Session{}, err
		}
	}
	return sess, nil
}

// Logout revokes a session. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash(token))
	return err
}

func tokenHash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}
