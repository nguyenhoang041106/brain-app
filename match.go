package main

import (
	"math"
	"slices"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// The matcher finds the tool that fits a sentence. It has no AI in it: every
// tool brings example sentences, and the words that only few tools use count
// most. Accents may be left out, and one wrong letter in a longer word is fine.

// Words that say little by themselves. They still count as part of a pair,
// such as "should I".
var small = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`a an the i me my mine you your we our it its is are am was were be been do does did done have has had can could will would
		to of in on at for with from by into about and or but if so that this these those there here what which who how when where why please want need like
		get got let some any all just then than as not no yes im ive dont cant id s t up out
		toi minh ban cua la va co khong duoc nao gi cai cho voi thi de o tu den nhung cac mot nhu the nay do roi da dang se ma ra vao len a nhe giup lam muon can em anh di
		trong ve con hay hoac neu ai sao tai bi`) {
		m[w] = true
	}
	return m
}()

// word is one word of a sentence: as it was typed, and without accents and endings.
type word struct{ exact, root string }

func wordsOf(s string) []word {
	s = lowerCase(norm.NFC.String(strings.NewReplacer("’", "", "'", "").Replace(s)))
	var out []word
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		out = append(out, word{f, root(string(lettersOf(f).plain))})
	}
	return out
}

// root takes the usual English endings off, so "saving" and "save" are one word.
// No Vietnamese syllable is long enough to lose anything that matters.
func root(w string) string {
	if small[w] {
		return w
	}
	for _, e := range [][2]string{{"ies", "y"}, {"ing", ""}, {"ed", ""}, {"s", ""}} {
		if cut, ok := strings.CutSuffix(w, e[0]); ok && len(cut) > 2 && !strings.HasSuffix(cut, "s") {
			w = cut + e[1]
			break
		}
	}
	if n := len(w); n > 3 && w[n-1] == w[n-2] && w[n-1] != 's' && w[n-1] != 'l' && w[n-1] != 'e' { // planned, plan
		w = w[:n-1]
	}
	if cut := strings.TrimSuffix(w, "e"); len(w) > 3 && !small[cut] { // "note" is not "not"
		w = cut
	}
	return w
}

func pair(a, b word) word { return word{a.exact + " " + b.exact, a.root + " " + b.root} }

// pieces are the words that count, and every pair of neighbours.
func pieces(s string) []word {
	all := wordsOf(s)
	var out []word
	for i, w := range all {
		if !small[w.root] {
			out = append(out, w)
		}
		if i > 0 {
			out = append(out, pair(all[i-1], w))
		}
	}
	return out
}

type example struct {
	tool    int
	pieces  []word
	learned bool
}

type Matcher struct {
	ids      []string
	examples []example
	known    map[string]map[string]bool // root -> the ways it is written in the examples
	weight   map[string]float64
	roots    []string // single words, for spelling mistakes
	top      float64  // weight of a word that no tool knows
}

// NewMatcher learns the example sentences of every tool. learned holds what
// was typed before, with the tool that was then opened.
func NewMatcher(tools []*Tool, learned []Pick) *Matcher {
	m := &Matcher{known: map[string]map[string]bool{}, weight: map[string]float64{}}
	in := map[string]map[int]bool{}
	add := func(t int, text string, learned bool) {
		e := example{t, pieces(text), learned}
		m.examples = append(m.examples, e)
		for _, p := range e.pieces {
			if in[p.root] == nil {
				in[p.root], m.known[p.root] = map[int]bool{}, map[string]bool{}
			}
			in[p.root][t] = true
			m.known[p.root][p.exact] = true
		}
	}
	for i, t := range tools {
		m.ids = append(m.ids, t.ID)
		add(i, t.Name, false)
		for _, l := range []string{"en", "vi"} {
			add(i, t.Want[l], false)
		}
		for _, f := range t.Find {
			add(i, f, false)
		}
		for _, p := range learned {
			if p.Tool == t.ID {
				add(i, p.Said, true)
			}
		}
	}
	n := float64(len(tools))
	m.top = math.Log((n + 1) / 1.5)
	for r, where := range in {
		m.weight[r] = math.Log((n + 1) / (float64(len(where)) + .5))
		if strings.Contains(r, " ") {
			a, b, _ := strings.Cut(r, " ")
			if small[a] && small[b] {
				m.weight[r] *= .6
			}
		} else {
			m.roots = append(m.roots, r)
		}
	}
	sort.Strings(m.roots)
	return m
}

