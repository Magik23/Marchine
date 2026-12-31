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

// Exercise the real dispatch, including the session footer toggle, not merely
// the static labels. The previous tests retain their existing assertions.
func TestFinalSectionAssignments(t *testing.T) {
	for _, tc := range []struct {
		key rune
		letter string
		target screenMode
		pad gamepad.Action
	}{
		{tea.KeyF1, "i", screenInfo, gamepad.ActionInfo},
		{tea.KeyF2, "g", screenGuide, gamepad.ActionGuide},
		{tea.KeyF3, "s", screenSetup, gamepad.ActionOpenSetup},
		{tea.KeyF4, "a", screenAppearance, gamepad.ActionThemeSelector},
		{tea.KeyF9, "o", screenCredits, gamepad.ActionAbout},
	} {
		for _, input := range []tea.Msg{specialKey(tc.key), textKey(tc.letter), GamepadMsg{Action: tc.pad}} {
			m := NewModel(config.Default(), "", false, true)
			m.width, m.height = 124, 48
			keyboardSend(&m, textKey("f"))
			next, _ := m.Update(input)
			m = next.(Model)
			if m.screen != tc.target || !m.controllerHints {
				t.Fatalf("%v: screen=%v hints=%v; want %v", input, m.screen, m.controllerHints, tc.target)
			}
			controllerSend(&m, gamepad.ActionBack)
			if m.screen != screenLibrary || !m.controllerHints {
				t.Fatalf("%v: Back lost root or hint mode", input)
			}
		}
	}
}

func TestFinalGuideContextAndProtectedDraft(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	m.openSetup()
	m.setupEditing, m.setupBuffer, m.editCursor = true, "draft path", 3
	m.openVirtualText()
	m.virtualKey = 5
	controllerSend(&m, gamepad.ActionView)
	if !m.contextualHelpActive() {
		t.Fatal("form keyboard did not suspend into HELP")
	}
	m.infoQuery = "theme"
	keyboardSend(&m, specialKey(tea.KeyF2))
	if m.screen != screenGuide {
		t.Fatal("F2 did not open GUIDE over contextual HELP")
	}
	before := m.theme.Name
	controllerSend(&m, gamepad.ActionTheme)
	if m.theme.Name == before || m.screen != screenGuide {
		t.Fatal("safe theme change did not work over suspended form")
	}
	keyboardSend(&m, specialKey(tea.KeyF3))
	if m.screen != screenGuide {
		t.Fatal("Setup would replace the suspended form")
	}
	controllerSend(&m, gamepad.ActionInfo)
	if !m.contextualHelpActive() || m.infoQuery != "theme" {
		t.Fatal("X did not restore filtered contextual HELP")
	}
	controllerSend(&m, gamepad.ActionBack)
	if m.infoQuery != "" || m.screen != screenInfo {
		t.Fatal("first Back should clear the accepted filter")
	}
	controllerSend(&m, gamepad.ActionBack)
	if m.screen != screenSetup || m.setupBuffer != "draft path" || m.editCursor != 3 || !m.setupEditing || !m.virtualSearch || m.virtualKey != 5 {
		t.Fatal("Back lost the original suspended field or virtual keyboard")
	}
}

func TestGuideReflowRestoresChapter(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	m.openGuide()
	m.guideReading = true
	w, _ := m.guideGeometry()
	_, starts := completeGuideLines(w - 6)
	m.guideOffset = starts[4]
	next, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 34})
	m = next.(Model)
	w, _ = m.guideGeometry()
	_, starts = completeGuideLines(w - 6)
	if m.guideOffset != starts[4] {
		t.Fatalf("reflow lost chapter: got %d want %d", m.guideOffset, starts[4])
	}
}

