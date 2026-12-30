package ui

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
)

func allInfoPages(m Model, width, height int) string {
	m.infoSearching, m.virtualSearch = false, false
	m.infoQuery = ""
	rows := m.infoRows(width-6, "")
	size := m.infoCapacity(width, height)
	pages := max(1, (len(rows)+size-1)/size)
	var result strings.Builder
	for page := 0; page < pages; page++ {
		m.infoHelpPage = page * size
		result.WriteString(m.renderInfo(width, height))
		result.WriteByte('\n')
	}
	return result.String()
}

func TestThemeSelectionReverseNoticeAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.width, m.height = 80, 34
	m.cfg.WindowsBackground = "navy"
	reverse := tea.KeyPressMsg(tea.Key{Code: 't', Mod: tea.ModShift})
	next, cmd := m.Update(reverse)
	m = next.(Model)
	if cmd == nil || m.theme.Name != themeOrder[len(themeOrder)-1] || m.themeNotice == "" {
		t.Fatalf("reverse did not wrap: %s", m.theme.Name)
	}
	oldID := m.themeNoticeID
	next, cmd = m.Update(textKey("t"))
	m = next.(Model)
	if cmd == nil || m.theme.Name != themeOrder[0] {
		t.Fatal("forward did not wrap")
	}
	next, _ = m.Update(themeNoticeExpiredMsg{id: oldID})
	m = next.(Model)
	if m.themeNotice == "" {
		t.Fatal("old timer cleared new notice")
	}
	next, _ = m.Update(themeNoticeExpiredMsg{id: m.themeNoticeID})
	m = next.(Model)
	if m.themeNotice != "" {
		t.Fatal("notice did not expire")
	}
	next, _ = m.Update(specialKey(tea.KeyF3))
	m = next.(Model)
	if m.screen != screenSetup {
		t.Fatal("F3 did not open Setup")
	}
	saved, err := config.Load(path)
	if err != nil || saved.Theme != m.theme.Name || saved.WindowsBackground != "navy" {
		t.Fatalf("theme or canvas lost: %+v %v", saved, err)
	}

}

