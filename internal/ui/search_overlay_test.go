package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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
		if !strings.Contains(after, "no matching game▌") || !strings.Contains(after, "MENU APPLY") || strings.Contains(after, "A Type") {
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
	m.virtualSearch = true
	for _, symbols := range []bool{false, true} {
		for _, upper := range []bool{false, true} {
			m.virtualSymbols, m.virtualUpper = symbols, upper
			keys, starts := m.virtualLayout()
			for i := range keys {
				m.virtualKey = i
				lines := strings.Split(ansi.Strip(m.renderVirtualKeyboard()), "\n")
				if len(lines) != 8 || lipgloss.Width(lines[7]) != 40 || lipgloss.Width(lines[6]) != 40 {
					t.Fatalf("unexpected keyboard geometry: %q", lines)
				}
				for r := 0; r < 5; r++ {
					if lipgloss.Width(lines[r]) != 4*(starts[r+1]-starts[r]) {
						t.Fatalf("unexpected character spacing: %q", lines[r])
					}
					for j := starts[r]; j < starts[r+1]; j++ {
						if !strings.Contains(lines[r], " "+m.virtualLabel(keys[j])+" ") {
							t.Fatalf("missing key %q", keys[j])
						}
					}
				}
				if !strings.HasPrefix(lines[7], " SPACE    DEL ") || !strings.HasSuffix(lines[7], " CLEAR    APPLY ") {
					t.Fatal("action groups not aligned")
				}
				if box := m.renderVirtualKeyboardBox(); lipgloss.Width(box) != 46 || lipgloss.Height(box) != 12 {
					t.Fatal("keyboard box dimensions changed")
				}
			}
		}
	}
}

func TestSharedFixedSearch(t *testing.T) {
	for _, screen := range []screenMode{screenLibrary, screenInfo} {
		for _, geometry := range [][2]int{{80, 34}, {80, 48}, {124, 48}, {220, 65}, {80, 100}} {
			for _, top := range []int{0, 1} {
				m := NewModel(config.Default(), "", false, true)
				m.screen, m.width, m.height = screen, geometry[0], geometry[1]
				m.loading = false
				m.source = library.SourceGames
				placeholder := "Search games"
				if screen == screenInfo {
					placeholder = "Search Help"
				}
				render := func(m Model) string { return ansi.Strip(m.viewWithTopGutter(top).Content) }
				if !strings.Contains(render(m), placeholder) {
					t.Fatal("missing fixed field")
				}
				next, _ := m.Update(textKey("/"))
				physical := next.(Model)
				next, _ = physical.Update(textKey("a"))
				physical = next.(Model)
				virtual := m
				if !virtual.openVirtualSearch() {
					t.Fatal("keyboard unavailable")
				}
				next, _ = virtual.Update(GamepadMsg{Action: gamepad.ActionConfirm})
				virtual = next.(Model)
				fieldLine := func(view string) int {
					for i, line := range strings.Split(view, "\n") {
						if strings.Contains(line, "a▌") {
							return i
						}
					}
					return -1
				}
				pv, vv := render(physical), render(virtual)
				if fieldLine(pv) < 0 || fieldLine(pv) != fieldLine(vv) || strings.Count(vv, "a▌") != 1 {
					t.Fatalf("fixed field obscured or duplicated at %v screen %v top %d", geometry, screen, top)
				}
				if strings.Contains(pv, " CLEAR    APPLY ") || !strings.Contains(vv, " CLEAR    APPLY ") {
					t.Fatal("wrong input surface")
				}
				next, _ = physical.Update(specialKey(tea.KeyEnter))
				physical = next.(Model)
				next, _ = virtual.Update(GamepadMsg{Action: gamepad.ActionMenu})
				virtual = next.(Model)
				if render(physical) != render(virtual) {
					t.Fatal("accepted search differs by input device")
				}
				next, _ = virtual.Update(GamepadMsg{Action: gamepad.ActionBack})
				virtual = next.(Model)
				if virtual.screen != screen || virtual.search != "" || virtual.infoQuery != "" {
					t.Fatal("Back did not clear filter first")
				}
			}
		}
	}
}

func TestFixedSearchIndicatorsAndHelpFooter(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.loading = false
	m.search = "Cave"
	if got := ansi.Strip(m.renderSourceTabsCount(122, 32)); strings.Contains(got, "Cave") || !strings.Contains(got, "32 MATCHES") {
		t.Fatalf("unexpected counter: %q", got)
	}
	m.letterJump = "A"
	if !strings.Contains(ansi.Strip(m.renderSearch(122)), "INDEX · A") {
		t.Fatal("missing letter index")
	}
	if !strings.HasPrefix(ansi.Strip(m.renderInfoFooter(122)), "↑↓ SCROLL") {
		t.Fatal("Help must advertise scrolling first")
	}
}
