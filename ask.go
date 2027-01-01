package main

import (
	"math"
	"slices"
	"sort"
	"strings"
)

// Found is a note for what was typed, with a fact that answers by itself.
type Found struct {
	Hit
	Have   string // how many of a part there are
	Places string // and where
	Whole  bool   // the note has every word that counts
}

// FindFor looks for notes that fit a sentence. Small words do not count, and a
// note may miss a word if it has the rare ones. same holds words that mean the
// same in Vietnamese and English.
func (v *Vault) FindFor(said string, same [][]string, most int) []Found {
	said = lowerCase(said)
	type want struct {
		ways   [][]rune
		weight float64
	}
	var wants []want
	rest := " " + strings.Join(strings.FieldsFunc(said, func(r rune) bool { return strings.ContainsRune(" \t\n?!,;:\"“”()", r) }), " ") + " "
	flat := string(lettersOf(rest).plain)
	for _, group := range same {
		for _, w := range group {
			key := " " + string(lettersOf(w).plain) + " "
			if at := strings.Index(flat, key); at >= 0 {
				var ways [][]rune
				for _, g := range group {
					ways = append(ways, []rune(g))
				}
				wants = append(wants, want{ways: ways})
				r := []rune(rest)
				n := len([]rune(flat[:at]))
				rest = string(r[:n]) + " " + string(r[n+len([]rune(key))-1:])
				flat = string(lettersOf(rest).plain)
				break
			}
		}
	}
	for _, w := range strings.Fields(rest) {
		w = strings.Trim(w, ".'’")
		if len([]rune(w)) < 2 || small[string(lettersOf(w).plain)] || asksOnly[string(lettersOf(w).plain)] {
			continue
		}
		wants = append(wants, want{ways: [][]rune{[]rune(w)}})
	}
	out := []Found{}
	if len(wants) == 0 {
		return out
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	in := func(n *Note, w want) (found, title bool) {
		for _, r := range w.ways {
			if n.head.find(r, 0) >= 0 {
				return true, true
			}
			found = found || n.words.find(r, 0) >= 0
		}
		return found, false
	}
	type seen struct{ text, title []bool }
	all := make([]seen, len(v.order))
	sum := 0.
	for i := range wants {
		hits := 0
		for k, p := range v.order {
			f, t := in(v.notes[p], wants[i])
			all[k].text, all[k].title = append(all[k].text, f), append(all[k].title, t)
			if f {
				hits++
			}
		}
		wants[i].weight = math.Log(1 + float64(len(v.order)+1)/(float64(hits)+.5))
		sum += wants[i].weight
	}
	score := map[string]float64{}
	for k, p := range v.order {
		got, extra, whole := 0., 0., true
		for i, w := range wants {
			if all[k].text[i] {
				got += w.weight
			} else {
				whole = false
			}
			if all[k].title[i] {
				extra += w.weight
			}
		}
		if got/sum < .6 {
			continue
		}
		n := v.notes[p]
		f := Found{Hit: Hit{NoteInfo: n.NoteInfo}, Whole: whole}
		f.Have, f.Places = part(n)
		score[p] = got + extra
		if f.Have != "" {
			score[p] += .5 * sum
		}
		out = append(out, f)
	}
	sort.SliceStable(out, func(i, j int) bool { return score[out[i].Path] > score[out[j].Path] })
	if slices.ContainsFunc(out, func(f Found) bool { return f.Whole }) {
		out = slices.DeleteFunc(out, func(f Found) bool { return !f.Whole })
	}
	out = out[:min(len(out), most)]
	var shown []string
	for _, w := range wants {
		for _, r := range w.ways {
			shown = append(shown, string(r))
		}
	}
	for i := range out {
		out[i].Snippet = v.notes[out[i].Path].snippet(shown)
	}
	return out
}

// Words of the question itself. A note rarely holds them.
var asksOnly = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields("find show tell note notes search open write wrote look know many much still have left tim xem ghi chu bao nhieu viet gi doc mo biet nam dau o con") {
		m[w] = true
	}
	return m
}()

// part reads the count and the places that the parts brain keeps in a note.
func part(n *Note) (have, places string) {
	is := false
	for _, p := range n.Props {
		switch p.Key {
		case "tags", "tag":
			for _, t := range strings.FieldsFunc(p.Value, func(r rune) bool { return r == ',' || r == ' ' }) {
				is = is || t == "part"
			}
		case "have":
			have = p.Value
		case "places":
			places = p.Value
		}
	}
	if !is {
		return "", ""
	}
	return have, places
}
