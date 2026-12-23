package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
	"github.com/magik23/marchine/internal/mame"
)

func TestCategoryRefreshKeepsValidSelection(t *testing.T) {
	for _, keep := range []bool{true, false} {
		m := NewModel(config.Default(), "", false, true)
		m.width, m.height = minTerminalWidth, minTerminalHeight
		m.openCategories()
		for i, category := range m.filters() {
			if category == "SHMUPS" {
				m.categoryCursor = i
			}
		}
		games := []library.Game{{ID: "mame:a", Category: "ACTION", Source: library.SourceArcade}}
		if keep {
			games = append(games, library.Game{ID: "mame:b", Category: "SHMUPS", Source: library.SourceArcade})
		}
		next, _ := m.Update(arcadeLoadedMsg{Result: mame.Result{Games: games}})
		m = next.(Model)
		next, _ = m.Update(specialKey(tea.KeyEnter))
		m = next.(Model)
		want := filterArcade
		if keep {
			want = "SHMUPS"
		}
		if m.activeFilter() != want || m.screen != screenLibrary {
			t.Fatalf("keep=%t filter=%s screen=%d", keep, m.activeFilter(), m.screen)
		}
	}
}

func TestCategoryDispatchClampsStaleCursor(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.openCategories()
	m.categoryCursor = 1000
	next, _ := m.updateCategories(specialKey(tea.KeyEnter))
	if next.(Model).screen != screenLibrary {
		t.Fatal("stale category cursor prevented selection")
	}
}

func TestControllerCannotChangePendingPlaylistRemovalTarget(t *testing.T) {
	m := playlistTestModel(t)
	m.source, m.screen, m.playlistIndex = library.SourcePlaylists, screenLibrary, 0
	m.cfg.Playlists = []config.PlaylistConfig{{Name: "Favorites", Items: []config.PlaylistItem{
		{ID: m.games[0].ID, Name: m.games[0].Name},
		{ID: m.games[1].ID, Name: m.games[1].Name},
	}}}
	m = playlistKey(m, "d")
	if !m.playlistRemovePending {
		t.Fatal("removal prompt not opened")
	}
	for _, action := range []gamepad.Action{gamepad.ActionDown, gamepad.ActionNextLetter, gamepad.ActionConfirm} {
		next, _ := m.Update(GamepadMsg{Action: action})
		m = next.(Model)
		if !m.playlistRemovePending || m.cursor != 0 || m.letterJump != "" {
			t.Fatalf("controller changed removal target: %v", action)
		}
	}
	next, _ := m.Update(GamepadMsg{Action: gamepad.ActionBack})
	if next.(Model).playlistRemovePending {
		t.Fatal("controller B did not cancel")
	}
}

func TestControllerPlaylistSaveRespectsMinimumGrid(t *testing.T) {
	m := playlistTestModel(t)
	m.source = library.SourceGames
	m.cfg.Playlists = []config.PlaylistConfig{{Name: "Favorites"}}
	m.width = minTerminalWidth - 1
	next, _ := m.Update(GamepadMsg{Action: gamepad.ActionSaveToPlaylist})
	if next.(Model).screen != screenLibrary {
		t.Fatal("controller opened playlist picker beneath resize warning")
	}
}

func TestSteamManualLaunchIsImportDuplicate(t *testing.T) {
	uri := config.GameConfig{Command: "steam://rungameid/123"}
	manual := config.GameConfig{Command: "steam", Args: []string{"-applaunch", "123"}}
	if gameImportKey(uri) != gameImportKey(manual) {
		t.Fatal("equivalent Steam launches have different import identity")
	}
	manual.Args = append(manual.Args, "-windowed")
	if gameImportKey(uri) == gameImportKey(manual) {
		t.Fatal("custom Steam arguments were incorrectly discarded")
	}
}

func TestInvalidExternalCatVerWarningIsVisible(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.status = "EXTERNAL CATVER INVALID — USING BUNDLED METADATA"
	if !detailStatusVisible(m.status) {
		t.Fatal("metadata fallback warning not reserved")
	}
	if !strings.Contains(m.renderDetail(66, 48), "EXTERNAL CATVER INVALID") {
		t.Fatal("metadata fallback warning not rendered")
	}
}
