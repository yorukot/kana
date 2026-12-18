package review

import (
	"context"
	"math"
	"sort"
	"time"

	"kana/internal/kana"
)

const (
	// A backlog beyond backlogGrace due cards takes one new item off the daily
	// allowance for every backlogStep cards, so catching up comes first.
	backlogGrace = 20
	backlogStep  = 10
	// One new item is introduced after every newEvery reviews.
	newEvery = 3
	// Two items about the same character are kept at least this far apart,
	// because the first would give away the second.
	minSeparation = 4
)

// Queue is a practice session.
type Queue struct {
	Mode        Mode      `json:"mode"`
	GeneratedAt time.Time `json:"generatedAt"`
	Cards       []Card    `json:"cards"`
	Plan        Plan      `json:"plan"`
}

// Plan summarises the work available in one mode today.
type Plan struct {
	Due int `json:"due"`
	New int `json:"new"`
	// NewHeld is how many new items today's allowance lost to the backlog.
	NewHeld int `json:"newHeld"`
	// NewBeyondLimit is how many more could be learned by ignoring the limit.
	NewBeyondLimit  int `json:"newBeyondLimit"`
	EstimateSeconds int `json:"estimateSeconds"`
}

// Queue builds the next session. extra raises today's new-item limit, for a
// learner who asks to continue.
func (s *Service) Queue(ctx context.Context, mode Mode, extra int) (Queue, error) {
	v, err := s.view(ctx, s.db)
	if err != nil {
		return Queue{}, err
	}
	cards, err := loadCards(ctx, s.db, v.sched, v.now, v.today.end())
	if err != nil {
		return Queue{}, err
	}
	pace, err := s.pace(ctx)
	if err != nil {
		return Queue{}, err
	}
	due, fresh, plan := v.plan(cards, mode, extra, pace)

	size := v.settings.SessionSize
	if len(due) > size {
		due = due[:size]
	}
	if room := size - len(due); len(fresh) > room {
		fresh = fresh[:room]
	}
	return Queue{Mode: mode, GeneratedAt: v.now, Cards: separate(interleave(due, fresh)), Plan: plan}, nil
}

// plan selects the due cards, most at risk first, and today's new items.
func (v view) plan(cards []Card, mode Mode, extra int, pace pace) (due, fresh []Card, p Plan) {
	unlocked := map[string]bool{} // sounds with a character learned before today
	var newToday, newListeningToday, backlog int
	for _, c := range cards {
		if c.Status == StatusDue {
			backlog++
			if mode.includes(c.Track) {
				due = append(due, c)
			}
		}
		if c.introducedAt == nil {
			continue
		}
		startedToday := !c.introducedAt.Before(v.today.start)
		if c.Track == kana.Listening {
			if startedToday {
				newListeningToday++
			}
			continue
		}
		if startedToday {
			newToday++
		} else {
			k, _ := kana.Lookup(c.KanaID)
			unlocked[k.Sound] = true
		}
	}
	sort.SliceStable(due, func(i, j int) bool { return *due[i].Recall < *due[j].Recall })

	// Characters and sounds have separate allowances. A sound unlocks the day
	// after one of its characters was learned, so that listening tests memory
	// rather than echo.
	var characters, sounds []Card
	for _, c := range cards {
		if c.Status != StatusNew || !mode.includes(c.Track) {
			continue
		}
		if c.Track != kana.Listening {
			characters = append(characters, c)
		} else if unlocked[c.KanaID] {
			sounds = append(sounds, c)
		}
	}
	if v.settings.NewOrder == "paired" {
		sort.SliceStable(characters, func(i, j int) bool { return characters[i].position < characters[j].position })
	}

	held := 0
	if backlog > backlogGrace {
		held = int(math.Ceil(float64(backlog-backlogGrace) / backlogStep))
	}
	take := func(pool []Card, limit, used int) []Card {
		allowance := max(0, limit-used)
		allowed := max(0, allowance-held)
		p.NewHeld += min(allowance, len(pool)) - min(allowed, len(pool))
		n := min(allowed+extra, len(pool))
		extra -= max(0, n-allowed) // characters use the extra first, then sounds
		p.NewBeyondLimit += len(pool) - n
		return pool[:n]
	}
	characters = take(characters, v.settings.NewPerDay, newToday)
	sounds = take(sounds, v.settings.NewListening, newListeningToday)
	fresh = append(append(fresh, characters...), sounds...)

	p.Due, p.New = len(due), len(fresh)
	p.EstimateSeconds = pace.estimate(p.Due, p.New)
	return due, fresh, p
}

// interleave spreads new items between reviews, reviews first. Whatever is left
// of the longer list follows at the end.
func interleave(due, fresh []Card) []Card {
	out := make([]Card, 0, len(due)+len(fresh))
	for i, c := range due {
		out = append(out, c)
		if (i+1)%newEvery == 0 && len(fresh) > 0 {
			out, fresh = append(out, fresh[0]), fresh[1:]
		}
	}
	return append(out, fresh...)
}

// separate moves cards about the same character apart where the queue is long
// enough to allow it, disturbing the order as little as possible.
func separate(cards []Card) []Card {
	pending := append([]Card(nil), cards...)
	out := make([]Card, 0, len(cards))
	for len(pending) > 0 {
		pick := 0
		for i, c := range pending {
			clash := false
			for _, p := range out[max(0, len(out)-minSeparation+1):] {
				clash = clash || p.KanaID == c.KanaID
			}
			if !clash {
				pick = i
				break
			}
		}
		out = append(out, pending[pick])
		pending = append(pending[:pick], pending[pick+1:]...)
	}
	return out
}

// pace turns a number of cards into an amount of time.
type pace struct{ answerMs float64 }

const (
	defaultAnswerMs  = 5000.0
	feedbackMs       = 2000.0 // seeing the result and moving on
	introductionMs   = 6000.0
	repeatsPerReview = 1.15 // some reviews are missed and come back
	answersPerNew    = 2.5  // two learning steps plus the odd miss
)

func (p pace) estimate(due, fresh int) int {
	perAnswer := p.answerMs + feedbackMs
	ms := float64(due)*repeatsPerReview*perAnswer + float64(fresh)*(introductionMs+answersPerNew*perAnswer)
	return int(math.Round(ms / 1000))
}

// pace measures the learner's own speed once there is enough history.
func (s *Service) pace(ctx context.Context) (pace, error) {
	var n int
	var avg float64
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(AVG(response_ms), 0) FROM
		(SELECT response_ms FROM review_logs WHERE response_ms IS NOT NULL ORDER BY reviewed_at DESC LIMIT 200)`).Scan(&n, &avg)
	if err != nil || n < 20 {
		return pace{defaultAnswerMs}, err
	}
	return pace{avg}, nil
}
