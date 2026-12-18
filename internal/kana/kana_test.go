package kana

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDatasetIsComplete(t *testing.T) {
	const hira = "あいうえおかきくけこさしすせそたちつてとなにぬねのはひふへほまみむめもやゆよらりるれろわをん"
	const kata = "アイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワヲン"
	var h, k strings.Builder
	seen := map[[2]any]bool{}
	for _, c := range All() {
		h.WriteString(c.Hiragana)
		k.WriteString(c.Katakana)
		if c.Accepts[0] != c.Romaji {
			t.Errorf("%s: canonical romaji must be the first accepted reading", c.ID)
		}
		cell := [2]any{c.Row, c.Column}
		if seen[cell] {
			t.Errorf("%s: cell %v used twice", c.ID, cell)
		}
		seen[cell] = true
		if _, ok := Lookup(c.Sound); !ok {
			t.Errorf("%s: unknown sound %q", c.ID, c.Sound)
		}
	}
	if h.String() != hira {
		t.Errorf("hiragana = %s", h.String())
	}
	if k.String() != kata {
		t.Errorf("katakana = %s", k.String())
	}
	// Unoccupied gojūon cells must not exist.
	for _, gap := range [][2]any{{"ya", 1}, {"ya", 3}, {"wa", 1}, {"wa", 2}, {"wa", 3}} {
		if seen[gap] {
			t.Errorf("cell %v should be empty", gap)
		}
	}
}

func TestItemsMergeIdenticalSounds(t *testing.T) {
	count := map[Track]int{}
	for _, it := range Items() {
		count[it.Track]++
		if it.ID == "listening:wo" {
			t.Error("を must not have its own listening item: it sounds like お")
		}
	}
	if count[Hiragana] != 46 || count[Katakana] != 46 || count[Listening] != 45 {
		t.Errorf("item counts = %v", count)
	}
}

func TestCheck(t *testing.T) {
	// The frontend runs the same cases: web/tests/kana.test.ts.
	raw, err := os.ReadFile("testdata/answers.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID      string
		Track   Track
		Answer  string
		Correct bool
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		ch, ok := Lookup(c.ID)
		if !ok {
			t.Fatalf("missing %s", c.ID)
		}
		if got := Check(ch, c.Track, c.Answer); got != c.Correct {
			t.Errorf("Check(%s, %s, %q) = %v, want %v", c.ID, c.Track, c.Answer, got, c.Correct)
		}
	}
}

// No reading may be accepted for two characters, except "o" for お and を.
func TestAcceptedReadingsAreUnambiguous(t *testing.T) {
	owner := map[string]string{}
	for _, c := range All() {
		for _, a := range c.Accepts {
			if Normalize(a) != a {
				t.Errorf("%s: reading %q is not normalised", c.ID, a)
			}
			if prev, dup := owner[a]; dup && a != "o" {
				t.Errorf("reading %q belongs to both %s and %s", a, prev, c.ID)
			} else if !dup {
				owner[a] = c.ID
			}
		}
	}
}

func TestIdentify(t *testing.T) {
	if c, ok := Identify(" NU "); !ok || c.Hiragana != "ぬ" {
		t.Errorf("Identify(NU) = %v %v", c, ok)
	}
	if c, ok := Identify("o"); !ok || c.ID != "o" {
		t.Errorf("Identify(o) = %v %v", c, ok)
	}
	if _, ok := Identify("kx"); ok {
		t.Error("kx is not a reading")
	}
}
