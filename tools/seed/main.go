// Command seed fills a database with a SIMULATED study history, for screenshots
// and manual testing. It is never part of the kana binary.
//
//	go run ./tools/seed -days 40 /tmp/demo/kana.db
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"time"

	"kana/internal/database"
	"kana/internal/kana"
	"kana/internal/review"
)

// lookalikes are the mistakes the simulated learner tends to make.
var lookalikes = map[string]string{
	"hiragana:nu": "me", "hiragana:me": "nu", "hiragana:ru": "ro", "hiragana:ro": "ru", "hiragana:ha": "ho",
	"hiragana:wa": "ne", "hiragana:re": "ne", "hiragana:sa": "ki", "katakana:shi": "tsu", "katakana:tsu": "shi",
	"katakana:so": "n", "katakana:n": "so", "listening:ra": "da", "listening:hi": "shi",
}

func main() {
	days := flag.Int("days", 40, "days of history to simulate")
	perDay := flag.Int("new", 5, "new characters and sounds per day")
	finishToday := flag.Bool("finish-today", false, "also complete today's session")
	seed := flag.Uint64("seed", 7, "random seed")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatal("usage: seed [flags] <database file>")
	}

	ctx := context.Background()
	db, err := database.Open(ctx, flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	start := time.Now().AddDate(0, 0, -*days)
	clock := start
	service := review.NewService(db, func() time.Time { return clock })
	settings, err := service.Settings(ctx)
	if err != nil {
		log.Fatal(err)
	}
	settings.NewPerDay, settings.NewListening, settings.SessionSize = *perDay, *perDay, 200
	if err := service.SaveSettings(ctx, settings); err != nil {
		log.Fatal(err)
	}

	rng := rand.New(rand.NewPCG(*seed, 1))
	answers := 0
	sessions := *days
	if *finishToday {
		sessions++
	}
	for d := range sessions {
		clock = start.AddDate(0, 0, d).Add(-time.Duration(rng.IntN(90)) * time.Minute)
		if d < *days && d > 3 && rng.Float64() < 0.12 {
			continue // a skipped day
		}
		for range 12 { // until nothing is left
			q, err := service.Queue(ctx, review.ModeMixed, 0)
			if err != nil {
				log.Fatal(err)
			}
			if len(q.Cards) == 0 {
				break
			}
			for _, c := range q.Cards {
				character, _ := kana.Lookup(c.KanaID)
				chance := 0.86
				if c.Recall != nil {
					chance = min(0.97, *c.Recall)
				}
				answer := character.Romaji
				mistake, hard := lookalikes[c.ID]
				if hard {
					chance -= 0.22
				}
				if rng.Float64() > chance {
					answer = ""
					if hard && rng.Float64() < 0.8 {
						answer = mistake
					}
				}
				ms := int(1100 + rng.ExpFloat64()*1500)
				clock = clock.Add(time.Duration(ms+2500) * time.Millisecond)
				answers++
				if _, err := service.Submit(ctx, []review.Event{{
					ID: fmt.Sprintf("simulated-%010d", answers), CardID: c.ID, BaseVersion: c.Version,
					Answer: answer, ResponseMs: &ms, ReviewedAt: clock,
				}}); err != nil {
					log.Fatal(err)
				}
			}
			clock = clock.Add(2 * time.Minute)
		}
	}
	settings.SessionSize = 30
	if err := service.SaveSettings(ctx, settings); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Simulated %d answers over %d days.\n", answers, *days)
}
