// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
)

func accessibilityModel(t *testing.T) Model {
	t.Helper()
	m := NewModel(config.Default(), filepath.Join(t.TempDir(), "config.toml"), false, false)
	m.width, m.height = 124, 48
	m.loading = false
	return m
}

func controllerSend(m *Model, action gamepad.Action) tea.Cmd {
	next, cmd := m.Update(GamepadMsg{Action: action})
	*m = next.(Model)
	return cmd
}

func keyboardSend(m *Model, key tea.KeyPressMsg) tea.Cmd {
	next, cmd := m.Update(key)
	*m = next.(Model)
	return cmd
}

// Choose an actual key, then use controller A to dispatch it. The grid
// navigation itself is covered by TestSearchExclusiveFocusAndApplyKey.
func vkPress(t *testing.T, m *Model, label string) {
	t.Helper()
	if !m.virtualSearch {
		t.Fatal("virtual keyboard not open")
	}
	for range 2 {
		keys, _ := m.virtualLayout()
		for i, key := range keys {
			if m.virtualLabel(key) == label {
				m.virtualKey = i
				controllerSend(m, gamepad.ActionConfirm)
				return
			}
		}
		controllerSend(m, gamepad.ActionTheme)
	}
	t.Fatalf("missing keyboard key %q", label)
}

func vkType(t *testing.T, m *Model, value string) {
	t.Helper()
	for _, r := range value {
		if r == ' ' {
			controllerSend(m, gamepad.ActionFaceY)
			continue
		}
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') {
			wantUpper := r >= 'A' && r <= 'Z'
			if m.virtualUpper != wantUpper {
				controllerSend(m, gamepad.ActionHideNonArcade)
			}
		}
		vkPress(t, m, string(r))
	}
}

func TestControllerSetupAndGameEditorWorkflow(t *testing.T) {
	m := accessibilityModel(t)
	controllerSend(&m, gamepad.ActionOpenSetup)
	if m.screen != screenSetup {
		t.Fatal("View+LB did not open Setup")
	}
	controllerSend(&m, gamepad.ActionConfirm)
	vkPress(t, &m, "CLEAR")
	exe := `C:\Emulators\MAME\mame.exe`
	vkType(t, &m, exe)
	controllerSend(&m, gamepad.ActionMenu)
	if m.setupEditing || m.virtualSearch || m.setupMAME != exe || m.cfg.Arcade.MAMECommand == exe {
		t.Fatal("path was not applied as an unsaved draft")
	}
	controllerSend(&m, gamepad.ActionDown)
	controllerSend(&m, gamepad.ActionConfirm)
	vkPress(t, &m, "CLEAR")
	rom := `D:\Arcade\MAME\ROMs`
	vkType(t, &m, rom)
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionMenu)
	if m.screen != screenSetup || m.cfg.Arcade.MAMECommand != exe || len(m.cfg.Arcade.ROMPaths) != 1 || m.cfg.Arcade.ROMPaths[0] != rom {
		t.Fatal("Menu did not save both paths")
	}
	if cmd := controllerSend(&m, gamepad.ActionFaceY); cmd == nil || !m.loading {
		t.Fatal("Y did not request separate refresh")
	}
	// Do not execute the asynchronous MAME scan in a unit test.
	m.loading = false
	controllerSend(&m, gamepad.ActionDown)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.screen != screenGameImportPath || m.virtualSearch {
		t.Fatal("ADD GAMES did not retain path/custom choice")
	}
	controllerSend(&m, gamepad.ActionMenu)
	if m.screen != screenGameImportPath {
		t.Fatal("Menu opened obsolete manual entry")
	}
	controllerSend(&m, gamepad.ActionDown)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.screen != screenGameEditor {
		t.Fatal("custom entry not reachable by D-pad and A")
	}
	values := []string{"Case_Sensitive", `C:\Games\Arcade\Game.exe`, `--fullscreen --name="My Game"`, "~/Games/arcade"}
	for _, value := range values {
		controllerSend(&m, gamepad.ActionConfirm)
		vkType(t, &m, value)
		controllerSend(&m, gamepad.ActionMenu)
		if m.gameEditing || m.virtualSearch {
			t.Fatalf("field application failed: %s", m.status)
		}
	}
	controllerSend(&m, gamepad.ActionMenu)
	if m.screen != screenSetup || len(m.cfg.Games) != 1 {
		t.Fatal("game not saved through controller: " + m.status)
	}
	g := m.cfg.Games[0]
	if persisted, err := config.Load(m.configPath); err != nil || len(persisted.Games) != 1 || persisted.Games[0].ID != g.ID {
		t.Fatalf("game did not persist: %v", err)
	}
	if g.Name != values[0] || g.Command != values[1] || g.WorkingDir != config.ExpandPath(values[3]) || len(g.Args) != 2 || g.Args[0] != "--fullscreen" || g.Args[1] != "--name=My Game" {
		t.Fatalf("game fields changed: %#v", g)
	}
	controllerSend(&m, gamepad.ActionDown)
	controllerSend(&m, gamepad.ActionConfirm)
	controllerSend(&m, gamepad.ActionConfirm)
	controllerSend(&m, gamepad.ActionConfirm)
	vkPress(t, &m, "CLEAR")
	vkType(t, &m, "Edited")
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionMenu)
	if len(m.cfg.Games) != 1 || m.cfg.Games[0].Name != "Edited" || m.cfg.Games[0].ID != g.ID {
		t.Fatal("edit lost game identity")
	}
	// Removal: A, held direction, A leaves the safe default intact.
	controllerSend(&m, gamepad.ActionDown)
	controllerSend(&m, gamepad.ActionConfirm)
	controllerSend(&m, gamepad.ActionConfirm)
	if !m.gameDeletePending || m.confirmYes {
		t.Fatal("removal did not open on NO")
	}
	controllerSend(&m, gamepad.ActionRepeatRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.gameDeletePending || len(m.cfg.Games) != 1 || m.confirmYes {
		t.Fatal("unselected or repeated confirmation was accepted")
	}
	controllerSend(&m, gamepad.ActionMenu)
	if !m.gameDeleteAllPending || m.confirmYes {
		t.Fatal("Remove All did not start on NO")
	}
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.gameDeletePending || len(m.cfg.Games) != 0 {
		t.Fatal("deliberate controller confirmation did not remove all")
	}
}

