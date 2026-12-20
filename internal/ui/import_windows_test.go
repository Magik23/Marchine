//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/magik23/marchine/internal/config"
)

func TestWindowsSteamCommonImportAndSave(t *testing.T) {
	root := t.TempDir()
	steamFixture(t, root, "123", "Installed Game", 4)
	rows, skipped, err := discoverImportCandidates(filepath.Join(root, "steamapps", "common"), nil)
	if err != nil || skipped != 0 || len(rows) != 1 || !rows[0].selected || rows[0].game.Command != "steam://rungameid/123" {
		t.Fatalf("%+v %d %v", rows, skipped, err)
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.importCandidates = rows
	m.commitGameImport()
	loaded, err := config.Load(path)
	if err != nil || len(loaded.Games) != 1 || loaded.Games[0].ID == "" || loaded.Games[0].Command != rows[0].game.Command {
		t.Fatalf("%+v %v", loaded, err)
	}
}

func TestWindowsShortcutsAndRecursiveImport(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Nested")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	fixtures := map[string][]byte{
		"Game.exe":     []byte("fixture"),
		"Game.url":     []byte("[InternetShortcut]\r\nURL=steam://rungameid/123\r\n"),
		"Site.url":     []byte("[InternetShortcut]\nURL=https://example.org\n"),
		"Shortcut.lnk": append([]byte{0x4c, 0, 0, 0, 1, 0x14, 2, 0, 0, 0, 0, 0, 0xc0, 0, 0, 0, 0, 0, 0, 0x46}, make([]byte, 56)...),
	}
	for name, data := range fixtures {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	rows, _, err := discoverImportCandidates(filepath.Join(root, "**"), nil)
	if err != nil || len(rows) != 3 {
		t.Fatalf("%+v %v", rows, err)
	}
	for _, row := range rows {
		if row.selected {
			t.Fatal("recursive scan must require selection")
		}
	}
	rows, _, err = discoverImportCandidates(filepath.Join(dir, "Game.url"), []config.GameConfig{{Command: "steam://rungameid/123"}})
	if err != nil || len(rows) != 1 || !rows[0].duplicate {
		t.Fatalf("%+v %v", rows, err)
	}
	if !platformLaunchHandoff(filepath.Join(dir, "Shortcut.lnk")) || !platformLaunchHandoff("steam://rungameid/123") || platformLaunchHandoff(filepath.Join(dir, "Game.exe")) {
		t.Fatal("handoff classification incorrect")
	}
}
