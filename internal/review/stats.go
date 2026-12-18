package review

import (
	"context"
	"database/sql"
	"errors"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	"kana/internal/kana"
)

// Reference is the chart data: the fixed characters plus each card's state.
type Reference struct {
	GeneratedAt time.Time        `json:"generatedAt"`
	Characters  []kana.Character `json:"characters"`
	Cards       []Card           `json:"cards"`
	Curve       Curve            `json:"curve"`
}

// Reference returns every character and card.
func (s *Service) Reference(ctx context.Context) (Reference, error) {
	v, err := s.view(ctx, s.db)
	if err != nil {
		return Reference{}, err
	}
	cards, err := loadCards(ctx, s.db, v.sched, v.now, v.today.end())
	return Reference{v.now, kana.All(), cards, v.sched.curve()}, err
}

// ErrNotFound is returned for an unknown character.
var ErrNotFound = errors.New("not found")

// HistoryEntry is one past answer.
type HistoryEntry struct {
	CardID        string    `json:"cardId"`
	ReviewedAt    time.Time `json:"reviewedAt"`
	Correct       bool      `json:"correct"`
	Rating        string    `json:"rating"`
	Answer        string    `json:"answer"`
	AnsweredKana  *string   `json:"answeredKana"`
	ResponseMs    *int      `json:"responseMs"`
	Outcome       Outcome   `json:"outcome"`
	ScheduledDays int       `json:"scheduledDays"`
}

// CharacterDetail is everything known about one character.
type CharacterDetail struct {
	Character kana.Character `json:"character"`
	Cards     []Card         `json:"cards"`
	History   []HistoryEntry `json:"history"`
	Curve     Curve          `json:"curve"`
}

const historyLimit = 60

