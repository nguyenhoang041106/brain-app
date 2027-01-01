package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Two tools write a page from the notes: the command centre and fact
// freshness. The app runs them without a window, lets them write into its own
// folder, and shows the page.

type Page struct {
	ID      string
	File    string    // its name in the folder pages, "" when there is none yet
	Made    time.Time // when the file was written
	Problem string    // what the tool said when it did not work
	State   string    // the state of the tool
}

type maker struct {
	id, file string
	args     func(a *app, out string) []string
}

var makers = map[string]maker{
	"centre": {"centre", "Command centre.html", func(a *app, out string) []string {
		args := []string{"--vault", a.vaultFolder(), "--output", out, "--no-open"}
		own := a.kit.path("Programs", "Command centre", "settings.txt")
		if isFile(own) {
			args = append(args, "--settings", own) // folders to skip stay skipped
		}
		if f := filepath.Join(out, "freshness.json"); isFile(f) {
			args = append(args, "--freshness", f)
		}
		return args
	}},
	"freshness": {"freshness", "Freshness report.html", func(a *app, out string) []string {
		return []string{a.vaultFolder(), "--out", out, "--no-open"}
	}},
}

type pageMaker struct {
	mu   sync.Mutex // one tool at a time
	said map[string]string
}

// page returns the page as it is now, or makes a new one if it is older than most.
func (a *app) page(id string, most time.Duration) Page {
	m := makers[id]
	p := Page{ID: id}
	t := a.tool(id)
	p.State = a.kit.state(t, a.python())
	out, err := a.store.pages()
	if err != nil {
		p.Problem = err.Error()
		return p
	}
	file := filepath.Join(out, m.file)
	a.pages.mu.Lock()
	defer a.pages.mu.Unlock()
	look := func() {
		if info, err := os.Stat(file); err == nil {
			p.File, p.Made = m.file, info.ModTime()
		}
	}
	look()
	if p.State != stateReady || a.vaultFolder() == "" {
		return p
	}
	now := time.Now()
	if p.File != "" && now.Sub(p.Made) < most && now.Format(time.DateOnly) == p.Made.Format(time.DateOnly) && a.madeFor(id) == a.vaultFolder() {
		return p
	}
	before := p.Made
	p.Problem = a.run(a.kit.file(t), m.args(a, out))
	look()
	if p.Problem == "" && (p.File == "" || p.Made.Equal(before) && now.Sub(before) > time.Minute) {
		p.Problem = "The tool wrote no page."
	}
	if p.Problem == "" {
		a.pages.said[id] = a.vaultFolder()
	}
	return p
}

// madeFor is the vault that the page was made from since the app started.
func (a *app) madeFor(id string) string { return a.pages.said[id] }

// run starts a Python tool and waits for it. It returns what the tool said if that did not work.
func (a *app) run(script string, args []string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	c := exec.CommandContext(ctx, a.python(), append([]string{"-B", script}, args...)...)
	c.Dir = filepath.Dir(script)
	c.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8", "PYTHONUTF8=1", "PYTHONDONTWRITEBYTECODE=1")
	hide(c)
	said, err := c.CombinedOutput()
	if err == nil {
		return ""
	}
	if ctx.Err() != nil {
		return "The tool took longer than two minutes and was stopped."
	}
	lines := strings.Split(strings.TrimSpace(string(said)), "\n")
	return strings.TrimSpace(strings.Join(lines[max(0, len(lines)-4):], "\n") + "\n" + err.Error())
}