func TestInfoDirectorySearchFocusAndReturn(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 80, 34
	m.openInfo()
	m.infoHelpPage = 2
	origin := m.infoPageAnchor()
	next, _ := m.Update(textKey("/"))
	m = next.(Model)
	for _, key := range []string{"q", "t"} {
		next, _ = m.Update(textKey(key))
		m = next.(Model)
	}
	if !m.infoSearching || m.infoQuery != "qt" || m.exitPending || m.theme.Name != "violet" {
		t.Fatal("text focus leaked an application shortcut")
	}
	next, _ = m.Update(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.infoSearching || m.screen != screenInfo || m.infoHelpPage != m.infoRestorePage(origin) {
		t.Fatal("cancel did not restore reference")
	}
	next, _ = m.Update(textKey("/"))
	m = next.(Model)
	next, _ = m.Update(tea.PasteMsg{Content: "VIEW + B"})
	m = next.(Model)
	rows := m.infoRows(72, m.infoQuery)
	if len(rows) == 0 {
		t.Fatal("missing controller search result")
	}
	next, _ = m.Update(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.infoSearching || m.infoHelpPage != 0 || m.infoQuery != "VIEW + B" {
		t.Fatal("Enter did not retain directory filter")
	}
	if !infoMatch(infoEntry{key: "Shift+T"}, "t") || !infoMatch(infoEntry{key: "R", detail: "Theme"}, "t") {
		t.Fatal("single-character substring matching failed")
	}
}

func TestVirtualKeyboardOwnsControllerAndFits(t *testing.T) {
	for _, screen := range []screenMode{screenLibrary, screenInfo} {
		for _, size := range [][2]int{{80, 34}, {124, 48}, {80, 85}} {
			m := NewModel(config.Default(), "", false, true)
			m.source = library.SourceGames
			m.screen = screen
			m.width, m.height = size[0], size[1]
			next, _ := m.Update(GamepadMsg{Action: gamepad.ActionSearch})
			m = next.(Model)
			if !m.virtualSearch {
				t.Fatal("controller search did not open")
			}
			for _, top := range []int{0, 1} {
				view := m.viewWithTopGutter(top).Content
				plain := ansi.Strip(view)
				if lipgloss.Width(view) != size[0] || lipgloss.Height(view) != size[1] ||
					!strings.Contains(plain, "MENU APPLY") || !strings.Contains(plain, "CLEAR") {
					t.Fatalf("keyboard clipped at %v/top%d:\n%s", size, top, plain)
				}
				if screen == screenInfo && strings.Contains(plain, "QUICK SETTINGS") {
					t.Fatal("Help contains removed settings")
				}
			}
			if m.virtualKey != 0 || virtualKeys[m.virtualKey] != "A" {
				t.Fatal("keyboard must start on A")
			}
			next, cmd := m.Update(GamepadMsg{Action: gamepad.ActionConfirm})
			m = next.(Model)
			if cmd != nil || m.launching || (screen == screenInfo && m.infoQuery != "a") ||
				(screen == screenLibrary && m.search != "a") {
				t.Fatal("A did not type exclusively")
			}
			next, _ = m.Update(GamepadMsg{Action: gamepad.ActionSaveToPlaylist})
			m = next.(Model)
			if m.screen != screen {
				t.Fatal("save chord leaked through search")
			}
			next, _ = m.Update(GamepadMsg{Action: gamepad.ActionInfo})
			m = next.(Model)
			if m.infoQuery != "" || m.search != "" {
				t.Fatal("X did not delete")
			}
			next, _ = m.Update(GamepadMsg{Action: gamepad.ActionMenu})
			m = next.(Model)
			if m.virtualSearch || m.infoSearching || m.searchMode || m.launching || m.screen != screen {
				t.Fatal("Menu did not finish search safely")
			}
		}
	}
}

func TestInteractionModalPrecedence(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 80, 34
	m.screen = screenGameImportPath
	for _, action := range []gamepad.Action{gamepad.ActionSearch, gamepad.ActionThemeSelector} {
		next, _ := m.Update(GamepadMsg{Action: action})
		m = next.(Model)
		if m.screen != screenGameImportPath || m.virtualSearch {
			t.Fatal("chord interrupted path input")
		}
	}
	m.screen = screenLibrary
	m.source = library.SourcePlaylists
	m.playlistRemovePending = true
	for _, action := range []gamepad.Action{gamepad.ActionSearch, gamepad.ActionThemeSelector} {
		next, _ := m.Update(GamepadMsg{Action: action})
		m = next.(Model)
		if !m.playlistRemovePending || m.virtualSearch || m.screen != screenLibrary {
			t.Fatal("chord interrupted destructive confirmation")
		}
	}
}

func TestThemeNoticeUsesSeparatorWithoutChangingFooter(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	for _, top := range []int{0, 1} {
		base := strings.Split(ansi.Strip(m.viewWithTopGutter(top).Content), "\n")
		m.themeNotice = "THEME: MARCHINE"
		view := strings.Split(ansi.Strip(m.viewWithTopGutter(top).Content), "\n")
		footer := len(base) - 1
		for footer >= 0 && strings.TrimSpace(base[footer]) == "" {
			footer--
		}
		if len(view) != len(base) || footer < 2 || !strings.Contains(strings.Join(view[:footer-1], "\n"), "THEME: MARCHINE") || strings.TrimSpace(view[footer-1]) != "" ||
			view[footer] != base[footer] {
			t.Fatalf("theme notice did not use the reserved row at top=%d", top)
		}
		m.themeNotice = ""
	}
}

func TestAppearanceSelectorChord(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.openInfo()
	next, _ := m.Update(GamepadMsg{Action: gamepad.ActionThemeSelector})
	if next.(Model).screen != screenAppearance {
		t.Fatal("appearance chooser did not open")
	}
}
func TestRootBackExit(t *testing.T) {
	for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
		m := NewModel(config.Default(), "", false, true)
		m.source = source
		if source == library.SourcePlaylists {
			m.screen = screenPlaylists
		}
		next, _ := m.Update(specialKey(tea.KeyEscape))
		m = next.(Model)
		if !m.exitPending || m.exitYes {
			t.Fatal("root back must request exit with NO")
		}
		next, cmd := m.Update(specialKey(tea.KeyEnter))
		m = next.(Model)
		if cmd != nil || m.exitPending || m.source != source {
			t.Fatal("NO must restore root")
		}
	}
}

func TestHelpResizePreservesTop(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 237, 79
	m.openInfo()
	for _, size := range []tea.WindowSizeMsg{{Width: 124, Height: 48}, {Width: 80, Height: 34}, {Width: 237, Height: 79}} {
		next, _ := m.Update(size)
		m = next.(Model)
		if m.infoHelpPage != 0 {
			t.Fatalf("resize skipped top: %d", m.infoHelpPage)
		}
	}
}

func TestHelpAnchorPreservesRowKindAndWrappedLine(t *testing.T) {
	rows := []infoRow{{0, "DISPLAY", true}, {0, "first", false}, {1, "", true}, {1, "NEXT", true}, {1, "line one", false}, {1, "line two", false}, {2, "last", false}}
	for _, start := range []int{0, 1, 2, 3, 4, 5, 6} {
		if got := infoAnchorPosition(rows, infoAnchorAt(rows, start), 1); got != start {
			t.Fatalf("row %d restored as %d", start, got)
		}
	}
	shorter := append(append([]infoRow{}, rows[:5]...), rows[6:]...)
	if got := infoAnchorPosition(shorter, infoAnchorAt(rows, 5), 1); got != 4 {
		t.Fatalf("wrapped line did not clamp: %d", got)
	}
}

func TestAppearanceIndependentSelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.width, m.height = 80, 34
	for _, key := range []tea.KeyPressMsg{specialKey(tea.KeyF4), specialKey(tea.KeyRight), specialKey(tea.KeyDown), specialKey(tea.KeyEnter), specialKey(tea.KeyLeft), specialKey(tea.KeyDown), specialKey(tea.KeyEnter)} {
		next, _ := m.Update(key)
		m = next.(Model)
	}
	saved, err := config.Load(path)
	if err != nil || saved.WindowsBackground != "black" || saved.Theme != "cyan" {
		t.Fatalf("appearance not persisted: %+v %v", saved, err)
	}
	if m.screen != screenAppearance {
		t.Fatal("appearance closed unexpectedly")
	}
	next, _ := m.Update(specialKey(tea.KeyEscape))
	if next.(Model).screen != screenLibrary {
		t.Fatal("appearance did not return")
	}
}

