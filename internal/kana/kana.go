// Package kana holds the fixed learning content: the 46 basic syllables in both
// scripts, their romanisations and the rules for judging a typed answer.
//
// kana.json is the single source of truth. The frontend imports the same file
// at build time so offline grading can never disagree with the server.
package kana

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed kana.json
var raw []byte

// Track is one independently remembered skill.
type Track string

const (
	Hiragana  Track = "hiragana"
	Katakana  Track = "katakana"
	Listening Track = "listening"
)

// Tracks lists every track in display order.
var Tracks = []Track{Hiragana, Katakana, Listening}

// Character is one syllable of the gojūon table.
type Character struct {
	ID       string   `json:"id"`
	Hiragana string   `json:"hiragana"`
	Katakana string   `json:"katakana"`
	Romaji   string   `json:"romaji"`
	Accepts  []string `json:"accepts"`
	Row      string   `json:"row"`
	Column   int      `json:"column"`
	// Sound is the pronunciation category. It names both the audio file and the
	// listening item. を shares お's sound, so it has no listening item.
	Sound string `json:"sound"`
	// ListeningAccepts overrides Accepts when only the sound was presented.
	ListeningAccepts []string `json:"listeningAccepts,omitempty"`
}

// Item is one learning item: a character in one track.
type Item struct {
	ID       string
	Track    Track
	KanaID   string
	Position int
}

var (
	characters []Character
	byID       = map[string]Character{}
	items      []Item
)

func init() {
	if err := json.Unmarshal(raw, &characters); err != nil {
		panic(fmt.Sprintf("kana: embedded dataset is invalid: %v", err))
	}
	for _, c := range characters {
		byID[c.ID] = c
	}
	for _, t := range Tracks {
		for i, c := range characters {
			if t == Listening && c.Sound != c.ID {
				continue
			}
			items = append(items, Item{ID: string(t) + ":" + c.ID, Track: t, KanaID: c.ID, Position: i})
		}
	}
}

// All returns the characters in gojūon order.
func All() []Character { return characters }

// Items returns every learning item, grouped by track in gojūon order.
func Items() []Item { return items }

// Lookup finds a character by ID.
func Lookup(id string) (Character, bool) {
	c, ok := byID[id]
	return c, ok
}

// Normalize removes differences that carry no meaning: case, surrounding or
// inner whitespace, full-width Latin letters and typographic apostrophes.
func Normalize(answer string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(answer) {
		switch {
		case r >= 'Ａ' && r <= 'Ｚ':
			r = r - 'Ａ' + 'a'
		case r >= 'ａ' && r <= 'ｚ':
			r = r - 'ａ' + 'a'
		case r == '’' || r == '‘' || r == '＇':
			r = '\''
		}
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\u3000' || r == '\u00a0' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Check reports whether answer is an accepted reading of the character in the
// given track. Matching is exact after normalisation; there is no fuzziness.
func Check(c Character, t Track, answer string) bool {
	a := Normalize(answer)
	if a == "" {
		return false
	}
	accepts := c.Accepts
	if t == Listening && c.ListeningAccepts != nil {
		accepts = c.ListeningAccepts
	}
	for _, want := range accepts {
		if a == want {
			return true
		}
	}
	return false
}

// Identify returns the character an answer names, for recording confusions.
// An ambiguous "o" resolves to お, the first match in gojūon order.
func Identify(answer string) (Character, bool) {
	a := Normalize(answer)
	for _, c := range characters {
		for _, want := range c.Accepts {
			if a == want {
				return c, true
			}
		}
	}
	return Character{}, false
}
