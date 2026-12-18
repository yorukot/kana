package review

import (
	"fmt"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"
)

// scheduler wraps go-fsrs with the library's default parameters, the learner's
// desired retention and the learner's timezone.
//
// go-fsrs counts elapsed days by UTC calendar date. In Asia/Taipei that day
// changes at 08:00, so studying at 09:00 and again at 07:30 the next morning
// would count as the same day. To avoid this, the library only ever sees local
// wall-clock times relabelled as UTC.
type scheduler struct {
	f   *fsrs.FSRS
	loc *time.Location
}

func newScheduler(retention float64, loc *time.Location) *scheduler {
	p := fsrs.DefaultParam()
	p.RequestRetention = retention
	return &scheduler{fsrs.NewFSRS(p), loc}
}

func (s *scheduler) toWall(t time.Time) time.Time { return relabel(t.In(s.loc), time.UTC) }
func (s *scheduler) fromWall(t time.Time) time.Time {
	return relabel(t, s.loc).UTC()
}

func relabel(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
}

// next applies one rating at the given moment and returns the new FSRS state.
func (s *scheduler) next(card fsrs.Card, at time.Time, r fsrs.Rating) (fsrs.Card, error) {
	wall := s.toWall(at)
	if card.State == fsrs.New {
		card = fsrs.NewCard(wall)
	} else {
		card.LastReview, card.Due = s.toWall(card.LastReview), s.toWall(card.Due)
	}
	info, err := s.f.Next(card, wall, r)
	if err != nil {
		return fsrs.Card{}, fmt.Errorf("schedule: %w", err)
	}
	next := info.Card
	if next.ScheduledDays == 0 {
		next.Due = at.Add(next.Due.Sub(wall)) // a step of minutes, unaffected by DST
	} else {
		next.Due = s.fromWall(next.Due)
	}
	next.Due = next.Due.UTC().Truncate(time.Millisecond)
	next.LastReview = at
	return next, nil
}

// recall estimates the chance of remembering card at the given moment. Unlike
// fsrs.Retrievability it does not round to whole days, so it decays smoothly.
func (s *scheduler) recall(card fsrs.Card, at time.Time) float64 {
	days := max(0, at.Sub(card.LastReview).Hours()/24)
	return s.f.ForgettingCurve(days, card.Stability)
}

// Curve describes the forgetting curve so clients can draw it:
// recall(t) = (1 + factor * t / stability) ^ decay, with t in days.
type Curve struct {
	Decay     float64 `json:"decay"`
	Factor    float64 `json:"factor"`
	Retention float64 `json:"retention"`
}

func (s *scheduler) curve() Curve {
	return Curve{Decay: s.f.Decay, Factor: s.f.Factor, Retention: s.f.RequestRetention}
}
