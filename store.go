package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// This is the only file with code that writes. It writes in one folder of its
// own, which may not be in the vault, nor have the vault in it.

// Pick is a sentence that was typed, and the tool that was opened with it.
type Pick struct{ Said, Tool string }

type Settings struct {
	Vault  string            `json:"vault"`
	Lang   string            `json:"lang"`   // en, vi, or empty for the language of Windows
	Opened time.Time         `json:"opened"` // when the app was last opened
	Picks  []Pick            `json:"picks"`
	Hidden map[string]string `json:"hidden"` // hints that were put away, and on which day
}

type Store struct {
	folder string

	mu       sync.Mutex
	settings Settings
	problem  string // why the settings could not be read
}

const mostPicks = 300

var errInside = errors.New("The folder of this app and the folder with the notes may not be inside each other. Move the app out of the notes.")

func openStore(folder string) *Store {
	s := &Store{folder: folder}
	if b, err := os.ReadFile(s.path("settings.json")); err == nil {
		if json.Unmarshal(b, &s.settings) != nil {
			// The damaged file stays beside the new one, in case something in it matters.
			os.Rename(s.path("settings.json"), s.path("settings damaged.json"))
			s.settings, s.problem = Settings{}, "damaged"
		}
	}
	return s
}

func (s *Store) path(name string) string { return filepath.Join(s.folder, name) }

func (s *Store) get() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.settings
	c.Picks = append([]Pick{}, c.Picks...)
	c.Hidden = map[string]string{}
	for k, v := range s.settings.Hidden {
		c.Hidden[k] = v
	}
	return c
}

// change saves the settings with one change.
func (s *Store) change(do func(*Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.settings.Hidden == nil {
		s.settings.Hidden = map[string]string{}
	}
	do(&s.settings)
	if extra := len(s.settings.Picks) - mostPicks; extra > 0 {
		s.settings.Picks = append([]Pick{}, s.settings.Picks[extra:]...)
	}
	b, err := json.MarshalIndent(s.settings, "", "  ")
	if err != nil {
		return err
	}
	return s.write("settings.json", b)
}

// write never leaves half a file: it writes beside the old one and swaps.
func (s *Store) write(name string, b []byte) error {
	if v := s.settings.Vault; v != "" && (within(s.folder, v) || within(v, s.folder)) {
		return errInside
	}
	if err := os.MkdirAll(s.folder, 0o755); err != nil {
		return err
	}
	temp := s.path(name + ".new")
	if err := os.WriteFile(temp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(temp, s.path(name))
}

// pages makes the folder for the pages that other tools write for the app.
func (s *Store) pages() (string, error) {
	p := s.path("pages")
	return p, os.MkdirAll(p, 0o755)
}

func (s *Store) running(address string) error { return s.write("running.json", []byte(address)) }

func (s *Store) lastAddress() string {
	b, _ := os.ReadFile(s.path("running.json"))
	return strings.TrimSpace(string(b))
}

// starter is the small program that opens a Python tool without a black window.
func (s *Store) starter() (string, error) {
	if b, err := os.ReadFile(s.path("start.pyw")); err == nil && string(b) == string(startPyw) {
		return s.path("start.pyw"), nil
	}
	return s.path("start.pyw"), s.write("start.pyw", startPyw)
}

// mine reads the tools that the user added. One bad entry does not hide the others.
func (s *Store) mine() (tools []*Tool, problem string) {
	list, err := s.mineList()
	if err != nil {
		return nil, err.Error()
	}
	seen := map[string]bool{}
	for _, m := range list {
		t, err := m.tool()
		if err != nil {
			problem = "my-tools.json, " + m.Name + ": " + err.Error()
			continue
		}
		if !seen[t.ID] {
			seen[t.ID] = true
			tools = append(tools, t)
		}
	}
	return tools, problem
}

func (s *Store) mineList() ([]Mine, error) {
	b, err := os.ReadFile(s.path("my-tools.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	var list []Mine
	if err == nil {
		err = json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &list)
	}
	if err != nil {
		return nil, errors.New("my-tools.json could not be read: " + err.Error())
	}
	return list, nil
}

// addMine writes one tool into my-tools.json; the same name again replaces it.
func (s *Store) addMine(m Mine) error {
	if _, err := m.tool(); err != nil {
		return err
	}
	m.Open = cleanPath(m.Open)
	return s.changeMine(m.Name, &m)
}

func (s *Store) removeMine(name string) error { return s.changeMine(name, nil) }

func (s *Store) changeMine(name string, put *Mine) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list, err := s.mineList()
	if err != nil {
		return err // never write over a file that could not be read
	}
	next := []Mine{}
	for _, old := range list {
		if lowerCase(strings.TrimSpace(old.Name)) != lowerCase(strings.TrimSpace(name)) {
			next = append(next, old)
		} else if put != nil {
			next, put = append(next, *put), nil
		}
	}
	if put != nil {
		next = append(next, *put)
	}
	b, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return err
	}
	return s.write("my-tools.json", b)
}

// within says whether p is the folder or lies in it, also through links.
func within(p, folder string) bool {
	p, folder = whole(p), whole(folder)
	rel, err := filepath.Rel(folder, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// whole follows links as far as the path exists. Windows does not mind upper and lower case.
func whole(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	rest := ""
	for at := p; ; at = filepath.Dir(at) {
		if real, err := filepath.EvalSymlinks(at); err == nil {
			p = filepath.Join(real, rest)
			break
		}
		if filepath.Dir(at) == at {
			break
		}
		rest = filepath.Join(filepath.Base(at), rest)
	}
	if filepath.Separator == '\\' {
		p = strings.ToLower(p)
	}
	return p
}

// dataFolder is beside the program, or in the user's own data if nothing can be written there.
func dataFolder(own string) string {
	p := filepath.Join(own, "data")
	if os.MkdirAll(p, 0o755) == nil {
		try := filepath.Join(p, "try.new")
		if os.WriteFile(try, nil, 0o644) == nil {
			os.Remove(try)
			return p
		}
	}
	if base, err := os.UserCacheDir(); err == nil {
		return filepath.Join(base, "Brain app")
	}
	return p
}
