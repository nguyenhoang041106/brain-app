package main

import (
	_ "embed"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const version = "1.0.0"

//go:embed start.pyw
var startPyw []byte

// Places are the folders of the person who uses this laptop.
type Places struct{ Home, Documents, Downloads string }

// app knows the notes, the tools on this laptop and its own folder.
type app struct {
	store  *Store
	places Places
	kit    Kit
	away   int // days since the app was last opened, -1 the first time

	mu     sync.Mutex
	vault  *Vault
	folder string

	catalog Catalog
	pages   pageMaker

	findPython func() string
	once       sync.Once
	pythonw    string

	// These open things on the laptop. Tests put their own in their place.
	openFile func(path string) error
	launch   func(program string, args []string, folder string) error
}

func newApp(store *Store, places Places, kit Kit) *app {
	a := &app{store: store, places: places, kit: kit, away: -1, catalog: loadCatalog(),
		pages: pageMaker{said: map[string]string{}}, findPython: findPython, openFile: openFile, launch: launch}
	return a
}

// arrive notes that the app was opened, and for how long it was not.
func (a *app) arrive(now time.Time) {
	if last := a.store.get().Opened; !last.IsZero() {
		a.away = max(0, int(now.Sub(last)/day))
	}
	a.store.change(func(s *Settings) { s.Opened = now })
}

// python is looked for once, when it is first needed.
func (a *app) python() string {
	a.once.Do(func() { a.pythonw = a.findPython() })
	return a.pythonw
}

func (a *app) current() (*Vault, string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.vault, a.folder
}

func (a *app) vaultFolder() string {
	_, f := a.current()
	return f
}

// open opens a folder with notes. A path may have the quotes that Windows puts around it.
func (a *app) open(path string) error {
	path = cleanPath(path)
	if path != "" {
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
	}
	v, err := OpenVault(path)
	if err != nil {
		return err
	}
	if within(a.store.folder, path) || within(path, a.store.folder) {
		return errInside
	}
	a.mu.Lock()
	a.vault, a.folder = v, path
	a.mu.Unlock()
	return nil
}

// begin opens the folder of last time, or the one that the installer knows.
func (a *app) begin() {
	for _, p := range []string{a.store.get().Vault, a.kit.vault()} {
		if p != "" && a.open(p) == nil {
			return
		}
	}
}

// tools are the ones of the app and then the user's own.
func (a *app) tools() ([]*Tool, string) {
	mine, problem := a.store.mine()
	return append(append([]*Tool{}, a.catalog.Tools...), mine...), problem
}

func (a *app) tool(id string) *Tool {
	all, _ := a.tools()
	for _, t := range all {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// learn keeps which tool was opened after a sentence, so that the same words find it next time.
func (a *app) learn(said, tool string) {
	said = strings.Join(strings.Fields(said), " ")
	if said == "" || len(said) > 300 || len(wordsOf(said)) == 0 {
		return
	}
	a.store.change(func(s *Settings) {
		next := []Pick{}
		for _, p := range s.Picks {
			if lowerCase(p.Said) != lowerCase(said) {
				next = append(next, p)
			}
		}
		s.Picks = append(next, Pick{said, tool})
	})
}

var (
	errGone   = errors.New("This tool is not on this laptop yet.")
	errPython = errors.New("This tool needs Thonny, and it was not found on this laptop.")
)

// start opens a tool in a window of its own.
func (a *app) start(t *Tool) error {
	switch a.kit.state(t, a.python()) {
	case stateMissing:
		return errGone
	case statePython:
		return errPython
	}
	if t.Kind == "installer" {
		return a.launch(a.kit.installer(), nil, filepath.Dir(a.kit.installer()))
	}
	if t.Kind == "open" {
		return a.openFile(t.Open)
	}
	file := a.kit.file(t)
	switch {
	case file == "":
		return errGone
	case t.Python:
		starter, err := a.store.starter()
		if err != nil {
			return err
		}
		return a.launch(a.python(), []string{"-B", starter, file}, filepath.Dir(file))
	case strings.EqualFold(filepath.Ext(file), ".exe"):
		return a.launch(file, nil, filepath.Dir(file))
	}
	return a.openFile(file)
}

// obsidian opens a note in Obsidian. The path comes from the list of notes.
func (a *app) obsidian(path string) error {
	v, folder := a.current()
	if v == nil {
		return errors.New("No folder is open yet.")
	}
	if _, ok := v.Note(path); !ok {
		return errors.New("This note is not in the folder any more.")
	}
	full := filepath.Join(folder, filepath.FromSlash(path))
	return a.openFile("obsidian://open?path=" + strings.ReplaceAll(url.QueryEscape(full), "+", "%20"))
}

// startProgram runs a program that goes on by itself.
func startProgram(program string, args []string, folder string) (*exec.Cmd, error) {
	c := exec.Command(program, args...)
	c.Dir = folder
	c.Env = append(os.Environ(), "PYTHONDONTWRITEBYTECODE=1")
	if err := c.Start(); err != nil {
		return nil, err
	}
	go c.Wait()
	return c, nil
}
