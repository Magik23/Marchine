package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
	"strings"
	"testing"
)

func TestLibrarySearchTransaction(t *testing.T) {
	for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
		for _, virtual := range []bool{false, true} {
			m := NewModel(config.Default(), "", false, true)
			m.width, m.height = 150, 60
			m.loading = false
			m.arcade = []library.Game{{ID: "mame:a", Name: "Cave Alpha", Source: library.SourceArcade}, {ID: "mame:b", Name: "Cave Beta", Source: library.SourceArcade}}
			m.games = []library.Game{{ID: "game:a", Name: "Cave Alpha", Source: library.SourceGames}, {ID: "game:b", Name: "Cave Beta", Source: library.SourceGames}}
			m.cfg.Playlists = []config.PlaylistConfig{{Name: "Test", Items: []config.PlaylistItem{{ID: "mame:a"}, {ID: "mame:b"}}}}
			m.source = source
			if source == library.SourcePlaylists {
				m.playlistIndex = 0
			}
			m.search = "Cave"
			m.cursor = 1
			send := func(msg tea.Msg) { next, _ := m.Update(msg); m = next.(Model) }
			open := func() {
				if virtual {
					send(GamepadMsg{Action: gamepad.ActionSearch})
				} else {
					send(textKey("/"))
				}
			}
			open()
			send(textKey(" Alpha"))
			if len(m.filtered()) != 1 {
				t.Fatalf("%s: no live preview", source)
			}
			if virtual {
				send(GamepadMsg{Action: gamepad.ActionBack})
			} else {
				send(specialKey(tea.KeyEscape))
			}
			if m.search != "Cave" || m.cursor != 1 || m.searchMode || m.virtualSearch {
				t.Fatalf("%s: cancellation failed", source)
			}
			open()
			send(textKey(" Alpha"))
			if virtual {
				send(GamepadMsg{Action: gamepad.ActionMenu})
			} else {
				send(specialKey(tea.KeyEnter))
			}
			if m.search != "Cave Alpha" || m.searchMode || m.virtualSearch || len(m.filtered()) != 1 {
				t.Fatalf("%s: acceptance failed", source)
			}
		}
	}
}

func TestFloatingSearchKeepsArtwork(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.source = library.SourceArcade
	m.loading = false
	m.width, m.height = 220, 65
	m.arcade = []library.Game{{ID: "mame:a", Name: "Test Arcade", Source: library.SourceArcade}}
	for _, top := range []int{0, 1} {
		before := ansi.Strip(m.viewWithTopGutter(top).Content)
		draft := m
		draft.openVirtualSearch()
		draft.search = "no matching game"
		after := ansi.Strip(draft.viewWithTopGutter(top).Content)
		for _, line := range fightstickPlainLines() {
			if !strings.Contains(before, line) || !strings.Contains(after, line) {
				t.Fatal("floating search removed artwork outside overlay")
			}
		}
		if !strings.Contains(after, "SEARCH GAMES") || !strings.Contains(after, "MENU APPLY") || strings.Contains(after, "A Type") {
			t.Fatal("missing floating keyboard or redundant hint")
		}
	}
}

