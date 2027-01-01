// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
)

func addGamesExecutable(t *testing.T, dir, name string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("fixture, never execute"), 0755); err != nil {
		t.Fatal(err)
	}
	return path
}

func applyAddGamesPath(m *Model, path string) {
	m.openGameImport()
	keyboardSend(m, specialKey(tea.KeyEnter))
	keyboardSend(m, textKey(path))
	keyboardSend(m, specialKey(tea.KeyEnter))
}

func TestAddGamesExactFileEditorSaveAndDuplicate(t *testing.T) {
	m := accessibilityModel(t)
	exe := addGamesExecutable(t, t.TempDir(), "My Game")
	quoted := "\"" + exe + "\""
	applyAddGamesPath(&m, quoted)
	if m.screen != screenGameEditor || m.gameImportOrigin == nil || m.gameEditing || m.virtualSearch ||
		m.gameDraft.Name != "My Game" || m.gameDraft.Command != exe || m.gameDraft.WorkingDir != filepath.Dir(exe) {
		t.Fatalf("exact file did not prefill editor: %+v; status=%s", m.gameDraft, m.status)
	}
	if _, err := os.Stat(m.configPath); !os.IsNotExist(err) {
		t.Fatal("discovery saved configuration")
	}
	keyboardSend(&m, specialKey(tea.KeyEscape))
	if m.screen != screenGameImportPath || m.importPattern != quoted || m.importEditing || m.importCustomSelected || m.gameImportOrigin != nil {
		t.Fatal("cancel did not restore accepted path")
	}
	keyboardSend(&m, specialKey(tea.KeyEnter))
	keyboardSend(&m, specialKey(tea.KeyEnter))
	keyboardSend(&m, ctrlKey('s'))
	if m.screen != screenSetup || len(m.cfg.Games) != 1 || m.cfg.Games[0].ID == "" {
		t.Fatal("one editor save did not add game: " + m.status)
	}
	id := m.cfg.Games[0].ID
	m.cfg.Playlists = []config.PlaylistConfig{{Name: "Favorites", Items: []config.PlaylistItem{{ID: "game:" + id, Name: "My Game"}}}}
	if err := config.SaveChecked(m.configPath, &m.cfg); err != nil {
		t.Fatal(err)
	}

	applyAddGamesPath(&m, exe)
	if m.screen != screenGameEditor || !strings.Contains(m.status, "ALREADY ADDED") {
		t.Fatal("duplicate direct path not identified: " + m.status)
	}
	m.gameDraft.Name = "Another Name"
	keyboardSend(&m, ctrlKey('s'))
	if len(m.cfg.Games) != 1 || m.screen != screenGameEditor || !strings.Contains(m.status, "ALREADY ADDED") {
		t.Fatal("name-only duplicate was saved")
	}
	keyboardSend(&m, specialKey(tea.KeyDown))
	keyboardSend(&m, specialKey(tea.KeyDown))
	keyboardSend(&m, specialKey(tea.KeyEnter))
	keyboardSend(&m, textKey(`--rom "Other Game.zip"`))
	keyboardSend(&m, specialKey(tea.KeyEnter))
	keyboardSend(&m, ctrlKey('s'))
	loaded, err := config.Load(m.configPath)
	if err != nil || len(loaded.Games) != 2 || loaded.Games[0].ID != id || loaded.Games[1].ID == id ||
		!reflect.DeepEqual(loaded.Games[1].Args, []string{"--rom", "Other Game.zip"}) ||
		!reflect.DeepEqual(loaded.Playlists, m.cfg.Playlists) {
		t.Fatalf("distinct launch args or stable identity lost: %+v %v", loaded, err)
	}
	// Existing editor still preserves identity, even when changing launch details.
	m.openGamePicker(setupFieldEditGame)
	m.openGameEditor(0)
	m.gameDraft.Name = "Renamed"
	m.saveConfiguredGame()
	loaded, err = config.Load(m.configPath)
	if err != nil || loaded.Games[0].ID != id || loaded.Games[0].Name != "Renamed" ||
		loaded.Playlists[0].Items[0].ID != "game:"+id {
		t.Fatalf("existing edit changed playlist identity: %+v %v", loaded, err)
	}
}