func TestControllerImportAndPlaylistWorkflow(t *testing.T) {
	m := accessibilityModel(t)
	name := "Example.sh"
	if runtime.GOOS == "windows" {
		name = "Example.exe"
	}
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte("test"), 0o755); err != nil {
		t.Fatal(err)
	}
	m.openGameImport()
	controllerSend(&m, gamepad.ActionConfirm)
	vkType(t, &m, filepath.Dir(path))
	controllerSend(&m, gamepad.ActionMenu)
	if m.importEditing || m.virtualSearch || m.importPattern != filepath.Dir(path) {
		t.Fatal("path acceptance did not close text editing")
	}
	if m.screen != screenGameImportPreview || len(m.importCandidates) != 1 {
		t.Fatalf("import preview failed: %s", m.status)
	}
	controllerSend(&m, gamepad.ActionTheme)
	if m.importSelectedCount() != 0 {
		t.Fatal("RB did not deselect")
	}
	controllerSend(&m, gamepad.ActionHideNonArcade)
	if m.importSelectedCount() != 1 {
		t.Fatal("LB did not select all")
	}
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.importConfirm || len(m.cfg.Games) != 0 {
		t.Fatal("import committed without explicit selection")
	}
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionBack)
	if m.importConfirm || len(m.cfg.Games) != 0 {
		t.Fatal("B did not cancel import")
	}
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if len(m.cfg.Games) != 1 {
		t.Fatalf("import did not save: %s", m.status)
	}
	m.openPlaylistManager()
	controllerSend(&m, gamepad.ActionFaceY)
	vkType(t, &m, "My Games")
	controllerSend(&m, gamepad.ActionMenu)
	controllerSend(&m, gamepad.ActionTheme)
	vkPress(t, &m, "CLEAR")
	vkType(t, &m, "Favorites")
	controllerSend(&m, gamepad.ActionMenu)
	if len(m.cfg.Playlists) != 1 || m.cfg.Playlists[0].Name != "Favorites" {
		t.Fatal("controller create/rename failed")
	}
	m.screen, m.source = screenLibrary, library.SourceGames
	if runtime.GOOS == "windows" {
		controllerSend(&m, gamepad.ActionHideNonArcade)
	} else {
		controllerSend(&m, gamepad.ActionSaveToPlaylist)
	}
	if m.screen != screenPlaylistSave {
		t.Fatal("playlist picker did not open")
	}
	controllerSend(&m, gamepad.ActionConfirm)
	if len(m.cfg.Playlists[0].Items) != 1 {
		t.Fatal("save destination failed")
	}
	controllerSend(&m, gamepad.ActionView)
	controllerSend(&m, gamepad.ActionConfirm)
	controllerSend(&m, gamepad.ActionHideNonArcade)
	if !m.playlistRemovePending || m.confirmYes {
		t.Fatal("playlist item removal not on NO")
	}
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if len(m.cfg.Playlists[0].Items) != 0 || len(m.cfg.Games) != 1 {
		t.Fatal("playlist item removal changed underlying game or did not save")
	}
	controllerSend(&m, gamepad.ActionBack)
	controllerSend(&m, gamepad.ActionHideNonArcade)
	controllerSend(&m, gamepad.ActionConfirm)
	if m.playlistDeletePending || len(m.cfg.Playlists) != 1 {
		t.Fatal("unsafe playlist deletion")
	}
	controllerSend(&m, gamepad.ActionHideNonArcade)
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if len(m.cfg.Playlists) != 0 || len(m.cfg.Games) != 1 {
		t.Fatal("playlist deletion failed or affected games")
	}
}

