package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// Text holds the same words in English and Vietnamese.
type Text map[string]string

// Tool is one thing that the app can show or open. tools.json holds the tools
// that came with the app. my-tools.json, in the folder with the app's own
// data, holds what its user added.
type Tool struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Group  string   `json:"group"`
	Kind   string   `json:"kind"`             // inside, launch, say, installer or open
	Go     string   `json:"go,omitempty"`     // where in this window
	File   string   `json:"file,omitempty"`   // what starts it, in Programs/<name>
	Open   string   `json:"open,omitempty"`   // a file, a folder or an address
	Python bool     `json:"python,omitempty"` // needs Python
	Own    bool     `json:"own,omitempty"`    // part of this app, so always there
	Want   Text     `json:"want"`
	Does   Text     `json:"does"`
	Button Text     `json:"button,omitempty"`
	First  Text     `json:"first,omitempty"`
	Say    Text     `json:"say,omitempty"`  // words to copy into a Claude chat
	More   Text     `json:"more,omitempty"` // other words to copy
	Find   []string `json:"find"`
	Mine   bool     `json:"mine,omitempty"`
}

type Group struct {
	ID string `json:"id"`
	EN string `json:"en"`
	VI string `json:"vi"`
}

type Catalog struct {
	Groups []Group    `json:"groups"`
	Tools  []*Tool    `json:"tools"`
	Same   [][]string `json:"same"`
}

//go:embed tools.json
var builtIn []byte

func loadCatalog() Catalog {
	var c Catalog
	if err := json.Unmarshal(builtIn, &c); err != nil {
		panic(err) // a test reads this file before every build
	}
	return c
}

// Mine is a tool as its user writes it down: one language is enough.
type Mine struct {
	Name  string   `json:"name"`
	Does  string   `json:"does"`
	Words []string `json:"words"`
	Open  string   `json:"open,omitempty"`
	Say   string   `json:"say,omitempty"`
}

// tool checks one entry and turns it into a Tool.
func (m Mine) tool() (*Tool, error) {
	m.Name, m.Does, m.Open, m.Say = strings.TrimSpace(m.Name), strings.TrimSpace(m.Does), cleanPath(m.Open), strings.TrimSpace(m.Say)
	if m.Name == "" || m.Does == "" {
		return nil, errors.New("a tool needs a name and one line on what it does")
	}
	if (m.Open == "") == (m.Say == "") {
		return nil, errors.New("a tool needs either something to open or words to copy, and not both")
	}
	if len(m.Name) > 200 || len(m.Does) > 1000 || len(m.Say) > 8000 || len(m.Words) > 200 {
		return nil, errors.New("one of these texts is too long")
	}
	both := func(s string) Text { return Text{"en": s, "vi": s} }
	t := &Tool{ID: "mine:" + lowerCase(m.Name), Name: m.Name, Group: "mine", Want: both(m.Name), Does: both(m.Does), Mine: true,
		Find: append([]string{m.Does}, m.Words...), Kind: "open", Open: m.Open}
	if m.Say != "" {
		t.Kind, t.Say = "say", both(m.Say)
	} else if !isAddress(m.Open) && !filepath.IsAbs(m.Open) {
		return nil, errors.New("write the whole path of the file, or an address that begins with https:// or obsidian://")
	}
	return t, nil
}

func isAddress(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http" || u.Scheme == "obsidian") && (u.Host != "")
}

// cleanPath takes off the quotes that Windows puts around a copied path.
func cleanPath(p string) string {
	return strings.TrimSpace(strings.Trim(strings.TrimSpace(p), `"`))
}

// States of a tool on this laptop.
const (
	stateReady   = "ready"
	stateMissing = "missing" // not on this laptop
	statePython  = "python"  // there, but no Python to run it
)

// Kit is the folder that the installer makes, with Programs and Installer in it.
type Kit struct{ Folder string }

const installerProgram = "Second Brain installer.exe"

func (k Kit) path(parts ...string) string {
	return filepath.Join(append([]string{k.Folder}, parts...)...)
}

func (k Kit) installer() string {
	if k.Folder != "" {
		if p := k.path("Installer", installerProgram); isFile(p) {
			return p
		}
	}
	return ""
}

// file is what starts the tool, or "" if it is not there.
func (k Kit) file(t *Tool) string {
	if k.Folder == "" || t.File == "" {
		return ""
	}
	if p := k.path("Programs", t.Name, t.File); isFile(p) {
		return p
	}
	return ""
}

func (k Kit) state(t *Tool, python string) string {
	switch {
	case t.Own, t.Mine && (t.Kind == "say" || isAddress(t.Open)):
		return stateReady
	case t.Mine:
		if _, err := os.Stat(t.Open); err != nil {
			return stateMissing
		}
		return stateReady
	case t.Kind == "installer":
		if k.installer() == "" {
			return stateMissing
		}
		return stateReady
	case t.Kind == "say":
		if k.Folder != "" && isFolder(k.path("Programs", t.Name)) {
			return stateReady
		}
		return stateMissing
	case k.file(t) == "":
		return stateMissing
	case t.Python && python == "":
		return statePython
	}
	return stateReady
}

func isFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular()
}

func isFolder(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

// findKit looks where the installer puts things: around this program, then in
// Documents and the home folder.
func findKit(own string, places Places) Kit {
	var try []string
	if own != "" {
		try = append(try, filepath.Dir(filepath.Dir(own)), own) // <kit>/Programs/Brain app
	}
	for _, base := range []string{places.Documents, places.Home} {
		if base == "" {
			continue
		}
		for _, n := range []string{"", " 2", " 3", " 4", " 5", " 6", " 7", " 8", " 9"} {
			try = append(try, filepath.Join(base, "Second Brain tools"+n))
		}
	}
	for _, p := range try {
		if isFile(filepath.Join(p, "Installer", "state.json")) || isFolder(filepath.Join(p, "Programs")) && filepath.Base(p) != "Programs" && hasTool(p) {
			return Kit{p}
		}
	}
	return Kit{}
}

func hasTool(kit string) bool {
	for _, t := range loadCatalog().Tools {
		if (Kit{kit}).file(t) != "" {
			return true
		}
	}
	return false
}

// vault is the folder that the installer was told about.
func (k Kit) vault() string {
	if k.Folder == "" {
		return ""
	}
	b, err := os.ReadFile(k.path("Installer", "state.json"))
	var s struct{ Vault string }
	if err != nil || json.Unmarshal(b, &s) != nil {
		return ""
	}
	return s.Vault
}