func TestCustomGameCancelRestoresImportPath(t *testing.T) {
	m := accessibilityModel(t)
	m.openGameImport()
	m.importPattern, m.editCursor = "games/path", 4
	keyboardSend(&m, ctrlKey('n'))
	if m.screen != screenGameImportPath {
		t.Fatal("obsolete manual shortcut still opens editor")
	}
	keyboardSend(&m, specialKey(tea.KeyDown))
	keyboardSend(&m, specialKey(tea.KeyEnter))
	if m.screen != screenGameEditor || m.gameDraft.Command != "" {
		t.Fatal("custom entry should open a blank editor")
	}
	keyboardSend(&m, specialKey(tea.KeyEscape))
	if m.screen != screenGameImportPath || m.importPattern != "games/path" || m.editCursor != 4 || !m.importCustomSelected {
		t.Fatal("custom cancel did not restore import context")
	}
}

func TestFailedSetupAndScopeSavesDoNotLeak(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "not-a-directory")
	if err := os.WriteFile(blocked, []byte("blocked"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Arcade.ROMPaths = []string{"saved-roms"}
	m := NewModel(cfg, filepath.Join(blocked, "config.toml"), false, false)
	m.setupMAME, m.setupROM = "draft-mame", "draft-roms"
	next, _ := m.saveSetup()
	m = next.(Model)
	if !strings.HasPrefix(m.status, "SETUP SAVE FAILED") || m.cfg.Arcade.MAMECommand != cfg.Arcade.MAMECommand || len(m.cfg.Arcade.ROMPaths) != 1 || m.cfg.Arcade.ROMPaths[0] != "saved-roms" || m.setupROM != "draft-roms" {
		t.Fatal("failed Setup save escaped its draft")
	}
	before := m.cfg.Arcade.HideJunk
	m.toggleHideNonArcade()
	if m.cfg.Arcade.HideJunk != before || m.themeNotice != "FILTER NOT SAVED" {
		t.Fatal("failed scope save changed applied configuration")
	}
	m.configPath = filepath.Join(dir, "config.toml")
	m.cycleTheme()
	saved, err := config.Load(m.configPath)
	if err != nil || saved.Arcade.MAMECommand != cfg.Arcade.MAMECommand || len(saved.Arcade.ROMPaths) != 1 || saved.Arcade.ROMPaths[0] != "saved-roms" || saved.Arcade.HideJunk != before {
		t.Fatalf("later theme save persisted rejected config: %#v %v", saved.Arcade, err)
	}
}

func TestFinalFootersInBothModes(t *testing.T) {
	cases := []struct {
		name string
		screen screenMode
		prepare func(*Model)
		keyboard, controller string
	}{
		{"arcade", screenLibrary, func(m *Model) { m.source = library.SourceArcade }, "C CATEGORIES", controllerCategoryKey()+" CATEGORIES"},
		{"games", screenLibrary, func(m *Model) { m.source = library.SourceGames }, "TAB SOURCE", "VIEW SOURCE"},
		{"open-playlist", screenLibrary, func(m *Model) { m.source, m.playlistIndex = library.SourcePlaylists, 0 }, "D REMOVE", "LB REMOVE"},
		{"filtered-playlist", screenLibrary, func(m *Model) { m.source, m.playlistIndex, m.search = library.SourcePlaylists, 0, "test" }, "ESC CLEAR", "B CLEAR"},
		{"playlist-manager", screenPlaylists, nil, "ENTER OPEN", "A OPEN"},
		{"empty-manager", screenPlaylists, func(m *Model) { m.cfg.Playlists = nil }, "ENTER NEW", "A NEW"},
		{"playlist-name", screenPlaylistName, nil, "ENTER SAVE", "MENU SAVE"},
		{"playlist-save", screenPlaylistSave, nil, "ENTER ADD", "A ADD"},
		{"categories", screenCategories, nil, "ENTER APPLY", "A APPLY"},
		{"help", screenInfo, nil, "G GUIDE", controllerGuideKey()+" GUIDE"},
		{"filtered-help", screenInfo, func(m *Model) { m.infoQuery = "theme" }, "ESC CLEAR", "B CLEAR"},
		{"contextual-help", screenInfo, func(m *Model) { m.overlayHistory = []screenMode{screenSetup} }, "G GUIDE", controllerGuideKey()+" GUIDE"},
		{"guide-directory", screenGuide, nil, "ENTER READ", "A READ"},
		{"guide-chapter", screenGuide, func(m *Model) { m.guideReading, m.guideChapter = true, 1 }, "ENTER CHAPTERS", "A CHAPTERS"},
		{"complete-guide", screenGuide, func(m *Model) { m.guideReading = true }, "←→ CHAPTER", "←→ CHAPTER"},
		{"about", screenCredits, nil, "I HELP", "X HELP"},
		{"appearance", screenAppearance, nil, "ENTER APPLY", "A APPLY"},
		{"setup-path", screenSetup, nil, "CTRL+S SAVE", "MENU SAVE"},
		{"setup-games", screenSetup, func(m *Model) { m.setupField = setupFieldAddGame }, "ENTER SELECT", "A SELECT"},
		{"setup-edit", screenSetup, func(m *Model) { m.setupEditing = true }, "ENTER APPLY", "MENU APPLY"},
		{"picker-edit", screenGamePicker, func(m *Model) { m.gamePickerAction = setupFieldEditGame }, "ENTER EDIT", "A EDIT"},
		{"picker-remove", screenGamePicker, func(m *Model) { m.gamePickerAction = setupFieldRemoveGame }, "A REMOVE ALL", "MENU REMOVE ALL"},
		{"game-editor", screenGameEditor, nil, "CTRL+S SAVE GAME", "MENU SAVE GAME"},
		{"game-field", screenGameEditor, func(m *Model) { m.gameEditing = true }, "ENTER APPLY", "MENU APPLY"},
		{"import-path", screenGameImportPath, nil, "ENTER EDIT", "A EDIT"},
		{"import-custom", screenGameImportPath, func(m *Model) { m.importCustomSelected = true }, "ENTER CONFIGURE", "A CONFIGURE"},
		{"import-preview", screenGameImportPreview, nil, "I / CTRL+S IMPORT", "MENU IMPORT"},
		{"library-search", screenLibrary, func(m *Model) { m.beginLibrarySearch() }, "ENTER APPLY", controllerSearchKey()+" KEYBOARD"},
		{"help-search", screenInfo, func(m *Model) { m.beginInfoSearch() }, "ENTER APPLY", controllerSearchKey()+" KEYBOARD"},
		{"virtual-search", screenLibrary, func(m *Model) { m.openVirtualSearch() }, "MENU APPLY", "MENU APPLY"},
		{"virtual-form", screenSetup, func(m *Model) { m.setupEditing = true; m.openVirtualText() }, "VIEW HELP", "VIEW HELP"},
		{"remove-confirm", screenGamePicker, func(m *Model) { m.gamePickerAction, m.gameDeletePending = setupFieldRemoveGame, true }, "Y YES", "←→ CHOOSE"},
		{"remove-all-confirm", screenGamePicker, func(m *Model) { m.gamePickerAction, m.gameDeletePending, m.gameDeleteAllPending = setupFieldRemoveGame, true, true }, "Y YES", "←→ CHOOSE"},
		{"import-confirm", screenGameImportPreview, func(m *Model) { m.importConfirm = true }, "Y YES", "←→ CHOOSE"},
		{"playlist-delete-confirm", screenPlaylists, func(m *Model) { m.playlistDeletePending = true }, "Y YES", "←→ CHOOSE"},
		{"playlist-remove-confirm", screenLibrary, func(m *Model) { m.source, m.playlistIndex, m.playlistRemovePending = library.SourcePlaylists, 0, true }, "Y YES", "←→ CHOOSE"},
		{"exit-confirm", screenLibrary, func(m *Model) { m.exitPending = true }, "EXIT MARCHINE?", "EXIT MARCHINE?"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, dim := range [][2]int{{80,34}, {124,48}, {80,85}, {220,65}} {
				for _, mode := range []bool{false, true} {
					m := NewModel(config.Default(), "", false, true)
					m.width, m.height = dim[0], dim[1]
					if mode {
						keyboardSend(&m, textKey("f"))
					}
					if m.controllerHints != mode {
						t.Fatal("hint toggle failed")
					}
					m.cfg.Games = []config.GameConfig{{Name:"Test", Command:"test", ID:"test"}}
					m.cfg.Playlists = []config.PlaylistConfig{{Name:"Test"}}
					m.importCandidates = []importCandidate{{selected:true, game:config.GameConfig{Name:"Test", Command:"test"}}}
					m.screen = tc.screen
					if tc.prepare != nil { tc.prepare(&m) }
					want := tc.keyboard
					if mode { want = tc.controller }
					for _, top := range []int{0,1} {
						plain := ansi.Strip(m.viewWithTopGutter(top).Content)
						if !strings.Contains(plain, want) || lipgloss.Height(plain) != dim[1] || lipgloss.Width(plain) != dim[0] {
							t.Fatalf("size=%v top=%d controller=%v missing %q or bad geometry:\n%s", dim, top, mode, want, plain)
						}
						rows := strings.Split(plain, "\n")
						footer := strings.Join(rows[max(0, len(rows)-4):], "\n")
						if mode && runtime.GOOS != "windows" && strings.Contains(footer, "S SETUP") {
							t.Fatal("Linux controller footer advertised keyboard Setup")
						}
					}
				}
			}
		})
	}
}