func TestSearchExclusiveFocusAndApplyKey(t *testing.T) {
	for _, screen := range []screenMode{screenLibrary, screenInfo} {
		for _, virtual := range []bool{false, true} {
			m := NewModel(config.Default(), "", false, true)
			m.width, m.height = 124, 48
			m.screen = screen
			m.source = library.SourceGames
			m.games = []library.Game{{ID: "game:a", Name: "Alpha", Source: library.SourceGames}, {ID: "game:b", Name: "Beta", Source: library.SourceGames}}
			send := func(msg tea.Msg) { next, _ := m.Update(msg); m = next.(Model) }
			if virtual {
				send(GamepadMsg{Action: gamepad.ActionSearch})
			} else {
				send(textKey("/"))
			}
			cursor, page := m.cursor, m.infoHelpPage
			for _, key := range []rune{tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown, tea.KeyHome, tea.KeyEnd} {
				send(specialKey(key))
			}
			for _, action := range []gamepad.Action{gamepad.ActionPreviousLetter, gamepad.ActionNextLetter} {
				send(GamepadMsg{Action: action})
			}
			if m.cursor != cursor || m.infoHelpPage != page || m.search != "" || m.infoQuery != "" {
				t.Fatal("navigation escaped search focus")
			}
			if virtual {
				send(GamepadMsg{Action: gamepad.ActionUp}) // A wraps to SPACE
				for i := 0; i < 3; i++ {
					send(GamepadMsg{Action: gamepad.ActionRight})
				}
				if virtualKeys[m.virtualKey] != "APPLY" {
					t.Fatal("action row unreachable")
				}
				send(GamepadMsg{Action: gamepad.ActionConfirm})
			} else {
				send(specialKey(tea.KeyEnter))
			}
			if m.searchMode || m.infoSearching || m.virtualSearch {
				t.Fatal("apply did not close search")
			}
		}
	}
}

func TestVirtualKeyboardPolish(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	for _, width := range []int{50, 60, 70} {
		for i := range virtualKeys {
			m.virtualKey = i
			lines := strings.Split(ansi.Strip(m.renderVirtualKeyboard(width)), "\n")
			if len(lines) != 8 || len([]rune(lines[7])) != width {
				t.Fatalf("unexpected keyboard geometry at %d: %q", width, lines)
			}
			if !strings.Contains(lines[4], ",") || !strings.Contains(lines[4], "\"") || !strings.Contains(lines[4], "*") {
				t.Fatal("missing punctuation")
			}
			if !strings.HasPrefix(lines[7], " SPACE    DEL ") || !strings.HasSuffix(lines[7], " CLEAR    APPLY ") {
				t.Fatal("action groups not aligned")
			}
		}
	}
}

func TestSearchIsOnlyFloating(t *testing.T) {
	for _, screen := range []screenMode{screenLibrary, screenInfo} {
		for _, width := range []int{80, 124, 220} {
			m := NewModel(config.Default(), "", false, true)
			m.screen, m.width, m.height = screen, width, 48
			m.loading = false
			m.source = library.SourceGames
			m.games = []library.Game{{ID: "game:a", Name: "Cave Alpha", Source: library.SourceGames}}
			idle := ansi.Strip(m.View().Content)
			if strings.Contains(idle, "Search games") || strings.Contains(idle, "Search Help") {
				t.Fatal("permanent search field survived")
			}
			next, _ := m.Update(textKey("/"))
			m = next.(Model)
			box := ansi.Strip(m.renderSearchBox(width - 2))
			title := "SEARCH GAMES"
			if screen == screenInfo {
				title = "SEARCH HELP"
			}
			if !strings.Contains(ansi.Strip(m.View().Content), title) || strings.Contains(box, "APPLY") {
				t.Fatal("physical search is not a compact floating input")
			}
			next, _ = m.Update(specialKey(tea.KeyEscape))
			m = next.(Model)
			if !m.openVirtualSearch() || !strings.Contains(ansi.Strip(m.renderSearchBox(width-2)), "APPLY") {
				t.Fatal("controller keyboard missing")
			}
		}
	}
	m := NewModel(config.Default(), "", false, true)
	m.loading = false
	m.search = "Cave"
	if got := ansi.Strip(m.renderSourceTabsCount(122, 32)); !strings.Contains(got, "SEARCH · Cave · 32 MATCHES") {
		t.Fatalf("missing filter indicator: %q", got)
	}
	m.letterJump = "A"
	if got := ansi.Strip(m.renderSourceTabsCount(122, 32)); !strings.Contains(got, "INDEX · A") {
		t.Fatalf("missing index indicator: %q", got)
	}
}
