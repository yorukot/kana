package review

import (
	"context"
	"fmt"
	"slices"
	"time"

	"kana/internal/kana"
)

// Mode selects which cards a practice session draws from: every track, or one.
type Mode string

const ModeMixed Mode = "mixed"

func (m Mode) includes(t kana.Track) bool { return m == ModeMixed || Mode(t) == m }

// Valid reports whether m is a known mode.
func (m Mode) Valid() bool {
	return m == ModeMixed || slices.Contains(kana.Tracks, kana.Track(m))
}

// Settings are the learner's preferences.
type Settings struct {
	NewPerDay        int     `json:"newPerDay"`
	NewListening     int     `json:"newListeningPerDay"`
	SessionSize      int     `json:"sessionSize"`
	DesiredRetention float64 `json:"desiredRetention"`
	NewOrder         string  `json:"newOrder"`
	DefaultMode      Mode    `json:"defaultMode"`
	Timezone         string  `json:"timezone"`
	AutoAdvance      bool    `json:"autoAdvance"`
	AutoPlay         bool    `json:"autoPlay"`
	Voice            string  `json:"voice"`
	KanaFont         string  `json:"kanaFont"`
	Theme            string  `json:"theme"`
}

// ValidationError reports input the caller must fix.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func (s Settings) validate() error {
	checks := []struct {
		ok             bool
		field, message string
	}{
		{s.NewPerDay >= 0 && s.NewPerDay <= 46, "newPerDay", "must be between 0 and 46"},
		{s.NewListening >= 0 && s.NewListening <= 45, "newListeningPerDay", "must be between 0 and 45"},
		{s.SessionSize >= 5 && s.SessionSize <= 200, "sessionSize", "must be between 5 and 200"},
		{s.DesiredRetention >= 0.7 && s.DesiredRetention <= 0.97, "desiredRetention", "must be between 0.70 and 0.97"},
		{slices.Contains([]string{"hiragana-first", "paired"}, s.NewOrder), "newOrder", "must be hiragana-first or paired"},
		{s.DefaultMode.Valid(), "defaultMode", "must be mixed, hiragana, katakana or listening"},
		{slices.Contains([]string{"clear", "archive"}, s.Voice), "voice", "must be clear or archive"},
		{slices.Contains([]string{"textbook", "gothic", "mincho"}, s.KanaFont), "kanaFont", "must be textbook, gothic or mincho"},
		{slices.Contains([]string{"system", "light", "dark"}, s.Theme), "theme", "must be system, light or dark"},
	}
	for _, c := range checks {
		if !c.ok {
			return &ValidationError{c.field, c.message}
		}
	}
	// "Local" would silently follow the server's own timezone.
	if _, err := time.LoadLocation(s.Timezone); err != nil || s.Timezone == "" || s.Timezone == "Local" {
		return &ValidationError{"timezone", "must be an IANA timezone such as Asia/Taipei"}
	}
	return nil
}

// Settings returns the current settings.
func (s *Service) Settings(ctx context.Context) (Settings, error) { return loadSettings(ctx, s.db) }

func loadSettings(ctx context.Context, q querier) (Settings, error) {
	var v Settings
	err := q.QueryRowContext(ctx, `SELECT new_per_day, new_listening, session_size, desired_retention, new_order,
		default_mode, timezone, auto_advance, auto_play, voice, kana_font, theme FROM settings WHERE id = 1`).
		Scan(&v.NewPerDay, &v.NewListening, &v.SessionSize, &v.DesiredRetention, &v.NewOrder,
			&v.DefaultMode, &v.Timezone, &v.AutoAdvance, &v.AutoPlay, &v.Voice, &v.KanaFont, &v.Theme)
	return v, err
}

// SaveSettings validates and stores the settings.
func (s *Service) SaveSettings(ctx context.Context, v Settings) error {
	if err := v.validate(); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE settings SET new_per_day = ?, new_listening = ?, session_size = ?,
		desired_retention = ?, new_order = ?, default_mode = ?, timezone = ?, auto_advance = ?, auto_play = ?,
		voice = ?, kana_font = ?, theme = ? WHERE id = 1`,
		v.NewPerDay, v.NewListening, v.SessionSize, v.DesiredRetention, v.NewOrder, v.DefaultMode, v.Timezone,
		v.AutoAdvance, v.AutoPlay, v.Voice, v.KanaFont, v.Theme)
	return err
}

// view is everything that depends on "now" for one request.
type view struct {
	settings Settings
	sched    *scheduler
	now      time.Time
	today    day
}

func (s *Service) view(ctx context.Context, q querier) (view, error) {
	settings, err := loadSettings(ctx, q)
	if err != nil {
		return view{}, err
	}
	loc, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		return view{}, fmt.Errorf("timezone %q: %w", settings.Timezone, err)
	}
	// The database keeps milliseconds; dropping the rest here keeps a stored
	// timestamp equal to the one that was just computed.
	now := s.now().UTC().Truncate(time.Millisecond)
	return view{settings, newScheduler(settings.DesiredRetention, loc), now, dayOf(now, loc)}, nil
}