func TestAddGamesScanIntentNotResultCount(t *testing.T) {
	dir := t.TempDir()
	exe := addGamesExecutable(t, dir, "One")
	for _, tc := range []struct {
		name, path string
		selected   bool
	}{
		{"directory", dir, true},
		{"glob", filepath.Join(dir, "On*"), true},
		{"recursive", filepath.Join(dir, "**"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := accessibilityModel(t)
			applyAddGamesPath(&m, tc.path)
			if m.screen != screenGameImportPreview || len(m.importCandidates) != 1 || m.importCandidates[0].direct ||
				m.importCandidates[0].game.Command != exe || m.importCandidates[0].selected != tc.selected {
				t.Fatalf("scan bypassed preview or changed defaults: %+v %s", m.importCandidates, m.status)
			}
			keyboardSend(&m, specialKey(tea.KeyEscape))
			if m.screen != screenGameImportPath || m.importPattern != tc.path {
				t.Fatal("preview cancel lost path")
			}
			if _, err := os.Stat(m.configPath); !os.IsNotExist(err) {
				t.Fatal("preview cancel wrote to config")
			}
		})
	}
	addGamesExecutable(t, dir, "Two")
	m := accessibilityModel(t)
	applyAddGamesPath(&m, dir)
	if m.screen != screenGameImportPreview || m.importSelectedCount() != 2 {
		t.Fatal("multi-match preview unavailable")
	}
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.importConfirm || len(m.cfg.Games) != 0 {
		t.Fatal("batch saved without deliberate confirmation")
	}
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.screen != screenSetup || len(m.cfg.Games) != 2 {
		t.Fatal("batch save failed: " + m.status)
	}
}

func TestAddGamesInvalidInputNeverBecomesCustom(t *testing.T) {
	dir := t.TempDir()
	unsupported := filepath.Join(dir, "not-a-game.txt")
	if err := os.WriteFile(unsupported, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(dir, "missing.exe"), filepath.Join(dir, "["), filepath.Join(dir, "no-match*"),
		unsupported, t.TempDir(), filepath.Join(dir, "missing", "**"),
	} {
		m := accessibilityModel(t)
		applyAddGamesPath(&m, path)
		if m.screen != screenGameImportPath || m.importEditing || m.importCustomSelected || m.importPattern != path ||
			!strings.HasPrefix(m.status, "IMPORT") || len(m.cfg.Games) != 0 {
			t.Fatalf("failed path %q became a game: %s", path, m.status)
		}
		controllerSend(&m, gamepad.ActionDown)
		controllerSend(&m, gamepad.ActionConfirm)
		if m.screen != screenGameEditor || m.gameDraft.Command != "" || m.gameImportOrigin != nil {
			t.Fatal("explicit custom route inherited invalid path")
		}
		controllerSend(&m, gamepad.ActionBack)
		if m.importPattern != path || m.screen != screenGameImportPath || !m.importCustomSelected {
			t.Fatal("custom cancel lost parent")
		}
	}
}

func TestAddGamesControllerExactPathSingleApply(t *testing.T) {
	m := accessibilityModel(t)
	exe := addGamesExecutable(t, t.TempDir(), "Controller Game")
	m.openGameImport()
	controllerSend(&m, gamepad.ActionConfirm)
	if !m.virtualSearch {
		t.Fatal("A did not open path keyboard")
	}
	vkType(t, &m, exe)
	controllerSend(&m, gamepad.ActionMenu)
	if m.screen != screenGameEditor || m.virtualSearch || m.gameEditing || m.gameDraft.Command != exe ||
		len(m.cfg.Games) != 0 {
		t.Fatalf("VK apply did not open unsaved editor: %s", m.status)
	}
	controllerSend(&m, gamepad.ActionMenu)
	if m.screen != screenSetup || len(m.cfg.Games) != 1 {
		t.Fatal("controller editor save failed: " + m.status)
	}
}

func TestAddGamesControllerBatchSingleApply(t *testing.T) {
	m := accessibilityModel(t)
	dir := t.TempDir()
	addGamesExecutable(t, dir, "One")
	m.openGameImport()
	controllerSend(&m, gamepad.ActionConfirm)
	vkType(t, &m, dir)
	vkPress(t, &m, "APPLY")
	if m.screen != screenGameImportPreview || m.virtualSearch || m.importEditing || m.importSelectedCount() != 1 {
		t.Fatal("VK APPLY did not go directly to preview")
	}
	controllerSend(&m, gamepad.ActionBack)
	if m.screen != screenGameImportPath || m.importPattern != dir {
		t.Fatal("controller Back lost path")
	}
}

