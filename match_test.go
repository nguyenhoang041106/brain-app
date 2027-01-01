package main

import (
	"os"
	"strings"
	"testing"
)

type asked struct{ want, said string }

func sentences(t *testing.T, file string) (out []asked) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range strings.Split(string(b), "\n") {
		if want, said, ok := strings.Cut(strings.TrimSpace(l), "|"); ok && l[0] != '#' {
			out = append(out, asked{want, said})
		}
	}
	return out
}

// rates says how many sentences get the right tool first, among the three that
// are shown, and how many that fit no tool are left alone.
func rates(t *testing.T, file string) (first, three, left, tools, none int) {
	m := NewMatcher(loadCatalog().Tools, nil)
	for _, a := range sentences(t, file) {
		got := m.Find(a.said)
		if a.want == "none" {
			none++
			if got[0].Score < fits {
				left++
			} else {
				t.Logf("none, but %s %.2f: %s", got[0].ID, got[0].Score, a.said)
			}
			continue
		}
		tools++
		at := -1
		for i, g := range got[:3] {
			if g.ID == a.want {
				at = i
			}
		}
		if at == 0 {
			first++
		}
		if at >= 0 {
			three++
		}
		if at != 0 || got[0].Score < fits {
			t.Logf("%s at %d: %v: %s", a.want, at+1, got[:3], a.said)
		}
	}
	return
}
func TestSealedSentences(t *testing.T) {
	first, three, left, tools, none := rates(t, "ask-sealed.txt")
	t.Logf("first %d, in three %d of %d; left alone %d of %d", first, three, tools, left, none)
	if first < 77 || three < 83 { // what it was when these sentences were run for the first time
		t.Error("fewer than on the first run")
	}
}

func TestSentencesForTuning(t *testing.T) {
	first, three, left, tools, none := rates(t, "ask-tune.txt")
	t.Logf("first %d, in three %d of %d; left alone %d of %d", first, three, tools, left, none)
	if first < 77 || three < 79 {
		t.Error("fewer than before")
	}
}