func TestGlobalSectionShortcuts(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	m.setupROM = ""
	m.setupMAME = "unsaved"
	for _, step := range []struct {
		key  rune
		want screenMode
	}{
		{tea.KeyF1, screenInfo}, {tea.KeyF4, screenAppearance}, {tea.KeyF3, screenSetup}, {tea.KeyF9, screenCredits}, {tea.KeyF3, screenSetup}, {tea.KeyF3, screenLibrary},
	} {
		next, _ := m.Update(specialKey(step.key))
		m = next.(Model)
		if m.screen != step.want || len(m.overlayHistory) > 1 {
			t.Fatalf("section %v: screen %v history %v", step.key, m.screen, m.overlayHistory)
		}
		if m.setupROM != "" || m.setupMAME != "unsaved" {
			t.Fatal("setup draft lost")
		}
	}
	m.openInfo()
	m.beginInfoSearch()
	next, _ := m.Update(specialKey(tea.KeyF4))
	m = next.(Model)
	if m.screen != screenInfo || !m.infoSearching {
		t.Fatal("section shortcut escaped search")
	}
}

func TestSectionInputParity(t *testing.T) {
	for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
		for _, origin := range []screenMode{screenLibrary, screenInfo, screenSetup, screenCredits, screenAppearance} {
			for _, step := range []struct {
				msg    tea.Msg
				target screenMode
			}{
				{textKey("i"), screenInfo}, {textKey("s"), screenSetup}, {textKey("o"), screenCredits},
				{specialKey(tea.KeyF1), screenInfo}, {specialKey(tea.KeyF3), screenSetup}, {specialKey(tea.KeyF4), screenAppearance}, {specialKey(tea.KeyF9), screenCredits},
				{GamepadMsg{Action: gamepad.ActionInfo}, screenInfo}, {GamepadMsg{Action: gamepad.ActionAbout}, screenCredits}, {GamepadMsg{Action: gamepad.ActionThemeSelector}, screenAppearance}, {GamepadMsg{Action: gamepad.ActionOpenSetup}, screenSetup},
			} {
				// Arcade Setup intentionally reserves Menu for saving paths.
				// That contextual override is exercised by the controller workflow test.
				if pad, ok := step.msg.(GamepadMsg); ok && origin == screenSetup && pad.Action == gamepad.ActionMenu {
					continue
				}
				m := NewModel(config.Default(), "", false, true)
				m.width, m.height = 124, 48
				m.source, m.screen = source, origin
				m.setupMAME, m.setupROM, m.search = "draft", "", "filter"
				root := screenLibrary
				if source == library.SourcePlaylists {
					m.playlistIndex = -1
					root = screenPlaylists
				}
				want := step.target
				if origin == want {
					want = root
				}
				next, _ := m.Update(step.msg)
				m = next.(Model)
				if m.screen != want || m.setupMAME != "draft" || m.setupROM != "" || m.search != "filter" {
					t.Fatalf("origin=%v input=%v got=%v want=%v", origin, step.msg, m.screen, want)
				}
				if want != root {
					next, _ = m.Update(specialKey(tea.KeyEscape))
					if next.(Model).screen != root {
						t.Fatal("section did not return to source root")
					}
				}
			}
		}
	}
}