func TestAddGamesDirectSaveRevalidatesAndFailureIsAtomic(t *testing.T) {
	m := accessibilityModel(t)
	exe := addGamesExecutable(t, t.TempDir(), "Game")
	applyAddGamesPath(&m, exe)
	if err := os.Remove(exe); err != nil {
		t.Fatal(err)
	}
	keyboardSend(&m, ctrlKey('s'))
	if m.screen != screenGameEditor || len(m.cfg.Games) != 0 || !strings.Contains(m.status, "NO LONGER AVAILABLE") {
		t.Fatal("removed target saved: " + m.status)
	}
	exe = addGamesExecutable(t, t.TempDir(), "Other")
	applyAddGamesPath(&m, exe)
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	m.configPath = filepath.Join(blocked, "config.toml")
	t.Setenv("MARCHINE_TEST_EXPAND", "expanded")
	m.cfg.Arcade.ROMPaths = []string{"$MARCHINE_TEST_EXPAND"}
	m.cfg.Games = []config.GameConfig{{ID: "stable", Name: "Existing", Command: "runner", Args: []string{"$MARCHINE_TEST_EXPAND"}}}
	m.gameDraft.Args = []string{"$MARCHINE_TEST_EXPAND"}
	keyboardSend(&m, ctrlKey('s'))
	if m.screen != screenGameEditor || !strings.HasPrefix(m.status, "GAME SAVE FAILED") ||
		len(m.cfg.Games) != 1 || m.cfg.Games[0].Args[0] != "$MARCHINE_TEST_EXPAND" ||
		m.cfg.Arcade.ROMPaths[0] != "$MARCHINE_TEST_EXPAND" || m.gameDraft.Args[0] != "$MARCHINE_TEST_EXPAND" {
		t.Fatal("failed save mutated config or draft: " + m.status)
	}
	m.demo = true
	keyboardSend(&m, ctrlKey('s'))
	if !strings.Contains(m.status, "DEMO") || len(m.cfg.Games) != 1 {
		t.Fatal("demo editor save was not blocked")
	}
}

func TestAddGamesCustomIntentPreservesPermissiveEditor(t *testing.T) {
	m := accessibilityModel(t)
	m.openGameImport()
	keyboardSend(&m, specialKey(tea.KeyDown))
	keyboardSend(&m, specialKey(tea.KeyEnter))
	keyboardSend(&m, ctrlKey('s'))
	if !strings.Contains(m.status, "NAME IS REQUIRED") {
		t.Fatal("custom missing name accepted")
	}
	m.gameDraft.Name = "Future emulator"
	keyboardSend(&m, ctrlKey('s'))
	if !strings.Contains(m.status, "EXECUTABLE IS REQUIRED") {
		t.Fatal("custom missing command accepted")
	}
	m.gameDraft.Command = "future-runner"
	m.gameDraft.Args = []string{"--game", "ROM with spaces.zip"}
	m.gameDraft.WorkingDir = filepath.Join(t.TempDir(), "future")
	keyboardSend(&m, ctrlKey('s'))
	if m.screen != screenSetup || len(m.cfg.Games) != 1 || m.cfg.Games[0].Command != "future-runner" {
		t.Fatal("explicit future/PATH command was rejected")
	}
	// Preserve previous manual creation behavior, even for an intentionally
	// identical launch identity. Automatic discovery is the deduplicated route.
	m.openGameImport()
	controllerSend(&m, gamepad.ActionDown)
	controllerSend(&m, gamepad.ActionConfirm)
	m.gameDraft = m.cfg.Games[0]
	m.gameDraft.ID = ""
	controllerSend(&m, gamepad.ActionMenu)
	if len(m.cfg.Games) != 2 || m.cfg.Games[0].ID == m.cfg.Games[1].ID {
		t.Fatal("explicit duplicate custom configuration was restricted")
	}
}

