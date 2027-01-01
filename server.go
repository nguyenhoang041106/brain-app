package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

//go:embed web
var web embed.FS

// Suggestion is a folder offered on the first screen.
type Suggestion struct{ Label, Path string }

// Shown is a tool as the page gets it.
type Shown struct {
	*Tool
	State string `json:"state"`
}

type State struct {
	Folder      string
	Count       int
	Problems    []string
	Suggestions []Suggestion
	Lang        string
	Groups      []Group
	Tools       []Shown
	Python      bool
	Away        int
	Trouble     string // about my-tools.json or the settings
	Data        string
	Version     string
}

type server struct {
	*app
	suggest []Suggestion
	handler http.Handler
	stay    stay
}

const policy = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; " +
	"img-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

// The pages that other tools wrote may use only their own styles. Their scripts do not run.
const pagePolicy = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; base-uri 'none'; form-action 'none'; frame-ancestors 'self'"

// NewServer serves the page and its data. host is the only address it answers
// to, so another website cannot reach the notes through the browser.
func NewServer(host string, a *app, suggest []Suggestion) *server {
	s := &server{app: a, suggest: suggest}
	files, _ := fs.Sub(web, "web")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(files))
	mux.HandleFunc("GET /page/{id}", s.servePage)
	mux.HandleFunc("GET /api/hello", func(w http.ResponseWriter, _ *http.Request) { send(w, 200, "Brain app") })
	mux.HandleFunc("GET /api/state", s.state)
	mux.HandleFunc("GET /api/stay", s.stay.serve)
	mux.HandleFunc("GET /api/hints", func(w http.ResponseWriter, _ *http.Request) { send(w, 200, a.hints(time.Now())) })
	mux.HandleFunc("GET /api/ask", s.ask)
	mux.HandleFunc("GET /api/page", s.page)

	type asked struct{ Path, ID, Said, Key, Lang, Name string }
	post := func(path string, do func(asked) error) {
		mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
			var ask asked
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&ask); err != nil {
				send(w, http.StatusBadRequest, "This could not be read.")
				return
			}
			if err := do(ask); err != nil {
				send(w, http.StatusBadRequest, err.Error())
				return
			}
			send(w, 200, true)
		})
	}
	post("/api/open", func(q asked) error {
		if err := a.open(q.Path); err != nil {
			return err
		}
		return a.store.change(func(s *Settings) { s.Vault = a.vaultFolder() })
	})
	post("/api/lang", func(q asked) error {
		if q.Lang != "en" && q.Lang != "vi" {
			q.Lang = ""
		}
		return a.store.change(func(s *Settings) { s.Lang = q.Lang })
	})
	post("/api/start", func(q asked) error {
		t := a.tool(q.ID)
		if t == nil {
			return errGone
		}
		if t.Kind != "inside" && t.Kind != "say" { // these two happen in the window
			if err := a.start(t); err != nil {
				return err
			}
		}
		a.learn(q.Said, t.ID)
		return nil
	})
	post("/api/hide", func(q asked) error {
		return a.store.change(func(s *Settings) {
			now := time.Now()
			for k, d := range s.Hidden { // a year is enough to remember that
				if t, err := time.Parse(time.DateOnly, d); err != nil || now.Sub(t) > 365*day {
					delete(s.Hidden, k)
				}
			}
			s.Hidden[q.Key] = now.Format(time.DateOnly)
		})
	})
	post("/api/obsidian", func(q asked) error { return a.obsidian(q.Path) })
	post("/api/mine/remove", func(q asked) error { return a.store.removeMine(q.Name) })
	mux.HandleFunc("POST /api/mine", func(w http.ResponseWriter, r *http.Request) {
		var m Mine
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&m); err != nil {
			send(w, http.StatusBadRequest, "This could not be read.")
		} else if err := a.store.addMine(m); err != nil {
			send(w, http.StatusBadRequest, err.Error())
		} else {
			send(w, 200, true)
		}
	})

	mux.HandleFunc("GET /api/notes", s.withVault(func(v *Vault, _ *http.Request) (any, int) {
		return v.Notes(), 200
	}))
	mux.HandleFunc("GET /api/search", s.withVault(func(v *Vault, r *http.Request) (any, int) {
		return v.Search(r.URL.Query().Get("q")), 200
	}))
	mux.HandleFunc("GET /api/links", s.withVault(func(v *Vault, _ *http.Request) (any, int) {
		return v.Links(), 200
	}))
	mux.HandleFunc("GET /api/check", s.withVault(func(v *Vault, r *http.Request) (any, int) {
		days, err := strconv.Atoi(r.URL.Query().Get("days"))
		if err != nil || days < 0 {
			days = 90
		}
		return v.Check(time.Now(), days), 200
	}))
	mux.HandleFunc("GET /api/note", s.withVault(func(v *Vault, r *http.Request) (any, int) {
		n, ok := v.Note(r.URL.Query().Get("path"))
		if !ok {
			return "This note is not in the folder any more.", 404
		}
		return map[string]any{"Path": n.Path, "Title": n.Title, "Props": n.Props,
			"Modified": n.Modified, "HTML": v.Render(n.Path, n.Body), "LinkedFrom": v.LinkedFrom(n.Path)}, 200
	}))
	s.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		api := strings.HasPrefix(r.URL.Path, "/api/")
		if r.Host != host || api && r.Header.Get("X-Explorer") != "1" {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
	return s
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) { s.handler.ServeHTTP(w, r) }