func TestSectionLettersRespectTextFocus(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	m.openSetup()
	m.setupEditing = true
	m.setupBuffer = ""
	for _, key := range []string{"i", "s", "o"} {
		next, _ := m.Update(textKey(key))
		m = next.(Model)
	}
	if m.screen != screenSetup || !m.setupEditing || m.setupBuffer != "iso" {
		t.Fatal("section shortcut stole text input")
	}
}

func TestArcadeFilterNotice(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.source = library.SourceArcade
	m.width, m.height = 124, 48
	m.cfg.Arcade.HideJunk = true
	next, cmd := m.Update(textKey("h"))
	m = next.(Model)
	if cmd == nil || m.themeNotice != "ALL GAMES" || m.cfg.Arcade.HideJunk {
		t.Fatal("H did not announce all games")
	}
	oldID := m.themeNoticeID
	next, cmd = m.Update(textKey("h"))
	m = next.(Model)
	if cmd == nil || m.themeNotice != "ARCADE ONLY" || !m.cfg.Arcade.HideJunk {
		t.Fatal("H did not announce arcade only")
	}
	for _, top := range []int{0, 1} {
		if !strings.Contains(ansi.Strip(m.viewWithTopGutter(top).Content), "ARCADE ONLY") {
			t.Fatalf("filter notice not rendered at top=%d", top)
		}
	}
	next, _ = m.Update(themeNoticeExpiredMsg{id: oldID})
	m = next.(Model)
	if m.themeNotice != "ARCADE ONLY" {
		t.Fatal("old timer cleared filter notice")
	}
	next, _ = m.Update(themeNoticeExpiredMsg{id: m.themeNoticeID})
	if next.(Model).themeNotice != "" {
		t.Fatal("filter notice did not expire")
	}
}

func TestAppearanceColumnNavigation(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	m.openAppearance()
	cursors := m.appearanceCursor
	for _, msg := range []tea.Msg{specialKey(tea.KeyRight), specialKey(tea.KeyLeft), specialKey(tea.KeyTab), GamepadMsg{Action: gamepad.ActionView}, GamepadMsg{Action: gamepad.ActionRight}, GamepadMsg{Action: gamepad.ActionLeft}} {
		before := m.appearanceGroup
		next, _ := m.Update(msg)
		m = next.(Model)
		if m.screen != screenAppearance || m.appearanceGroup != 1-before || m.appearanceCursor != cursors {
			t.Fatalf("column navigation changed unexpected state: %v", msg)
		}
	}
}

func TestContextualHelpResumesOperation(t *testing.T) {
	for _, screen := range []screenMode{screenSetup, screenGamePicker, screenGameEditor, screenGameImportPath, screenGameImportPreview, screenPlaylistName, screenPlaylistSave} {
		for _, open := range []tea.Msg{specialKey(tea.KeyF1), GamepadMsg{Action: gamepad.ActionInfo}} {
			m := NewModel(config.Default(), "", false, true)
			m.width, m.height = 124, 48
			m.screen = screen
			m.setupEditing = screen == screenSetup
			m.gameEditing = screen == screenGameEditor
			m.setupBuffer, m.gameBuffer, m.importPattern, m.playlistName = "path draft", "game draft", "import draft", "playlist draft"
			m.importCandidates = []importCandidate{{selected: true}}
			m.importCursor, m.gamePickerCursor, m.playlistCursor = 0, 1, 2
			m.overlayHistory = []screenMode{screenLibrary}
			next, _ := m.Update(open)
			m = next.(Model)
			if !m.contextualHelpActive() {
				t.Fatalf("screen %v: Help did not open", screen)
			}
			next, _ = m.Update(specialKey(tea.KeyF3))
			m = next.(Model)
			if !m.contextualHelpActive() {
				t.Fatal("section switch abandoned nested operation")
			}
			next, _ = m.Update(specialKey(tea.KeyEscape))
			m = next.(Model)
			if m.screen != screen || len(m.overlayHistory) != 1 || m.setupBuffer != "path draft" || m.gameBuffer != "game draft" || m.importPattern != "import draft" || m.playlistName != "playlist draft" || !m.importCandidates[0].selected || m.gamePickerCursor != 1 || m.playlistCursor != 2 || m.setupEditing != (screen == screenSetup) || m.gameEditing != (screen == screenGameEditor) {
				t.Fatalf("screen %v: operation not restored", screen)
			}
		}
	}
}

