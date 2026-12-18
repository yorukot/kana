package review

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v4"

	"kana/internal/database"
	"kana/internal/kana"
)

type fixture struct {
	*testing.T
	*Service
	db  *sql.DB
	at  time.Time
	seq int
}

var taipei, _ = time.LoadLocation("Asia/Taipei")

// setup starts at 09:00 in Taipei, which is 01:00 UTC.
func setup(t *testing.T) *fixture {
	t.Helper()
	db, err := database.Open(context.Background(), filepath.Join(t.TempDir(), "kana.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	f := &fixture{T: t, db: db, at: time.Date(2026, 3, 2, 9, 0, 0, 0, taipei)}
	f.Service = NewService(db, func() time.Time { return f.at })
	return f
}

func (f *fixture) event(card, answer string) Event {
	f.Helper()
	f.seq++
	return Event{ID: fmt.Sprintf("event-%012d", f.seq), CardID: card, Answer: answer, BaseVersion: f.card(card).Version, ReviewedAt: f.at}
}

func (f *fixture) submit(e Event) Result {
	f.Helper()
	r, err := f.Submit(context.Background(), []Event{e})
	if err != nil {
		f.Fatal(err)
	}
	return r[0]
}

func (f *fixture) answer(card, answer string) Card {
	f.Helper()
	r := f.submit(f.event(card, answer))
	if r.Outcome != OutcomeApplied {
		f.Fatalf("%s: %+v", card, r)
	}
	return *r.Card
}

func (f *fixture) card(id string) Card {
	f.Helper()
	v, err := f.view(context.Background(), f.db)
	if err != nil {
		f.Fatal(err)
	}
	c, err := loadCard(context.Background(), f.db, id, v.sched, v.now, v.today.end())
	if err != nil {
		f.Fatal(err)
	}
	return c
}

func (f *fixture) count(query string, args ...any) (n int) {
	f.Helper()
	if err := f.db.QueryRow(query, args...).Scan(&n); err != nil {
		f.Fatal(err)
	}
	return n
}

func (f *fixture) set(change func(*Settings)) {
	f.Helper()
	s, err := f.Settings(context.Background())
	if err != nil {
		f.Fatal(err)
	}
	change(&s)
	if err := f.SaveSettings(context.Background(), s); err != nil {
		f.Fatal(err)
	}
}

// learn takes a card from new to review with two correct answers.
func (f *fixture) learn(track kana.Track, ids ...string) {
	f.Helper()
	for _, id := range ids {
		c, _ := kana.Lookup(id)
		f.answer(string(track)+":"+id, c.Romaji)
		f.at = f.at.Add(10 * time.Minute)
		f.answer(string(track)+":"+id, c.Romaji)
	}
}

func (f *fixture) queue(m Mode, extra int) Queue {
	f.Helper()
	q, err := f.Queue(context.Background(), m, extra)
	if err != nil {
		f.Fatal(err)
	}
	return q
}

func ids(cards []Card) string {
	var out []string
	for _, c := range cards {
		out = append(out, c.ID)
	}
	return strings.Join(out, " ")
}

func TestLifecycle(t *testing.T) {
	f := setup(t)
	const id = "hiragana:ki"

	c := f.answer(id, "ki")
	if c.State != "learning" || c.RemainingSteps != 1 || !c.DueAt.Equal(f.at.Add(10*time.Minute)) {
		t.Fatalf("after the first correct answer: %+v", c)
	}
	f.at = f.at.Add(10 * time.Minute)
	c = f.answer(id, "ki")
	if c.State != "review" || c.DueAt.Sub(f.at) < 24*time.Hour || c.Status != StatusFresh {
		t.Fatalf("after graduating: %+v", c)
	}
	before := c.Stability
	f.at = *c.DueAt
	if c = f.card(id); c.Status != StatusDue {
		t.Errorf("status on the due date = %s", c.Status)
	}
	c = f.answer(id, "ki")
	if c.Stability <= before {
		t.Errorf("stability did not grow: %v -> %v", before, c.Stability)
	}
	f.at = *c.DueAt
	c = f.answer(id, "sa")
	if c.State != "relearning" || c.Lapses != 1 || c.Successes != 3 || c.Reviews != 4 {
		t.Errorf("after a lapse: %+v", c)
	}
	if c.DueAt.Sub(f.at) != 10*time.Minute {
		t.Errorf("relearning step = %v", c.DueAt.Sub(f.at))
	}
}

func TestAnswersAreJudgedByTheServer(t *testing.T) {
	f := setup(t)
	cases := []struct {
		answer, ease string
		correct      bool
		rating       fsrs.Rating
	}{
		{"si", "", true, fsrs.Good},
		{" SHI", "hard", true, fsrs.Hard},
		{"shi", "easy", true, fsrs.Easy},
		{"", "", false, fsrs.Again},
		{"tsu", "easy", false, fsrs.Again}, // ease cannot rescue a wrong answer
	}
	for _, c := range cases {
		e := f.event("katakana:shi", c.answer)
		e.Ease = c.ease
		r := f.submit(e)
		if r.Correct != c.correct {
			t.Errorf("%q: correct = %v", c.answer, r.Correct)
		}
		if got := f.count(`SELECT rating FROM review_logs WHERE event_id = ?`, e.ID); got != int(c.rating) {
			t.Errorf("%q/%q: rating = %d, want %d", c.answer, c.ease, got, c.rating)
		}
	}
	if n := f.count(`SELECT COUNT(*) FROM review_logs WHERE answered_kana = 'tsu'`); n != 1 {
		t.Errorf("confusion with ツ not recorded")
	}
}

func TestResponseTimeDoesNotAffectScheduling(t *testing.T) {
	f := setup(t)
	fast, slow := f.event("hiragana:a", "a"), f.event("hiragana:i", "i")
	quick, long := 300, 59_000
	fast.ResponseMs, slow.ResponseMs = &quick, &long
	a, b := f.submit(fast).Card, f.submit(slow).Card
	if a.Stability != b.Stability || !a.DueAt.Equal(*b.DueAt) {
		t.Errorf("schedules differ: %+v %+v", a, b)
	}
}

func TestTracksAreIndependent(t *testing.T) {
	f := setup(t)
	f.answer("hiragana:nu", "nu")
	for _, other := range []string{"katakana:nu", "listening:nu"} {
		if c := f.card(other); c.State != "new" || c.Version != 0 {
			t.Errorf("%s changed: %+v", other, c)
		}
	}
}

func TestDuplicateEventsAreIdempotent(t *testing.T) {
	f := setup(t)
	e := f.event("hiragana:a", "a")
	first := f.submit(e)
	f.at = f.at.Add(time.Hour)
	again := f.submit(e)
	if !again.Duplicate || again.Outcome != OutcomeApplied || !again.Correct || again.Card.Version != first.Card.Version {
		t.Errorf("duplicate = %+v", again)
	}
	if n := f.count(`SELECT COUNT(*) FROM review_logs`); n != 1 {
		t.Errorf("logs = %d", n)
	}
	e.CardID = "hiragana:i"
	if r := f.submit(e); r.Outcome != OutcomeRejected {
		t.Errorf("reusing an id for another card = %+v", r)
	}
}

func TestOfflineChainAppliesInOrder(t *testing.T) {
	f := setup(t)
	start := f.at
	// Three answers on one card while offline; the client counts versions itself.
	var events []Event
	for i, answer := range []string{"ka", "", "ka"} {
		events = append(events, Event{ID: fmt.Sprintf("offline-chain-%04d", i), CardID: "hiragana:ka", BaseVersion: i,
			Answer: answer, ReviewedAt: start.Add(time.Duration(i) * time.Minute)})
	}
	f.at = start.Add(26 * time.Hour)
	results, err := f.Submit(context.Background(), events)
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range results {
		if r.Outcome != OutcomeApplied || r.Card.Version != i+1 {
			t.Errorf("event %d = %+v", i, r)
		}
	}
	c := f.card("hiragana:ka")
	if !c.LastReviewAt.Equal(start.Add(2 * time.Minute)) {
		t.Errorf("scheduled from %v, want the time of the offline answer", c.LastReviewAt)
	}
}

func TestStaleEventNeverOverwritesNewerState(t *testing.T) {
	f := setup(t)
	f.learn(kana.Hiragana, "ka")
	f.at = *f.card("hiragana:ka").DueAt
	offline := f.event("hiragana:ka", "") // answered on the phone, not yet sent

	f.at = f.at.Add(time.Hour)
	newer := f.answer("hiragana:ka", "ka") // answered on the laptop

	f.at = f.at.Add(time.Hour)
	r := f.submit(offline)
	if r.Outcome != OutcomeSuperseded {
		t.Fatalf("outcome = %+v", r)
	}
	after := f.card("hiragana:ka")
	if after.Version != newer.Version || after.Stability != newer.Stability || !after.DueAt.Equal(*newer.DueAt) || after.Lapses != 0 {
		t.Errorf("newer state changed: %+v -> %+v", newer, after)
	}
	if n := f.count(`SELECT COUNT(*) FROM review_logs WHERE outcome = 'superseded'`); n != 1 {
		t.Errorf("the answer should still be in the history")
	}
}

func TestLaterEventWithStaleVersionIsRebased(t *testing.T) {
	f := setup(t)
	e := f.event("hiragana:ka", "ka") // version 0
	f.answer("hiragana:ka", "ka")
	e.ReviewedAt = f.at.Add(30 * time.Minute)
	f.at = f.at.Add(time.Hour)
	r := f.submit(e)
	if r.Outcome != OutcomeRebased || r.Card.Version != 2 || !r.Card.LastReviewAt.Equal(e.ReviewedAt) {
		t.Errorf("result = %+v", r)
	}
}

func TestFutureClockIsClamped(t *testing.T) {
	f := setup(t)
	e := f.event("hiragana:a", "a")
	e.ReviewedAt = f.at.Add(400 * 24 * time.Hour)
	if c := f.submit(e).Card; !c.LastReviewAt.Equal(f.at) {
		t.Errorf("last review = %v", c.LastReviewAt)
	}
}

func TestInvalidEventsAreRejectedIndividually(t *testing.T) {
	f := setup(t)
	good := f.event("hiragana:a", "a")
	unknown, badID, long, badEase, noTime := good, good, good, good, good
	unknown.ID, unknown.CardID = "unknown-card-00001", "hiragana:ga"
	badID.ID = "x"
	long.ID, long.Answer = "long-answer-000001", strings.Repeat("a", 33)
	badEase.ID, badEase.Ease = "bad-ease-000000001", "trivial"
	noTime.ID, noTime.ReviewedAt = "no-time-0000000001", time.Time{}
	results, err := f.Submit(context.Background(), []Event{unknown, badID, long, badEase, noTime, good})
	if err != nil {
		t.Fatal(err)
	}
	for i, r := range results[:5] {
		if r.Outcome != OutcomeRejected || r.Reason == "" {
			t.Errorf("event %d = %+v", i, r)
		}
	}
	if results[5].Outcome != OutcomeApplied {
		t.Errorf("valid event = %+v", results[5])
	}
	if n := f.count(`SELECT COUNT(*) FROM review_logs`); n != 1 {
		t.Errorf("logs = %d", n)
	}
}

func TestCardAndLogAreStoredAtomically(t *testing.T) {
	f := setup(t)
	if _, err := f.db.Exec(`CREATE TRIGGER fail BEFORE INSERT ON review_logs BEGIN SELECT RAISE(ABORT, 'disk full'); END`); err != nil {
		t.Fatal(err)
	}
	e := f.event("hiragana:a", "a")
	if _, err := f.Submit(context.Background(), []Event{e}); err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Fatalf("err = %v", err)
	}
	if c := f.card("hiragana:a"); c.Version != 0 || c.State != "new" {
		t.Errorf("card changed without a log row: %+v", c)
	}
	if _, err := f.db.Exec(`DROP TRIGGER fail`); err != nil {
		t.Fatal(err)
	}
	if r := f.submit(e); r.Outcome != OutcomeApplied || r.Duplicate {
		t.Errorf("retry = %+v", r)
	}
}

// Studying at 09:00 and 07:30 the next morning in Taipei crosses a local day
// but not a UTC one. It must count as a day of retention.
func TestDaysFollowTheLearnersTimezone(t *testing.T) {
	f := setup(t)
	f.learn(kana.Hiragana, "ka")
	learned := f.card("hiragana:ka")
	f.at = time.Date(2026, 3, 3, 7, 30, 0, 0, taipei)
	if a, b := learned.LastReviewAt.UTC().Day(), f.at.UTC().Day(); a != b {
		t.Fatalf("test needs both reviews on one UTC day, got %d and %d", a, b)
	}
	next := f.answer("hiragana:ka", "ka")

	// The same answers at a time of day where both calendars agree.
	g := setup(t)
	g.at = time.Date(2026, 3, 2, 12, 0, 0, 0, taipei)
	g.learn(kana.Hiragana, "ka")
	g.at = time.Date(2026, 3, 3, 12, 0, 0, 0, taipei)
	want := g.answer("hiragana:ka", "ka")
	if math.Abs(next.Stability-want.Stability) > 1e-9 {
		t.Errorf("stability = %v, want %v", next.Stability, want.Stability)
	}
	if local := next.DueAt.In(taipei); local.Hour() != 7 || local.Minute() != 30 {
		t.Errorf("due at %v, want the same local time of day", local)
	}
}

func TestDesiredRetentionChangesIntervals(t *testing.T) {
	interval := func(retention float64) time.Duration {
		f := setup(t)
		f.set(func(s *Settings) { s.DesiredRetention = retention })
		f.learn(kana.Hiragana, "ka")
		f.at = *f.card("hiragana:ka").DueAt
		return f.answer("hiragana:ka", "ka").DueAt.Sub(f.at)
	}
	if relaxed, strict := interval(0.8), interval(0.95); relaxed <= strict {
		t.Errorf("interval at 80%% = %v, at 95%% = %v", relaxed, strict)
	}
}

func TestCurveMatchesTheLibrary(t *testing.T) {
	s := newScheduler(0.9, time.UTC)
	c := s.curve()
	for _, days := range []float64{0, 0.5, 3, 40} {
		drawn := math.Pow(1+c.Factor*days/7, c.Decay)
		if lib := s.f.ForgettingCurve(days, 7); math.Abs(drawn-lib) > 1e-12 {
			t.Errorf("recall after %v days: formula %v, library %v", days, drawn, lib)
		}
	}
}

func TestFirstQueueIntroducesFiveCharacters(t *testing.T) {
	f := setup(t)
	q := f.queue(ModeMixed, 0)
	if got := ids(q.Cards); got != "hiragana:a hiragana:i hiragana:u hiragana:e hiragana:o" {
		t.Errorf("queue = %s", got)
	}
	if q.Plan.New != 5 || q.Plan.Due != 0 || q.Plan.NewBeyondLimit != 87 {
		t.Errorf("plan = %+v", q.Plan)
	}
	if got := ids(f.queue("katakana", 0).Cards); !strings.HasPrefix(got, "katakana:a katakana:i") {
		t.Errorf("katakana queue = %s", got)
	}
	if got := f.queue("listening", 0).Cards; len(got) != 0 {
		t.Errorf("listening must wait for characters, got %s", ids(got))
	}
	f.set(func(s *Settings) { s.NewOrder = "paired" })
	if got := ids(f.queue(ModeMixed, 0).Cards); !strings.Contains(got, "hiragana:a") || !strings.Contains(got, "katakana:a") {
		t.Errorf("paired queue = %s", got)
	}
}

func TestDailyLimitAndListeningUnlock(t *testing.T) {
	f := setup(t)
	f.learn(kana.Hiragana, "a", "i", "u", "e", "o")
	if q := f.queue(ModeMixed, 0); len(q.Cards) != 0 {
		t.Errorf("limit reached, but queue = %s", ids(q.Cards))
	}
	if got := ids(f.queue(ModeMixed, 3).Cards); got != "hiragana:ka hiragana:ki hiragana:ku" {
		t.Errorf("three more = %s", got)
	}

	f.at = f.at.Add(24 * time.Hour)
	q := f.queue("listening", 0)
	if got := ids(q.Cards); got != "listening:a listening:i listening:u listening:e listening:o" {
		t.Errorf("listening on day two = %s", got)
	}
}

func TestReviewsDueLaterTodayAreIncluded(t *testing.T) {
	f := setup(t)
	f.at = time.Date(2026, 3, 2, 21, 0, 0, 0, taipei)
	f.learn(kana.Hiragana, "a")
	due := *f.card("hiragana:a").DueAt
	f.at = dayOf(due, taipei).start.Add(8 * time.Hour)
	if !f.at.Before(due) {
		t.Fatal("test needs a card due in the evening")
	}
	if q := f.queue("hiragana", 0); q.Plan.Due != 1 || q.Cards[0].ID != "hiragana:a" {
		t.Errorf("morning queue = %+v %s", q.Plan, ids(q.Cards))
	}
}

func TestBacklogHoldsBackNewItems(t *testing.T) {
	f := setup(t)
	f.set(func(s *Settings) { s.SessionSize = 200 })
	for _, c := range kana.All()[:40] {
		f.learn(kana.Hiragana, c.ID)
	}
	f.at = f.at.Add(60 * 24 * time.Hour)
	q := f.queue(ModeMixed, 0)
	if q.Plan.Due != 40 || q.Plan.New != 6 || q.Plan.NewHeld != 4 {
		t.Errorf("plan = %+v, want 3 characters and 3 sounds with 4 held back", q.Plan)
	}
	for i := 1; i < q.Plan.Due; i++ {
		if c := q.Cards[i]; c.Status == StatusNew && i < newEvery {
			t.Errorf("new item at position %d, before any reviews", i)
		}
	}
	f.set(func(s *Settings) { s.SessionSize = 30 })
	if q := f.queue(ModeMixed, 0); len(q.Cards) != 30 {
		t.Errorf("session size = %d", len(q.Cards))
	}
}

func TestMostForgottenComesFirst(t *testing.T) {
	f := setup(t)
	f.learn(kana.Hiragana, "a", "i")
	f.at = f.at.Add(24 * time.Hour)
	f.answer("hiragana:i", "") // weaker memory
	f.at = f.at.Add(40 * 24 * time.Hour)
	if got := f.queue("hiragana", 0).Cards[0].ID; got != "hiragana:i" {
		t.Errorf("first card = %s", got)
	}
}

func TestSeparateKeepsRelatedCardsApart(t *testing.T) {
	var cards []Card
	for _, id := range []string{"a", "a", "a", "i", "u", "e", "o", "ka", "ki", "ku", "ke", "ko"} {
		cards = append(cards, Card{KanaID: id})
	}
	out := separate(cards)
	if len(out) != len(cards) {
		t.Fatalf("length changed: %d", len(out))
	}
	last := map[string]int{}
	for i, c := range out {
		if p, ok := last[c.KanaID]; ok && i-p < minSeparation {
			t.Errorf("%s at %d and %d", c.KanaID, p, i)
		}
		last[c.KanaID] = i
	}
	if out := separate([]Card{{KanaID: "a"}, {KanaID: "a"}}); len(out) != 2 {
		t.Errorf("an unavoidable clash must not lose cards")
	}
}

func TestDashboardPhases(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	phase := func() Dashboard {
		f.Helper()
		d, err := f.Dashboard(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return d
	}
	if d := phase(); d.Phase != PhaseFresh || d.NextDue != nil || d.Plans[ModeMixed].New != 5 {
		t.Errorf("new learner: %+v", d)
	}
	f.learn(kana.Hiragana, "a")
	if d := phase(); d.Phase != PhaseReady || d.ReviewedToday != 2 || d.Tracks[kana.Hiragana].Introduced != 1 {
		t.Errorf("in progress: %+v", d)
	}
	f.learn(kana.Hiragana, "i", "u", "e", "o")
	d := phase()
	if d.Phase != PhaseResting || d.NextDue == nil || d.NextDue.Count != 5 {
		t.Errorf("done for today: %+v", d)
	}
	total := 0
	for _, u := range d.Upcoming {
		total += u.Count
	}
	if len(d.Upcoming) != 7 || d.Upcoming[0].Date != "2026-03-02" || total != 5 {
		t.Errorf("upcoming = %+v", d.Upcoming)
	}

	far := f.at.Add(100 * 24 * time.Hour).UnixMilli()
	if _, err := f.db.Exec(`UPDATE cards SET state = 2, stability = 10, difficulty = 5, last_review_at = ?, introduced_at = 1, due_at = ?`,
		f.at.UnixMilli(), far); err != nil {
		t.Fatal(err)
	}
	if d := phase(); d.Phase != PhaseComplete {
		t.Errorf("everything introduced: %s", d.Phase)
	}
	if _, err := f.db.Exec(`UPDATE cards SET stability = 90`); err != nil {
		t.Fatal(err)
	}
	if d := phase(); d.Phase != PhaseMastered || d.Tracks[kana.Listening].Strong != 45 {
		t.Errorf("everything strong: %s", d.Phase)
	}
}

func TestStats(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	empty, err := f.Stats(ctx, 30)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Observed.MedianResponseMs != nil || empty.Memory.AverageRecall != nil || len(empty.Activity) != 30 {
		t.Errorf("empty stats must not invent values: %+v", empty)
	}

	for i, ms := range []int{1000, 2000, 9000} {
		e := f.event("katakana:shi", []string{"tsu", "tsu", "shi"}[i])
		e.ResponseMs = &ms
		f.submit(e)
	}
	// 23:30 in Taipei is still the same local day, though UTC is at 15:30.
	f.at = time.Date(2026, 3, 2, 23, 30, 0, 0, taipei)
	f.answer("hiragana:a", "a")
	f.at = time.Date(2026, 3, 3, 0, 30, 0, 0, taipei)
	f.answer("hiragana:i", "i")

	st, err := f.Stats(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if st.Observed.Reviews != 5 || st.Observed.Correct != 3 || *st.Observed.MedianResponseMs != 2000 {
		t.Errorf("observed = %+v", st.Observed)
	}
	if n := len(st.Activity); st.Activity[n-1].Reviews != 1 || st.Activity[n-2].Reviews != 4 {
		t.Errorf("activity = %+v", st.Activity)
	}
	if len(st.Confusions) != 1 || st.Confusions[0] != (Confusion{kana.Katakana, "shi", "tsu", 2}) {
		t.Errorf("confusions = %+v", st.Confusions)
	}
	if st.Memory.Introduced != 3 || st.Memory.AverageRecall == nil {
		t.Errorf("memory = %+v", st.Memory)
	}
}

func TestSlipperyFollowsRecentAnswers(t *testing.T) {
	f := setup(t)
	for _, a := range []string{"", "nu", "ne"} {
		f.answer("hiragana:me", a)
		f.at = f.at.Add(time.Minute)
	}
	if !f.card("hiragana:me").Slippery {
		t.Error("three misses should mark the card")
	}
	for range 8 {
		f.answer("hiragana:me", "me")
		f.at = f.at.Add(time.Minute)
	}
	if f.card("hiragana:me").Slippery {
		t.Error("a run of correct answers should clear the mark")
	}
}

func TestCharacterDetail(t *testing.T) {
	f := setup(t)
	f.answer("hiragana:wo", "o")
	f.answer("listening:o", "o")
	d, err := f.Character(context.Background(), "wo")
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Cards) != 3 || d.Cards[2].ID != "listening:o" || len(d.History) != 2 {
		t.Errorf("detail = %+v", d)
	}
	if _, err := f.Character(context.Background(), "ga"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestSettingsValidation(t *testing.T) {
	f := setup(t)
	ctx := context.Background()
	base, err := f.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if base.DesiredRetention != 0.9 || base.Timezone != "Asia/Taipei" {
		t.Errorf("defaults = %+v", base)
	}
	for field, change := range map[string]func(*Settings){
		"newPerDay":        func(s *Settings) { s.NewPerDay = -1 },
		"sessionSize":      func(s *Settings) { s.SessionSize = 1000 },
		"desiredRetention": func(s *Settings) { s.DesiredRetention = math.NaN() },
		"timezone":         func(s *Settings) { s.Timezone = "Local" },
		"defaultMode":      func(s *Settings) { s.DefaultMode = "kanji" },
		"voice":            func(s *Settings) { s.Voice = "robot" },
		"kanaFont":         func(s *Settings) { s.KanaFont = "comic" },
	} {
		v := base
		change(&v)
		var invalid *ValidationError
		if err := f.SaveSettings(ctx, v); !errors.As(err, &invalid) || invalid.Field != field {
			t.Errorf("%s: err = %v", field, err)
		}
	}
}

// The practice screen predicts learning steps while offline. This records what
// FSRS really does, and web/tests/session.test.ts holds the frontend to it.
// Run with UPDATE=1 to rewrite the file after upgrading go-fsrs.
func TestLearningStepsMatchTheFrontend(t *testing.T) {
	s := newScheduler(0.9, time.UTC)
	start := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	names := map[fsrs.State]string{fsrs.New: "new", fsrs.Learning: "learning", fsrs.Review: "review", fsrs.Relearning: "relearning"}
	ratings := []struct {
		name   string
		rating fsrs.Rating
	}{{"again", fsrs.Again}, {"hard", fsrs.Hard}, {"good", fsrs.Good}, {"easy", fsrs.Easy}}

	type key struct {
		state     fsrs.State
		remaining int
	}
	var lines []string
	seen := map[key]bool{}
	pending := []fsrs.Card{fsrs.NewCard(start)}
	for len(pending) > 0 {
		card := pending[0]
		pending = pending[1:]
		k := key{card.State, int(card.RemainingSteps)}
		if seen[k] {
			continue
		}
		seen[k] = true
		for _, r := range ratings {
			next, err := s.next(card, start.Add(time.Duration(len(lines)+1)*time.Hour), r.rating)
			if err != nil {
				t.Fatal(err)
			}
			lines = append(lines, fmt.Sprintf(`  {"state": %q, "remaining": %d, "result": %q, "next": %q, "nextRemaining": %d}`,
				names[card.State], card.RemainingSteps, r.name, names[next.State], next.RemainingSteps))
			pending = append(pending, next)
		}
	}
	got := "[\n" + strings.Join(lines, ",\n") + "\n]\n"
	const file = "testdata/steps.json"
	if os.Getenv("UPDATE") != "" {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("learning steps changed:\n%s", got)
	}
}
