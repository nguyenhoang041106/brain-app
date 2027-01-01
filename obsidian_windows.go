package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// obsidianVaults are the folders that Obsidian has open or had open.
func obsidianVaults() (out []string) {
	b, err := os.ReadFile(filepath.Join(os.Getenv("APPDATA"), "obsidian", "obsidian.json"))
	var s struct {
		Vaults map[string]struct{ Path string }
	}
	if err != nil || json.Unmarshal(b, &s) != nil {
		return nil
	}
	for _, v := range s.Vaults {
		out = append(out, v.Path)
	}
	return out
}
