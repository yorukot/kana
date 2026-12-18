// Package review owns the learning state: FSRS scheduling, the review history,
// the practice queue and everything derived from them.
package review

import (
	"context"
	"database/sql"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	"kana/internal/kana"
)

// Service is the only writer of cards and review logs.
type Service struct {
	db  *sql.DB
	now func() time.Time
}

// NewService returns a Service that reads the current time from now.
func NewService(db *sql.DB, now func() time.Time) *Service {
	return &Service{db: db, now: now}
}

// querier is satisfied by *sql.DB and *sql.Tx.
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// State is the FSRS state name used in the API.
type State string

var stateNames = [...]State{"new", "learning", "review", "relearning"}

func stateName(s fsrs.State) State { return stateNames[s] }

// Status is the memory state shown to the learner.
type Status string

const (
	StatusNew    Status = "new"    // never answered
	StatusFresh  Status = "fresh"  // learned recently, memory still short-lived
	StatusDue    Status = "due"    // should be reviewed today
	StatusStrong Status = "strong" // well retained
)

const (
	// strongStability is the FSRS stability (days until recall drops to 90%)
	// from which a card counts as well retained. Three weeks is the usual
	// threshold for a "mature" card.
	strongStability = 21.0
	// A card is "slippery" (often forgotten) when at least slipperyMisses of
	// its last slipperyWindow answers were wrong. Using a recent window lets a
	// character shed the label once it sticks.
	slipperyWindow = 10 // also in cardColumns
	slipperyMisses = 3
)

// Card is a learning item with its current memory state.
type Card struct {
	ID       string     `json:"id"`
	Track    kana.Track `json:"track"`
	KanaID   string     `json:"kanaId"`
	Status   Status     `json:"status"`
	Slippery bool       `json:"slippery"`
	State    State      `json:"state"`
	// Recall is FSRS's estimate of the chance of remembering the card right
	// now. It is null for cards that have never been answered.
	Recall         *float64   `json:"recall"`
	Stability      float64    `json:"stability"`
	Difficulty     float64    `json:"difficulty"`
	RemainingSteps int        `json:"remainingSteps"`
	Reviews        int        `json:"reviews"`
	Successes      int        `json:"successes"`
	Lapses         int        `json:"lapses"`
	LastReviewAt   *time.Time `json:"lastReviewAt"`
	DueAt          *time.Time `json:"dueAt"`
	Version        int        `json:"version"`

	position     int
	introducedAt *time.Time
	fsrs         fsrs.Card
}

const cardColumns = `c.id, c.track, c.kana_id, c.position, c.state, c.stability, c.difficulty, c.scheduled_days,
	c.remaining_steps, c.reps, c.lapses, c.last_review_at, c.due_at, c.successes, c.introduced_at, c.version,
	(SELECT COUNT(*) FROM (SELECT correct FROM review_logs l WHERE l.card_id = c.id
		ORDER BY l.reviewed_at DESC, l.id DESC LIMIT 10) WHERE correct = 0)`

func scanCard(scan func(...any) error, sched *scheduler, now, dayEnd time.Time) (Card, error) {
	var c Card
	var last, due, introduced sql.NullInt64
	var misses int
	f := &c.fsrs
	if err := scan(&c.ID, &c.Track, &c.KanaID, &c.position, &f.State, &f.Stability, &f.Difficulty, &f.ScheduledDays,
		&f.RemainingSteps, &f.Reps, &f.Lapses, &last, &due, &c.Successes, &introduced, &c.Version, &misses); err != nil {
		return Card{}, err
	}
	c.LastReviewAt, c.DueAt, c.introducedAt = fromMillis(last), fromMillis(due), fromMillis(introduced)
	if c.LastReviewAt != nil {
		f.LastReview = *c.LastReviewAt
	}
	if c.DueAt != nil {
		f.Due = *c.DueAt
	}
	c.Slippery = misses >= slipperyMisses
	return c.describe(sched, now, dayEnd), nil
}

// describe fills the exported fields that derive from the FSRS state.
func (c Card) describe(sched *scheduler, now, dayEnd time.Time) Card {
	f := c.fsrs
	c.State = stateName(f.State)
	c.Stability, c.Difficulty = f.Stability, f.Difficulty
	c.RemainingSteps = f.RemainingSteps
	c.Reviews, c.Lapses = int(f.Reps), int(f.Lapses)
	c.Recall = nil
	if f.State != fsrs.New {
		r := sched.recall(f, now)
		c.Recall = &r
	}
	switch {
	case f.State == fsrs.New:
		c.Status = StatusNew
	case f.Due.Before(dayEnd):
		c.Status = StatusDue
	case f.Stability >= strongStability:
		c.Status = StatusStrong
	default:
		c.Status = StatusFresh
	}
	return c
}

// loadCards returns all cards in track and gojūon order.
func loadCards(ctx context.Context, q querier, sched *scheduler, now, dayEnd time.Time) ([]Card, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+cardColumns+` FROM cards c
		ORDER BY CASE c.track WHEN 'hiragana' THEN 0 WHEN 'katakana' THEN 1 ELSE 2 END, c.position`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cards []Card
	for rows.Next() {
		c, err := scanCard(rows.Scan, sched, now, dayEnd)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, rows.Err()
}

func loadCard(ctx context.Context, q querier, id string, sched *scheduler, now, dayEnd time.Time) (Card, error) {
	return scanCard(q.QueryRowContext(ctx, `SELECT `+cardColumns+` FROM cards c WHERE c.id = ?`, id).Scan, sched, now, dayEnd)
}

func fromMillis(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}
	t := time.UnixMilli(v.Int64).UTC()
	return &t
}

func millis(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UnixMilli()
}

// day is a calendar day in the learner's timezone.
type day struct {
	start time.Time
	loc   *time.Location
}

func dayOf(t time.Time, loc *time.Location) day {
	y, m, d := t.In(loc).Date()
	return day{time.Date(y, m, d, 0, 0, 0, 0, loc), loc}
}

// add moves by calendar days, so daylight-saving changes do not shift midnight.
func (d day) add(n int) day {
	y, m, dd := d.start.Date()
	return day{time.Date(y, m, dd+n, 0, 0, 0, 0, d.loc), d.loc}
}

func (d day) end() time.Time { return d.add(1).start }
func (d day) String() string { return d.start.Format(time.DateOnly) }