func TestSharedTextCursorAndNestedHelp(t *testing.T) {
	m := accessibilityModel(t)
	m.openGameEditor(-1)
	controllerSend(&m, gamepad.ActionConfirm)
	next, _ := m.Update(tea.PasteMsg{Content: "漢éz"})
	m = next.(Model)
	controllerSend(&m, gamepad.ActionToggleHints)
	vkType(t, &m, "F")
	if m.gameBuffer != "漢éFz" || m.editCursor != 1 || m.controllerHints {
		t.Fatalf("caret insertion/toggle leak: %q offset %d", m.gameBuffer, m.editCursor)
	}
	controllerSend(&m, gamepad.ActionInfo)
	keyboardSend(&m, specialKey(tea.KeyDelete))
	if m.gameBuffer != "漢é" {
		t.Fatal("rune deletion failed")
	}
	controllerSend(&m, gamepad.ActionTheme)
	beforeKey, beforeCursor := m.virtualKey, m.editCursor
	controllerSend(&m, gamepad.ActionView)
	if !m.contextualHelpActive() || m.virtualSearch {
		t.Fatal("Help did not suspend active keyboard")
	}
	controllerSend(&m, gamepad.ActionSearch)
	vkType(t, &m, "playlist")
	controllerSend(&m, gamepad.ActionBack)
	controllerSend(&m, gamepad.ActionBack)
	if m.screen != screenGameEditor || !m.gameEditing || !m.virtualSearch || !m.virtualSymbols || m.virtualKey != beforeKey || m.editCursor != beforeCursor || m.gameBuffer != "漢é" {
		t.Fatal("Help did not restore form draft/cursor/keyboard")
	}
	controllerSend(&m, gamepad.ActionBack)
	if m.gameEditing || m.gameDraft.Name != "" {
		t.Fatal("cancel applied form draft")
	}
}

func TestControllerFooterModesAndVirtualFieldGeometry(t *testing.T) {
	m := accessibilityModel(t)
	keyboardSend(&m, textKey("f"))
	if !m.controllerHints || m.themeNotice != "CONTROLLER SHORTCUTS" {
		t.Fatal("F did not select controller hints")
	}
	controllerSend(&m, gamepad.ActionToggleHints)
	if m.controllerHints || m.themeNotice != "KEYBOARD SHORTCUTS" {
		t.Fatal("LT did not select keyboard hints")
	}
	controllerSend(&m, gamepad.ActionToggleHints)
	m.openInfo()
	if !strings.HasPrefix(ansi.Strip(m.renderInfoFooter(122)), "↑↓ SCROLL") || !strings.Contains(ansi.Strip(m.renderInfoFooter(122)), controllerSearchKey()+" SEARCH") {
		t.Fatal("controller Help footer is incorrect")
	}
	if accessibilityModel(t).controllerHints {
		t.Fatal("hint choice persisted")
	}
	for _, geometry := range [][2]int{{80, 34}, {124, 48}, {80, 85}, {220, 65}} {
		for _, top := range []int{0, 1} {
			for _, controller := range []bool{false, true} {
				for _, screen := range []screenMode{screenSetup, screenGameEditor, screenGameImportPath, screenPlaylistName} {
					fields := 1
					if screen == screenSetup {
						fields = 2
					} else if screen == screenGameEditor {
						fields = gameFieldCount
					}
					for field := 0; field < fields; field++ {
						v := accessibilityModel(t)
						v.screen, v.width, v.height = screen, geometry[0], geometry[1]
						v.controllerHints = controller
						v.setupField, v.setupEditing = field, screen == screenSetup
						v.gameField, v.gameEditing = field, screen == screenGameEditor
						v.importEditing = screen == screenGameImportPath
						if !v.openVirtualText() {
							t.Fatalf("no keyboard for screen %v", screen)
						}
						*v.activeText() = "Case_漢é"
						plain := ansi.Strip(v.viewWithTopGutter(top).Content)
						if strings.Count(plain, "Case_漢é▌") != 1 || !strings.Contains(plain, " CLEAR    APPLY ") || !strings.Contains(plain, "MENU APPLY") || lipgloss.Height(plain) != geometry[1] || lipgloss.Width(plain) != geometry[0] {
							t.Fatalf("field or footer clipped: screen=%v field=%d size=%v top=%d mode=%v\n%s", screen, field, geometry, top, controller, plain)
						}
					}
				}
			}
		}
	}
}

