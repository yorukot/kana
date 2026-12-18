package review

import (
	"context"
	"time"

	"kana/internal/kana"
)

// Phase tells the Today page which situation the learner is in.
type Phase string

const (
	PhaseFresh    Phase = "fresh"    // nothing learned yet
	PhaseReady    Phase = "ready"    // there is something to do
	PhaseResting  Phase = "resting"  // done for today, more to learn later
	PhaseComplete Phase = "complete" // everything introduced, nothing due
	PhaseMastered Phase = "mastered" // everything introduced and well retained
)

// Dashboard is the data behind the Today page.
type Dashboard struct {
	GeneratedAt time.Time                `json:"generatedAt"`
	Date        string                   `json:"date"`
	Phase       Phase                    `json:"phase"`
	Plans       map[Mode]Plan            `json:"plans"`
	Tracks      map[kana.Track]TrackInfo `json:"tracks"`
	// ReviewedToday and CorrectToday count answers actually given today.
	ReviewedToday int `json:"reviewedToday"`
	CorrectToday  int `json:"correctToday"`
	// NextDue is when the next review falls due after today, and how many are
	// due on that day. Null when nothing is scheduled.
	NextDue *NextDue `json:"nextDue"`
	// Upcoming is the number of reviews per day, today first.
	Upcoming []DayCount `json:"upcoming"`
}

// NextDue is the next day with scheduled reviews.
type NextDue struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// DayCount is a number of cards on a calendar day.
type DayCount struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
}

// TrackInfo is the progress of one track. Cells are in gojūon order.
type TrackInfo struct {
	Total      int    `json:"total"`
	Introduced int    `json:"introduced"`
	Strong     int    `json:"strong"`
	Cells      []Cell `json:"cells"`
}

// Cell is the state of one character, as drawn in the small progress sheets.
type Cell struct {
	KanaID string   `json:"kanaId"`
	Status Status   `json:"status"`
	Recall *float64 `json:"recall"`
}

// Dashboard summarises today's work and overall progress.
func (s *Service) Dashboard(ctx context.Context) (Dashboard, error) {
	v, err := s.view(ctx, s.db)
	if err != nil {
		return Dashboard{}, err
	}
	cards, err := loadCards(ctx, s.db, v.sched, v.now, v.today.end())
	if err != nil {
		return Dashboard{}, err
	}
	pace, err := s.pace(ctx)
	if err != nil {
		return Dashboard{}, err
	}

	d := Dashboard{
		GeneratedAt: v.now,
		Date:        v.today.String(),
		Plans:       map[Mode]Plan{},
		Tracks:      map[kana.Track]TrackInfo{},
		Upcoming:    v.workload(cards, 7),
		NextDue:     v.nextDue(cards),
	}
	for _, m := range []Mode{ModeMixed, Mode(kana.Hiragana), Mode(kana.Katakana), Mode(kana.Listening)} {
		_, _, d.Plans[m] = v.plan(cards, m, 0, pace)
	}

	introduced, settled := 0, 0
	for _, c := range cards {
		t := d.Tracks[c.Track]
		t.Total++
		if c.Status != StatusNew {
			t.Introduced++
			introduced++
		}
		if c.Stability >= strongStability {
			t.Strong++
			settled++
		}
		t.Cells = append(t.Cells, Cell{c.KanaID, c.Status, c.Recall})
		d.Tracks[c.Track] = t
	}
	mixed := d.Plans[ModeMixed]
	switch {
	case introduced == 0:
		d.Phase = PhaseFresh
	case mixed.Due+mixed.New > 0:
		d.Phase = PhaseReady
	case introduced < len(cards):
		d.Phase = PhaseResting
	case settled < len(cards):
		d.Phase = PhaseComplete
	default:
		d.Phase = PhaseMastered
	}

	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(correct), 0) FROM review_logs WHERE reviewed_at >= ? AND reviewed_at < ?`,
		v.today.start.UnixMilli(), v.today.end().UnixMilli()).Scan(&d.ReviewedToday, &d.CorrectToday)
	return d, err
}

// workload counts scheduled reviews per day. Overdue cards count as today.
// It covers existing cards only: it cannot know how future answers will go.
func (v view) workload(cards []Card, days int) []DayCount {
	out := make([]DayCount, days)
	for i := range out {
		out[i].Date = v.today.add(i).String()
	}
	for _, c := range cards {
		if c.DueAt == nil {
			continue
		}
		for i := range out {
			if c.DueAt.Before(v.today.add(i).end()) {
				out[i].Count++
				break
			}
		}
	}
	return out
}

func (v view) nextDue(cards []Card) *NextDue {
	var first *time.Time
	for _, c := range cards {
		if c.DueAt != nil && !c.DueAt.Before(v.today.end()) && (first == nil || c.DueAt.Before(*first)) {
			first = c.DueAt
		}
	}
	if first == nil {
		return nil
	}
	on := dayOf(*first, v.today.loc)
	n := NextDue{Date: on.String()}
	for _, c := range cards {
		if c.DueAt != nil && !c.DueAt.Before(on.start) && c.DueAt.Before(on.end()) {
			n.Count++
		}
	}
	return &n
}