func send(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if code != 200 {
		value = map[string]any{"Error": value}
	}
	json.NewEncoder(w).Encode(value)
}

func (s *server) withVault(do func(*Vault, *http.Request) (any, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, _ := s.current()
		if v == nil {
			send(w, http.StatusConflict, "No folder is open yet.")
			return
		}
		v.Refresh()
		value, code := do(v, r)
		send(w, code, value)
	}
}

func (s *server) state(w http.ResponseWriter, _ *http.Request) {
	v, folder := s.current()
	tools, trouble := s.tools()
	st := State{Folder: folder, Problems: []string{}, Suggestions: s.suggest, Lang: s.store.get().Lang, Groups: s.catalog.Groups,
		Python: s.python() != "", Away: s.away, Trouble: trouble, Data: s.store.folder, Version: version}
	for _, t := range tools {
		st.Tools = append(st.Tools, Shown{t, s.kit.state(t, s.python())})
	}
	if v != nil {
		v.Refresh()
		st.Count = len(v.Notes())
		st.Problems = append(st.Problems, v.Problems()...)
	}
	send(w, 200, st)
}

// ask answers a sentence with the tools that fit and the notes that hold it.
func (s *server) ask(w http.ResponseWriter, r *http.Request) {
	said := r.URL.Query().Get("q")
	if len(said) > 1000 {
		said = said[:1000]
	}
	said = strings.ToValidUTF8(said, "")
	tools, _ := s.tools()
	got := NewMatcher(tools, s.store.get().Picks).Find(said)
	best := got[:0:0]
	for i, m := range got {
		if i < 3 && m.Score >= fits && m.Score > got[0].Score*.55 {
			best = append(best, m)
		}
	}
	answer := struct {
		Tools []Match // that fit
		Maybe []Match // the closest, when none fits
		Notes []Found
	}{Tools: best, Maybe: []Match{}, Notes: []Found{}}
	if len(best) == 0 {
		for i, m := range got {
			if i < 3 && m.Score > .12 {
				answer.Maybe = append(answer.Maybe, m)
			}
		}
		answer.Tools = []Match{}
	}
	if v, _ := s.current(); v != nil {
		v.Refresh()
		answer.Notes = v.FindFor(said, s.catalog.Same, 8)
	}
	send(w, 200, answer)
}

func (s *server) page(w http.ResponseWriter, r *http.Request) {
	id, most := r.URL.Query().Get("id"), 10*time.Minute
	if makers[id].id == "" {
		send(w, 404, "There is no such page.")
		return
	}
	if r.URL.Query().Get("new") == "1" {
		most = 0
	}
	send(w, 200, s.app.page(id, most))
}

func (s *server) servePage(w http.ResponseWriter, r *http.Request) {
	m := makers[r.PathValue("id")]
	w.Header().Set("Content-Security-Policy", pagePolicy)
	if m.id == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(s.store.path("pages"), m.file))
}
