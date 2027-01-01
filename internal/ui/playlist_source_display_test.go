package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
)

func TestPlaylistListOmitsSourceLabelsButDetailShowsSource(t *testing.T) {
	m := playlistTestModel(t)
	m.cfg.Playlists = []config.PlaylistConfig{{
		Name: "Favorites",
		Items: []config.PlaylistItem{
			{ID: "mame:mslug"},
			{ID: m.games[0].ID},
		},
	}}
	m.source = library.SourcePlaylists
	m.screen = screenLibrary
	m.playlistIndex = 0

	items := m.filtered()
	if len(items) != 2 || items[0].Source != library.SourceArcade || items[1].Source != library.SourceGames {
		t.Fatalf("expected one arcade and one native game in playlist, got %#v", items)
	}

	list := ansi.Strip(m.renderList(78, 22))
	for _, game := range items {
		if !strings.Contains(list, game.Name) {
			t.Fatalf("playlist list lost game title %q: %q", game.Name, list)
		}
	}
	for _, unwanted := range []string{"[ARCADE]", "[GAMES]", "SOURCE:"} {
		if strings.Contains(list, unwanted) {
			t.Fatalf("playlist list retained source label %q: %q", unwanted, list)
		}
	}

	for i, want := range []string{"SOURCE: ARCADE", "SOURCE: GAMES"} {
		m.cursor = i
		detail := ansi.Strip(m.renderDetail(66, 48))
		if !strings.Contains(detail, want) {
			t.Fatalf("selected game detail missing %q: %q", want, detail)
		}
	}

	m.source = library.SourceArcade
	m.cursor = 0
	arcadeDetail := ansi.Strip(m.renderDetail(66, 48))
	if strings.Contains(arcadeDetail, "SOURCE:") {
		t.Fatal("source label should only appear when viewing mixed playlists")
	}
}

func TestPlaylistMixedMetadataColumns(t *testing.T) {
	m := playlistTestModel(t)
	m.arcade = []library.Game{{ID: "mame:test", Name: "Arcade title", Source: library.SourceArcade, Year: "1984", Manufacturer: "Arcade maker", Category: "SPORTS"}}
	m.games = []library.Game{{ID: "game:test", Name: "PC title", Source: library.SourceGames, PCMetadata: &library.PCMetadata{Year: "2024", Developer: "PC studio"}, PCCategories: []string{"SHMUPS", "SHOOTER"}}}
	m.cfg.Playlists = []config.PlaylistConfig{{Name: "Mixed", Items: []config.PlaylistItem{{ID: "game:test"}, {ID: "mame:test"}, {ID: "game:missing", Name: "Missing PC"}, {ID: "mame:missing", Name: "Missing arcade"}}}}
	m.source, m.screen, m.playlistIndex = library.SourcePlaylists, screenLibrary, 0
	items := m.filtered()
	if len(items) != 4 || items[0].ID != "game:test" || items[1].ID != "mame:test" {
		t.Fatalf("playlist order changed: %#v", items)
	}
	for _, width := range []int{119, 120, 180} {
		cols := libraryListColumns(width, m.source)
		header := libraryListRow(cols, library.Game{}, m.source, "", true)
		if strings.Contains(header, "COMPANY") != (width >= 120) {
			t.Fatalf("width %d: unexpected header %q", width, header)
		}
		for i, game := range items {
			row := libraryListRow(cols, game, m.source, "  ", false)
			if ansi.StringWidth(row) != width {
				t.Fatalf("width %d: malformed row %q", width, row)
			}
			if i >= 2 || width < 120 {
				if strings.TrimSpace(row) != game.Name {
					t.Fatalf("unexpected metadata: %q", row)
				}
				continue
			}
			want := []string{"2024", "PC studio", "SHMUPS, SHOOTER"}
			if i == 1 {
				want = []string{"1984", "Arcade maker", "SPORTS"}
			}
			for _, value := range want {
				if !strings.Contains(row, value) {
					t.Fatalf("missing %q in %q", value, row)
				}
			}
		}
	}
	plain := ansi.Strip(m.renderList(182, 22))
	for _, want := range []string{"COMPANY", "PC studio", "Arcade maker", "Missing PC [UNAVAILABLE]", "Missing arcade [UNAVAILABLE]"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("rendered playlist missing %q", want)
		}
	}
}