func TestPlaylistItemConfirmationPinsIdentity(t *testing.T) {
	m := accessibilityModel(t)
	m.cfg.Games = []config.GameConfig{
		{ID: "first", Name: "First", Command: "first.exe"},
		{ID: "second", Name: "Second", Command: "second.exe"},
	}
	m.reloadGames()
	m.cfg.Playlists = []config.PlaylistConfig{{Name: "Targets", Items: []config.PlaylistItem{
		{ID: m.games[0].ID, Name: "First"},
		{ID: m.games[1].ID, Name: "Second"},
	}}}
	m.source, m.screen, m.playlistIndex, m.cursor = library.SourcePlaylists, screenLibrary, 0, 0
	controllerSend(&m, gamepad.ActionHideNonArcade)
	if m.playlistRemovalName() != "First" || !m.playlistRemovePending {
		t.Fatal("target not captured")
	}
	// Simulate a refreshed/filtered library presenting a different cursor.
	m.cursor = 1
	controllerSend(&m, gamepad.ActionRight)
	controllerSend(&m, gamepad.ActionConfirm)
	if len(m.cfg.Playlists[0].Items) != 1 || m.cfg.Playlists[0].Items[0].Name != "Second" {
		t.Fatal("confirmation removed a different target")
	}
}

func TestRemappedLibraryControls(t *testing.T) {
	m := accessibilityModel(t)
	m.source = library.SourceArcade
	controllerSend(&m, gamepad.ActionRightTrigger)
	if m.screen != screenCategories {
		t.Fatal("RT did not open Categories")
	}
	controllerSend(&m, gamepad.ActionBack)
	m.openGameEditor(-1)
	controllerSend(&m, gamepad.ActionConfirm)
	vkType(t, &m, "ab")
	controllerSend(&m, gamepad.ActionToggleHints)
	controllerSend(&m, gamepad.ActionRightTrigger)
	vkType(t, &m, "c")
	if m.gameBuffer != "abc" {
		t.Fatalf("RT did not move caret: %q", m.gameBuffer)
	}
	controllerSend(&m, gamepad.ActionOpenSetup)
	if !m.virtualSearch || m.screen != screenGameEditor {
		t.Fatal("Setup interrupted text input")
	}
}

func TestSearchFaceButtonAndSingleCharacterHelp(t *testing.T) {
	for _, screen := range []screenMode{screenLibrary, screenInfo} {
		m := accessibilityModel(t)
		if screen == screenInfo {
			m.openInfo()
		}
		controllerSend(&m, gamepad.ActionFaceY)
		if !m.virtualSearch {
			t.Fatal("Y did not open search")
		}
		vkType(t, &m, "k")
		if screen == screenInfo && len(m.infoRows(100, m.infoQuery)) == 0 {
			t.Fatal("single-character Help search has no matches")
		}
		controllerSend(&m, gamepad.ActionFaceY)
		if !m.virtualSearch || !strings.HasSuffix(*m.activeText(), " ") {
			t.Fatal("contextual Y must insert space")
		}
		controllerSend(&m, gamepad.ActionBack)
		if m.virtualSearch {
			t.Fatal("B did not cancel")
		}
	}
	m := accessibilityModel(t)
	m.openInfo()
	keyboardSend(&m, textKey("/"))
	keyboardSend(&m, textKey("k"))
	if len(m.infoRows(100, m.infoQuery)) == 0 {
		t.Fatal("physical single-character search failed")
	}
	keyboardSend(&m, textKey("e"))
	keyboardSend(&m, specialKey(tea.KeyBackspace))
	if m.infoQuery != "k" || len(m.infoRows(100, m.infoQuery)) == 0 {
		t.Fatal("deleting to one character lost results")
	}
	for _, q := range []string{"k", "K", "ke", "key", " key "} {
		if !infoMatch(infoEntry{key: "R", detail: "Keyboard"}, q) {
			t.Fatalf("query %q failed", q)
		}
	}
}
