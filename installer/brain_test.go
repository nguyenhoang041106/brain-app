package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// An older installer has put some tools there; this one adds the app.
func TestUndoTakesTheBrainAppButNotWhatItLearned(t *testing.T) {
	a, vault := ready(t)
	install(t, a, vault, "centre", "parts")
	if there(a.places.Desktop, "Brain app.lnk") || strings.Contains(read(t, a.tools, "START HERE.html"), "Brain app") {
		t.Error("the app is named before it is there")
	}
	a.state.Version = "1.0.0"
	install(t, a, vault, "brain")
	for _, name := range []string{"Programs/Brain app/Brain app.exe", "Programs/Brain app/Guide.html", "Brain app.lnk", "Programs/Command centre/command_centre.py"} {
		if !there(a.tools, name) {
			t.Errorf("%q is missing", name)
		}
	}
	if !there(a.places.Desktop, "Brain app.lnk") || !there(a.places.Desktop, "Second Brain tools.lnk") {
		t.Error("a shortcut on the desktop is missing")
	}
	if !strings.Contains(read(t, a.tools, "START HERE.html"), "Open the Brain app.") || !strings.Contains(read(t, a.tools, "Note for Claude.md"), "Brain app") {
		t.Error("the texts do not name the app")
	}
	if r := install(t, a, vault, "brain"); !r.Already {
		t.Error("the second time something was done again")
	}
	data := "Programs/Brain app/data/"
	for _, name := range []string{"pages/Command centre.html", "pages/freshness.json", "running.json", "start.pyw", "settings.json"} {
		put(t, a.tools, data+name, "made by the app")
	}
	r := undo(t, a, false)
	if !slices.Contains(r.Kept, filepath.Join(a.tools, filepath.FromSlash(data[:len(data)-1]))) {
		t.Errorf("what it learned is not named: %q", r.Kept)
	}
	if !there(a.tools, data+"settings.json") || there(a.tools, data+"pages") || there(a.tools, data+"running.json") || there(a.tools, "Programs/Brain app/Brain app.exe") || there(a.places.Desktop, "Brain app.lnk") {
		t.Errorf("after the undo: %q", left(t, a, vault))
	}
}