func TestCompactTextQDoesNotQuit(t *testing.T) {
	for _, screen := range []screenMode{screenLibrary, screenInfo, screenSetup, screenGameEditor, screenGameImportPath, screenPlaylistName} {
		m := NewModel(config.Default(), "", false, true)
		m.screen, m.width, m.height = screen, 79, 33
		m.searchMode = screen == screenLibrary
		m.infoSearching = screen == screenInfo
		m.setupEditing = screen == screenSetup
		m.gameEditing = screen == screenGameEditor
		m.importEditing = screen == screenGameImportPath
		keyboardSend(&m, textKey("q"))
		if m.exitPending || m.screen != screen {
			t.Fatalf("compact viewport intercepted active text on screen %v", screen)
		}
	}
}

func TestFinalHelpFunctionKeys(t *testing.T) {
	entries := (Model{}).infoDirectory()
	for _, key := range []string{"I / F1", "G / F2", "S / F3", "A / F4", "O / F9 / Ctrl+G"} {
		found := false
		for _, entry := range entries {
			if entry.key == key {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("HELP missing %q", key)
		}
	}
}

func TestExitRejectsHeldDirectionAndKey(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.exitPending = true
	for _, action := range []gamepad.Action{gamepad.ActionRepeatUp, gamepad.ActionRepeatDown, gamepad.ActionRepeatLeft, gamepad.ActionRepeatRight} {
		controllerSend(&m, action)
		if !m.exitPending || m.exitYes {
			t.Fatal("held direction selected YES")
		}
	}
	repeat := tea.KeyPressMsg(tea.Key{Code: 'y', Text: "y", IsRepeat: true})
	next, cmd := m.Update(repeat)
	m = next.(Model)
	if cmd != nil || !m.exitPending || m.exitYes {
		t.Fatal("held key accepted exit")
	}
	controllerSend(&m, gamepad.ActionDown)
	if !m.exitYes {
		t.Fatal("fresh direction no longer selects YES")
	}
	controllerSend(&m, gamepad.ActionBack)
	if m.exitPending {
		t.Fatal("B did not cancel")
	}
}

func TestCompactRecoveryHintsBothModes(t *testing.T) {
	for _, mode := range []bool{false, true} {
		m := NewModel(config.Default(), "", false, true)
		m.width, m.height = 124, 48
		if mode {
			keyboardSend(&m, textKey("f"))
		}
		m.width, m.height = 79, 33
		plain := ansi.Strip(m.viewWithTopGutter(0).Content)
		want := "F11 FULLSCREEN"
		if mode {
			want = "VIEW+LT FULLSCREEN"
		}
		if !strings.Contains(plain, want) {
			t.Fatalf("missing %q", want)
		}
	}
}
