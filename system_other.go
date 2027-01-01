//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

// The app is made for Windows. This part lets it be tested on other systems.

func findPlaces() Places {
	home, _ := os.UserHomeDir()
	return Places{home, filepath.Join(home, "Documents"), filepath.Join(home, "Downloads")}
}

func findPython() string {
	p, _ := exec.LookPath("python3")
	return p
}

func obsidianVaults() []string { return nil }

func openFile(p string) error { return exec.Command("xdg-open", p).Start() }

func launch(program string, args []string, folder string) error {
	_, err := startProgram(program, args, folder)
	return err
}

func showWindow(address string) error { return openFile(address) }

func message(string) {}

func hide(*exec.Cmd) {}
