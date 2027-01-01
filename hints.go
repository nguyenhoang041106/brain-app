package main

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Hint is something that the app noticed on the laptop, with the tool that helps.
type Hint struct {
	Key  string // the same again tomorrow, so that it can be put away
	Kind string // away, plan, export, money, facts, broken
	Tool string
	Name string // such as the title of a plan
	Days int
	N    int
}

const day = 24 * time.Hour

// hints looks at a few files, and only says what it has seen.
func (a *app) hints(now time.Time) []Hint {
	s := a.store.get()
	out := []Hint{}
	add := func(h Hint) {
		if s.Hidden[h.Key] == "" && len(out) < 3 && (h.Tool == "" || a.kit.state(a.tool(h.Tool), a.python()) == stateReady) {
			out = append(out, h)
		}
	}
	var money, plan, export os.FileInfo
	var planTitle string
	var planNotes int
	list, _ := os.ReadDir(a.places.Downloads)
	for _, e := range list {
		ext := lowerCase(path.Ext(e.Name()))
		if e.IsDir() || ext != ".json" && ext != ".zip" {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		file, fresh := filepath.Join(a.places.Downloads, e.Name()), now.Sub(info.ModTime()) < 7*day
		newer := func(old os.FileInfo) bool { return old == nil || info.ModTime().After(old.ModTime()) }
		switch {
		case ext == ".json" && strings.HasPrefix(lowerCase(e.Name()), "money-summary"):
			if newer(money) {
				money = info
			}
		case ext == ".json" && fresh && info.Size() < 20<<20 && newer(plan):
			if title, n, ok := readPlan(file); ok {
				plan, planTitle, planNotes = info, title, n
			}
		case ext == ".zip" && fresh && newer(export) && isExport(file):
			export = info
		}
	}
	if plan != nil {
		add(Hint{Key: "plan " + plan.Name() + plan.ModTime().Format(" 2006-01-02 15:04"), Kind: "plan", Tool: "guard", Name: planTitle, N: planNotes})
	}
	if export != nil {
		add(Hint{Key: "export " + export.Name(), Kind: "export", Tool: "importer", Name: export.Name()})
	}
	if money != nil {
		if d := int(now.Sub(money.ModTime()) / day); d > 35 {
			add(Hint{Key: "money " + money.ModTime().Format(time.DateOnly), Kind: "money", Tool: "money", Days: d})
		}
	}
	if info, err := os.Stat(a.store.path("pages/freshness.json")); err != nil {
		add(Hint{Key: "facts never", Kind: "facts", Tool: "freshness", Days: -1})
	} else if d := int(now.Sub(info.ModTime()) / day); d > 30 {
		add(Hint{Key: "facts " + info.ModTime().Format(time.DateOnly), Kind: "facts", Tool: "freshness", Days: d})
	}
	return out
}

func readPlan(file string) (title string, notes int, ok bool) {
	b, err := os.ReadFile(file)
	var p struct {
		Format, Title string
		Notes         []json.RawMessage
	}
	if err != nil || json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &p) != nil || p.Format != "edit-plan" {
		return "", 0, false
	}
	return p.Title, len(p.Notes), true
}

// isExport looks at the names in a ZIP, not at what is in the files.
func isExport(file string) bool {
	z, err := zip.OpenReader(file)
	if err != nil {
		return false
	}
	defer z.Close()
	for _, f := range z.File {
		n := lowerCase(f.Name)
		if path.Base(n) == "conversations.json" || strings.Contains(n, "messages/inbox/") {
			return true
		}
	}
	return false
}