// Character returns the cards and recent history of one character. For を,
// which shares its sound with お, that includes お's listening card.
func (s *Service) Character(ctx context.Context, id string) (CharacterDetail, error) {
	c, ok := kana.Lookup(id)
	if !ok {
		return CharacterDetail{}, ErrNotFound
	}
	v, err := s.view(ctx, s.db)
	if err != nil {
		return CharacterDetail{}, err
	}
	d := CharacterDetail{Character: c, History: []HistoryEntry{}, Curve: v.sched.curve()}
	ids := []any{"hiragana:" + c.ID, "katakana:" + c.ID, "listening:" + c.Sound}
	for _, cardID := range ids {
		card, err := loadCard(ctx, s.db, cardID.(string), v.sched, v.now, v.today.end())
		if err != nil {
			return CharacterDetail{}, err
		}
		d.Cards = append(d.Cards, card)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT card_id, reviewed_at, correct, rating, answer, answered_kana, response_ms,
		outcome, scheduled_days FROM review_logs WHERE card_id IN (?, ?, ?) ORDER BY reviewed_at DESC, id DESC LIMIT ?`,
		append(ids, historyLimit)...)
	if err != nil {
		return CharacterDetail{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var h HistoryEntry
		var at int64
		var rating fsrs.Rating
		if err := rows.Scan(&h.CardID, &at, &h.Correct, &rating, &h.Answer, &h.AnsweredKana, &h.ResponseMs,
			&h.Outcome, &h.ScheduledDays); err != nil {
			return CharacterDetail{}, err
		}
		h.ReviewedAt = time.UnixMilli(at).UTC()
		h.Rating = ratingNames[rating]
		d.History = append(d.History, h)
	}
	return d, rows.Err()
}

var ratingNames = map[fsrs.Rating]string{fsrs.Again: "again", fsrs.Hard: "hard", fsrs.Good: "good", fsrs.Easy: "easy"}

// Stats is the data behind the statistics page. Observed holds facts counted
// from stored answers; Memory holds estimates made by the FSRS model.
type Stats struct {
	GeneratedAt time.Time     `json:"generatedAt"`
	Days        int           `json:"days"`
	Timezone    string        `json:"timezone"`
	Observed    Observed      `json:"observed"`
	Activity    []ActivityDay `json:"activity"`
	Workload    []DayCount    `json:"workload"`
	Confusions  []Confusion   `json:"confusions"`
	Memory      Memory        `json:"memory"`
}

// Observed counts real answers within the selected period.
type Observed struct {
	Reviews int `json:"reviews"`
	Correct int `json:"correct"`
	// MedianResponseMs is null when no answer times were recorded.
	MedianResponseMs *int                       `json:"medianResponseMs"`
	Tracks           map[kana.Track]TrackResult `json:"tracks"`
}

// TrackResult counts answers in one track.
type TrackResult struct {
	Reviews int `json:"reviews"`
	Correct int `json:"correct"`
}

// ActivityDay counts answers on one calendar day.
type ActivityDay struct {
	Date    string `json:"date"`
	Reviews int    `json:"reviews"`
	Correct int    `json:"correct"`
}

// Confusion counts how often one character was answered as another.
type Confusion struct {
	Track    kana.Track `json:"track"`
	KanaID   string     `json:"kanaId"`
	Answered string     `json:"answeredKanaId"`
	Count    int        `json:"count"`
}

// Memory holds model estimates for every introduced card.
type Memory struct {
	Introduced int `json:"introduced"`
	Total      int `json:"total"`
	Strong     int `json:"strong"`
	// AverageRecall is the mean estimated recall right now, or null.
	AverageRecall *float64 `json:"averageRecall"`
	Curve         Curve    `json:"curve"`
	Cards         []Card   `json:"cards"`
}

// Stats computes statistics over the last days calendar days.
func (s *Service) Stats(ctx context.Context, days int) (Stats, error) {
	v, err := s.view(ctx, s.db)
	if err != nil {
		return Stats{}, err
	}
	cards, err := loadCards(ctx, s.db, v.sched, v.now, v.today.end())
	if err != nil {
		return Stats{}, err
	}
	st := Stats{
		GeneratedAt: v.now, Days: days, Timezone: v.settings.Timezone,
		Observed:   Observed{Tracks: map[kana.Track]TrackResult{}},
		Activity:   make([]ActivityDay, days),
		Workload:   v.workload(cards, 14),
		Confusions: []Confusion{},
		Memory:     Memory{Total: len(cards), Curve: v.sched.curve(), Cards: []Card{}},
	}

	sum := 0.0
	for _, c := range cards {
		if c.Recall == nil {
			continue
		}
		sum += *c.Recall
		st.Memory.Introduced++
		if c.Stability >= strongStability {
			st.Memory.Strong++
		}
		st.Memory.Cards = append(st.Memory.Cards, c)
	}
	if st.Memory.Introduced > 0 {
		avg := sum / float64(st.Memory.Introduced)
		st.Memory.AverageRecall = &avg
	}

	first := v.today.add(1 - days)
	index := map[string]int{}
	for i := range st.Activity {
		date := first.add(i).String()
		st.Activity[i].Date = date
		index[date] = i
	}
	since := first.start.UnixMilli()
	if err := s.countAnswers(ctx, since, v.today.loc, index, &st); err != nil {
		return Stats{}, err
	}

	var median sql.NullFloat64
	if err := s.db.QueryRowContext(ctx, `WITH t AS (SELECT response_ms AS ms, ROW_NUMBER() OVER (ORDER BY response_ms) AS i,
		COUNT(*) OVER () AS n FROM review_logs WHERE reviewed_at >= ? AND response_ms IS NOT NULL)
		SELECT AVG(ms) FROM t WHERE i IN ((n + 1) / 2, (n + 2) / 2)`, since).Scan(&median); err != nil {
		return Stats{}, err
	}
	if median.Valid {
		ms := int(median.Float64)
		st.Observed.MedianResponseMs = &ms
	}

	rows, err := s.db.QueryContext(ctx, `SELECT c.track, c.kana_id, l.answered_kana, COUNT(*) AS n
		FROM review_logs l JOIN cards c ON c.id = l.card_id
		WHERE l.reviewed_at >= ? AND l.answered_kana IS NOT NULL
		GROUP BY 1, 2, 3 ORDER BY n DESC, MAX(l.reviewed_at) DESC LIMIT 8`, since)
	if err != nil {
		return Stats{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var c Confusion
		if err := rows.Scan(&c.Track, &c.KanaID, &c.Answered, &c.Count); err != nil {
			return Stats{}, err
		}
		st.Confusions = append(st.Confusions, c)
	}
	return st, rows.Err()
}

func (s *Service) countAnswers(ctx context.Context, since int64, loc *time.Location, index map[string]int, st *Stats) error {
	rows, err := s.db.QueryContext(ctx, `SELECT c.track, l.reviewed_at, l.correct FROM review_logs l
		JOIN cards c ON c.id = l.card_id WHERE l.reviewed_at >= ?`, since)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var track kana.Track
		var at int64
		var correct int
		if err := rows.Scan(&track, &at, &correct); err != nil {
			return err
		}
		t := st.Observed.Tracks[track]
		t.Reviews++
		t.Correct += correct
		st.Observed.Tracks[track] = t
		st.Observed.Reviews++
		st.Observed.Correct += correct
		if i, ok := index[dayOf(time.UnixMilli(at), loc).String()]; ok {
			st.Activity[i].Reviews++
			st.Activity[i].Correct += correct
		}
	}
	return rows.Err()
}