func TestContextualHelpDoesNotStealImportOrConfirmation(t *testing.T) {
	m := NewModel(config.Default(), "", false, false)
	m.width, m.height = 124, 48
	m.screen = screenGameImportPreview
	m.importCandidates = []importCandidate{{selected: true}}
	next, _ := m.Update(textKey("i"))
	m = next.(Model)
	if !m.importConfirm || m.screen != screenGameImportPreview {
		t.Fatal("I no longer requests import confirmation")
	}
	for _, msg := range []tea.Msg{specialKey(tea.KeyF1), GamepadMsg{Action: gamepad.ActionInfo}} {
		next, _ = m.Update(msg)
		m = next.(Model)
		if !m.importConfirm || m.screen != screenGameImportPreview {
			t.Fatal("Help interrupted confirmation")
		}
	}
}

func TestHelpAppliedFilterLifecycle(t *testing.T) {
	for _, virtual := range []bool{false, true} {
		m := NewModel(config.Default(), "", false, true)
		m.width, m.height = 124, 48
		m.openInfo()
		send := func(msg tea.Msg) { next, _ := m.Update(msg); m = next.(Model) }
		open := func() {
			if virtual {
				send(GamepadMsg{Action: gamepad.ActionSearch})
			} else {
				send(textKey("/"))
			}
		}
		apply := func() {
			if virtual {
				send(GamepadMsg{Action: gamepad.ActionMenu})
			} else {
				send(specialKey(tea.KeyEnter))
			}
		}
		open()
		send(tea.PasteMsg{Content: "playlist"})
		apply()
		if m.infoSearching || m.virtualSearch || m.infoQuery != "playlist" || m.infoHelpPage != 0 {
			t.Fatal("filter not applied")
		}
		w, h := m.infoGeometry()
		rows := m.infoRows(w-6, m.infoQuery)
		if len(rows) == 0 || len(rows) >= len(m.infoRows(w-6, "")) {
			t.Fatal("expected subset")
		}
		send(specialKey(tea.KeyEnd))
		if m.infoHelpPage != infoPageStart(len(rows), len(rows), m.infoCapacity(w, h)) {
			t.Fatal("filtered scrolling not clamped")
		}
		origin := m.infoPageAnchor()
		open()
		if m.infoQuery != "playlist" {
			t.Fatal("applied query not restored")
		}
		m.infoQuery = "no-such-shortcut-xyz"
		send(tea.WindowSizeMsg{Width: 80, Height: 34})
		if virtual {
			send(GamepadMsg{Action: gamepad.ActionBack})
		} else {
			send(specialKey(tea.KeyEscape))
		}
		if m.infoQuery != "playlist" || m.infoHelpPage != m.infoRestorePage(origin) {
			t.Fatal("cancel lost filter or anchor")
		}
		open()
		m.infoQuery = ""
		apply()
		if m.infoQuery != "" || m.infoHelpPage != 0 {
			t.Fatal("clear did not restore reference")
		}
		open()
		m.infoQuery = "no-such-shortcut-xyz"
		apply()
		if !strings.Contains(ansi.Strip(m.renderInfo(80, 20)), "No matching shortcuts") {
			t.Fatal("missing empty result state")
		}
		send(specialKey(tea.KeyEscape))
		if m.screen != screenInfo || m.infoQuery != "" {
			t.Fatal("first Back must clear Help search")
		}
		send(specialKey(tea.KeyEscape))
		m.openInfo()
		if m.infoQuery != "" || m.infoHelpPage != 0 {
			t.Fatal("new Help session retained filter")
		}
	}
}