// Match is a tool that fits, from 0 (not at all) to 1.
type Match struct {
	ID    string
	Score float64
}

const fits = .3 // below this a tool is only a guess

// Find returns every tool, best first.
func (m *Matcher) Find(said string) []Match {
	asked := pieces(said)
	value := map[string]float64{} // root -> how much a match counts
	total := 0.
	for i, p := range asked {
		ways := m.known[p.root]
		if ways == nil && !strings.Contains(p.root, " ") {
			if r := m.spelled(p.root); r != "" {
				asked[i].root = r
				if _, twice := value[r]; !twice {
					value[r] = .7 * m.weight[r]
					total += m.weight[r]
				}
				continue
			}
			total += m.top
			continue
		}
		if ways == nil {
			continue // a pair that nobody uses says nothing
		}
		if _, twice := value[p.root]; twice {
			continue
		}
		w := m.weight[p.root]
		total += w
		value[p.root] = w
		if string(lettersOf(p.exact).plain) != p.exact && !ways[p.exact] {
			value[p.root] = .4 * w // the same letters with other accents are another word
		}
	}
	score := make([]float64, len(m.ids))
	if total > 0 {
		has := make([]map[string]bool, len(m.ids))
		best := make([]float64, len(m.ids))
		whole := strings.Join(rootsOf(said), " ")
		for _, e := range m.examples {
			if has[e.tool] == nil {
				has[e.tool] = map[string]bool{}
			}
			same, size := 0., 0.
			for _, p := range e.pieces {
				size += m.weight[p.root]
				if v, ok := value[p.root]; ok {
					same += v
					has[e.tool][p.root] = true
				}
			}
			if size > 0 {
				s := 2 * same / (size + total)
				if e.learned {
					s *= 1.3
				}
				best[e.tool] = max(best[e.tool], min(s, 1.2))
			}
		}
		for t := range m.ids {
			sum := 0.
			for r := range has[t] {
				sum += value[r]
			}
			score[t] = .55*sum/total + .45*best[t]
		}
		for _, e := range m.examples { // word for word what was typed once before
			if e.learned && joined(e.pieces) == joined(asked) && whole != "" {
				score[e.tool] += .5
			}
		}
	}
	out := make([]Match, len(m.ids))
	for i, id := range m.ids {
		out[i] = Match{id, math.Round(min(score[i], 1)*1000) / 1000}
	}
	slices.SortStableFunc(out, func(a, b Match) int {
		if a.Score > b.Score {
			return -1
		} else if a.Score < b.Score {
			return 1
		}
		return 0
	})
	return out
}

func rootsOf(s string) (out []string) {
	for _, w := range wordsOf(s) {
		out = append(out, w.root)
	}
	return
}

func joined(p []word) string {
	s := ""
	for _, w := range p {
		s += w.root + "|"
	}
	return s
}

// spelled finds the known word that one or two wrong letters would make of w.
func (m *Matcher) spelled(w string) string {
	if len(w) < 5 {
		return ""
	}
	most, found := 1, ""
	if len(w) >= 9 {
		most = 2
	}
	for _, r := range m.roots {
		if len(r) < 4 || r[0] != w[0] || len(r)-len(w) > most || len(w)-len(r) > most {
			continue
		}
		if d := wrongLetters(w, r); d <= most {
			if most, found = d, r; d == 1 {
				break
			}
		}
	}
	return found
}

// wrongLetters counts letters that are missing, extra, different or swapped.
func wrongLetters(a, b string) int {
	rows := make([][]int, len(a)+1)
	for i := range rows {
		rows[i] = make([]int, len(b)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			rows[i][j] = min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				rows[i][j] = min(rows[i][j], rows[i-2][j-2]+1)
			}
		}
	}
	return rows[len(a)][len(b)]
}