func TestAddGamesRetiredBindingAndRemappedNavigation(t *testing.T) {
	m := accessibilityModel(t)
	dir := filepath.Dir(m.configPath)
	override := filepath.Join(dir, "keybindings.toml")
	legacy := "[keyboard]\nmanual_game=[\"ctrl+n\"]\nconfirm=[\"v\"]\n"
	if err := os.WriteFile(override, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := loadPlatformBindings(dir, runtime.GOOS == "windows")
	if err == nil || !strings.Contains(err.Error(), "retired") || r.keyboardAction(bindImportPath, "enter") != "" ||
		r.keyboardAction(bindImportPath, "v") != "confirm" || r.keyboardAction(bindImportText, "ctrl+n") != "" ||
		strings.Contains(r.example(), "manual_game") {
		t.Fatalf("legacy override did not preserve other valid assignments: %v", err)
	}
	if raw, err := os.ReadFile(override); err != nil || string(raw) != legacy {
		t.Fatal("user override modified")
	}
	// A retired assignment cannot mask unrelated invalid overrides.
	if err := os.WriteFile(override, []byte("[keyboard]\nmanual_game=[\"ctrl+n\"]\nconfirm=[\"v\"]\nopen_guide=[\"v\"]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r, err = loadPlatformBindings(dir, runtime.GOOS == "windows")
	if err == nil || !strings.Contains(err.Error(), "conflict") || r.keyboardAction(bindImportPath, "enter") != "confirm" ||
		r.keyboardAction(bindImportPath, "v") != "" {
		t.Fatal("active conflict did not reject entire override")
	}
	if err := os.WriteFile(override, []byte("[keyboard]\nconfirm=[\"v\"]\nsave_configuration=[\"ctrl+n\"]\n"), 0600); err != nil {
		t.Fatal(err)
	}
	m.LoadKeybindings()
	if m.bindingWarning != "" {
		t.Fatal(m.bindingWarning)
	}
	m.openGameImport()
	keyboardSend(&m, specialKey(tea.KeyDown))
	plain := ansiEscape.ReplaceAllString(m.renderGameImportFooter(80), "")
	if !strings.Contains(plain, "V CONFIGURE") {
		t.Fatal("custom selection footer does not use effective confirm: " + plain)
	}
	keyboardSend(&m, textKey("v"))
	if m.screen != screenGameEditor {
		t.Fatal("remapped confirm did not select custom game")
	}
	m.gameDraft = config.GameConfig{Name: "Test", Command: "runner"}
	keyboardSend(&m, ctrlKey('n'))
	if m.screen != screenSetup || len(m.cfg.Games) != 1 {
		t.Fatal("remapped save did not work")
	}
}

func TestAddGamesSupportedDesktopDirect(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux desktop fixture")
	}
	fakeGio(t)
	path := filepath.Join(t.TempDir(), "My Game.desktop")
	writeLauncher(t, path, "Desktop Game")
	m := accessibilityModel(t)
	applyAddGamesPath(&m, path)
	if m.screen != screenGameEditor || m.gameDraft.Name != "Desktop Game" ||
		!isDesktopGameLaunch(m.gameDraft.Command, m.gameDraft.Args) {
		t.Fatal("desktop shortcut lost its launch semantics")
	}
}

func TestAddGamesCompactLayoutAndReferences(t *testing.T) {
	for _, dim := range [][2]int{{80, 34}, {124, 48}, {80, 85}, {220, 65}} {
		for _, padHints := range []bool{false, true} {
			m := accessibilityModel(t)
			m.width, m.height, m.controllerHints = dim[0], dim[1], padHints
			applyAddGamesPath(&m, filepath.Join(t.TempDir(), "missing.exe"))
			plain := ansiEscape.ReplaceAllString(m.View().Content, "")
			for _, want := range []string{"PATH OR PATTERN", "CUSTOM GAME", "IMPORT ERROR", "BACK"} {
				if !strings.Contains(plain, want) {
					t.Fatalf("%dx%d pad=%v: missing %q", dim[0], dim[1], padHints, want)
				}
			}
			if strings.Contains(plain, "MANUAL GAME") || strings.Contains(plain, "PREVIEW MATCHES") {
				t.Fatal("obsolete workflow visible")
			}
		}
	}
	m := accessibilityModel(t)
	m.openGameImport()
	for _, entry := range m.infoDirectory() {
		if strings.Contains(strings.ToLower(entry.detail), "manual entry (import path)") ||
			strings.Contains(entry.detail, "PREVIEW MATCHES") {
			t.Fatal("obsolete HELP entry")
		}
	}
	// The fixed Enter that applied a direct file may repeat while the new
	// editor is displayed. The repeat must not begin editing or save.
	exe := addGamesExecutable(t, t.TempDir(), "Repeat Game")
	applyAddGamesPath(&m, exe)
	keyboardSend(&m, tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter, IsRepeat: true}))
	if m.screen != screenGameEditor || m.gameEditing || len(m.cfg.Games) != 0 {
		t.Fatal("held Enter leaked into the editor")
	}
}

func TestAddGamesBatchSaveFailureRetainsSelection(t *testing.T) {
	m := accessibilityModel(t)
	dir := t.TempDir()
	addGamesExecutable(t, dir, "One")
	addGamesExecutable(t, dir, "Two")
	applyAddGamesPath(&m, dir)
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	m.configPath = filepath.Join(blocked, "config.toml")
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.screen != screenGameImportPreview || m.importConfirm || m.importSelectedCount() != 2 ||
		len(m.cfg.Games) != 0 || !strings.HasPrefix(m.status, "IMPORT SAVE FAILED") {
		t.Fatal("failed batch save lost selection or escaped into live config")
	}
}
