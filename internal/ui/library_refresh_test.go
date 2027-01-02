package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	gm "github.com/magik23/marchine/internal/gamemetadata"
	"github.com/magik23/marchine/internal/library"
	"github.com/magik23/marchine/internal/mame"
)

func refreshTestModel(t *testing.T) Model {
	t.Helper()
	cfg := config.Default()
	cfg.StartupSource = "games"
	cfg.Games = []config.GameConfig{{ID: "a", Name: "PC Game", Command: "pc.exe"}}
	cfg.Playlists = []config.PlaylistConfig{{Name: "Mixed", Items: []config.PlaylistItem{
		{ID: "mame:arc", Name: "Arcade"},
		{ID: "game:a", Name: "PC Game"},
	}}}
	m := NewModel(cfg, filepath.Join(t.TempDir(), "config.toml"), false, false)
	m.width, m.height = 150, 48
	return m
}

func refreshKey() tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: 'r', Text: "r"})
}

func refreshMetadataResult(m Model, developer string) gameMetadataLoadedMsg {
	return gameMetadataLoadedMsg{
		generation: m.gameMetadataGeneration,
		records:    map[string]gm.Record{"game:a": {ID: "Q1", Developers: []string{developer}}},
	}
}

func TestGamesRefreshAutomaticAndManual(t *testing.T) {
	m := refreshTestModel(t)
	if !m.gameMetadataLoading || m.libraryLoadingLabel() != "INDEXING GAMES…" || m.Init() == nil {
		t.Fatal("automatic GAMES metadata lookup or source feedback missing")
	}
	// Complete the initial lookup without touching the host or launching MAME.
	next, cmd := m.Update(refreshMetadataResult(m, "Old developer"))
	m = next.(Model)
	if cmd != nil || m.gameMetadataLoading || m.themeNotice != "" {
		t.Fatal("automatic lookup must not claim manual refresh")
	}
	if m.games[0].PCMetadata == nil {
		t.Fatal("initial metadata not applied")
	}
	m.loading = false
	oldGeneration := m.gameMetadataGeneration
	next, cmd = m.Update(refreshKey())
	m = next.(Model)
	if cmd == nil || !m.gameMetadataLoading || m.loading ||
		m.gameMetadataGeneration == oldGeneration || m.libraryLoadingLabel() != "REFRESHING GAMES…" {
		t.Fatal("GAMES refresh did not exclusively start metadata lookup")
	}
	if m.games[0].PCMetadata.Developer != "Old developer" {
		t.Fatal("refresh removed visible metadata before replacement")
	}
	next, cmd = m.Update(refreshKey())
	m = next.(Model)
	if cmd != nil || m.status != "GAMES REFRESH ALREADY IN PROGRESS" {
		t.Fatal("duplicate refresh started another lookup")
	}
	next, cmd = m.Update(gameMetadataLoadedMsg{generation: oldGeneration})
	m = next.(Model)
	if cmd != nil || !m.gameMetadataLoading {
		t.Fatal("obsolete completion cleared active refresh")
	}
	next, cmd = m.Update(refreshMetadataResult(m, "New developer"))
	m = next.(Model)
	if cmd == nil || m.themeNotice != "GAMES REFRESHED" || m.gameMetadataLoading ||
		m.games[0].PCMetadata.Developer != "New developer" || m.games[0].ID != "game:a" {
		t.Fatalf("incorrect completion: %q %+v", m.themeNotice, m.games)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "GAMES REFRESHED") {
		t.Fatal("success notice not rendered")
	}
	if _, err := os.Stat(m.configPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("metadata refresh wrote config")
	}
	// A failing lookup must preserve previous metadata, not report success.
	next, _ = m.Update(refreshKey())
	m = next.(Model)
	next, cmd = m.Update(gameMetadataLoadedMsg{generation: m.gameMetadataGeneration, err: errors.New("catalogue unavailable")})
	m = next.(Model)
	if cmd == nil || m.themeNotice != "GAMES REFRESH FAILED" ||
		m.games[0].PCMetadata == nil || m.games[0].PCMetadata.Developer != "New developer" {
		t.Fatalf("failed lookup lost metadata or claimed success: %q", m.themeNotice)
	}
}

func TestMixedPlaylistRefreshBothSources(t *testing.T) {
	for _, sub := range []struct {
		name          string
		gamesFirst    bool
		arcadeFailure bool
	}{
		{"arcade first", false, false},
		{"games first", true, false},
		{"arcade cached fallback", false, true},
		{"games first then fallback", true, true},
	} {
		t.Run(sub.name, func(t *testing.T) {
			m := refreshTestModel(t)
			m.loading = false
			m.gameMetadataLoading = false
			m.source, m.screen, m.playlistIndex = library.SourcePlaylists, screenLibrary, 0
			m.search = "PC Game" // Hidden/unavailable ARCADE entries still count.
			next, cmd := m.Update(refreshKey())
			m = next.(Model)
			if cmd == nil || m.playlistRefreshPending != refreshArcade|refreshGames ||
				!m.gameMetadataLoading || !m.loading || m.libraryLoadingLabel() != "REFRESHING PLAYLIST…" {
				t.Fatal("mixed playlist did not request both sources")
			}
			if batch, ok := cmd().(tea.BatchMsg); !ok || len(batch) != 2 {
				t.Fatal("mixed playlist must schedule exactly two commands")
			}
			next, cmd = m.Update(refreshKey())
			m = next.(Model)
			if cmd != nil {
				t.Fatal("duplicate playlist refresh started additional work")
			}
			a := arcadeLoadedMsg{Refresh: true, Result: mame.Result{Games: []library.Game{
				{ID: "mame:arc", Name: "Arcade", ROM: "arc", Source: library.SourceArcade},
			}}}
			if sub.arcadeFailure {
				a.Result.FromCache = true
				a.Result.Warning = "ROM DIRECTORY UNAVAILABLE — SAVED LIBRARY KEPT"
			}
			g := refreshMetadataResult(m, "Developer")
			var first, last tea.Msg = a, g
			if sub.gamesFirst {
				first, last = g, a
			}
			next, cmd = m.Update(first)
			m = next.(Model)
			if (cmd != nil) != (sub.arcadeFailure && !sub.gamesFirst) || m.themeNotice != "" || m.playlistRefreshPending == 0 {
				t.Fatal("completed playlist before both sources finished")
			}
			next, cmd = m.Update(last)
			m = next.(Model)
			want := "PLAYLIST REFRESHED"
			if sub.arcadeFailure {
				want = "PLAYLIST REFRESH INCOMPLETE"
			}
			if cmd == nil || m.themeNotice != want || m.playlistRefreshPending != 0 ||
				m.loading || m.gameMetadataLoading {
				t.Fatalf("incorrect aggregate completion: %q pending=%d", m.themeNotice, m.playlistRefreshPending)
			}
			if got := m.playlistGames(); len(got) != 2 || got[1].PCMetadata == nil {
				t.Fatal("playlist failed to inherit updated source metadata")
			}
		})
	}
}

func TestSingleSourcePlaylistAndSetupRefresh(t *testing.T) {
	for _, source := range []refreshSources{refreshArcade, refreshGames} {
		m := refreshTestModel(t)
		m.loading, m.gameMetadataLoading = false, false
		m.source, m.playlistIndex = library.SourcePlaylists, 0
		if source == refreshArcade {
			m.cfg.Playlists[0].Items = m.cfg.Playlists[0].Items[:1]
		} else {
			m.cfg.Playlists[0].Items = m.cfg.Playlists[0].Items[1:]
		}
		next, cmd := m.Update(refreshKey())
		m = next.(Model)
		if cmd == nil || m.playlistRefreshPending != source ||
			m.loading != (source == refreshArcade) || m.gameMetadataLoading != (source == refreshGames) {
			t.Fatalf("unexpected playlist source request %d", source)
		}
	}
	m := refreshTestModel(t)
	m.loading, m.gameMetadataLoading = false, false
	m.openPlaylistManager()
	next, cmd := m.Update(refreshKey())
	m = next.(Model)
	if cmd != nil || m.screen != screenPlaylistName || m.loading || m.gameMetadataLoading {
		t.Fatal("playlist manager R no longer renames")
	}
	m = refreshTestModel(t)
	m.loading, m.gameMetadataLoading = false, false
	m.openSetup()
	next, cmd = m.Update(refreshKey())
	m = next.(Model)
	if cmd == nil || !m.loading || m.gameMetadataLoading {
		t.Fatal("Arcade Setup must always refresh ARCADE")
	}
}

func TestRefreshFeedbackAndObsoleteGameEdit(t *testing.T) {
	m := refreshTestModel(t)
	m.loading, m.gameMetadataLoading = false, false
	footer := ansi.Strip(m.renderFooter(180))
	if !strings.Contains(footer, "R REFRESH") {
		t.Fatalf("wide keyboard footer missing refresh: %q", footer)
	}
	m.controllerHints = true
	if strings.Contains(ansi.Strip(m.renderFooter(180)), "REFRESH") {
		t.Fatal("controller footer advertises unavailable library refresh binding")
	}
	m.controllerHints = false
	found := false
	for _, entry := range m.infoDirectory() {
		if strings.Contains(entry.detail, "GAMES metadata") && strings.Contains(entry.detail, "open playlist sources") {
			found = true
		}
	}
	if !found {
		t.Fatal("HELP missing source-aware refresh")
	}
	next, _ := m.Update(refreshKey())
	m = next.(Model)
	obsolete := refreshMetadataResult(m, "Obsolete")
	m.reloadGames() // A new save generation replaces the manual request.
	next, cmd := m.Update(obsolete)
	m = next.(Model)
	if cmd != nil || !m.gameMetadataLoading || m.games[0].PCMetadata != nil {
		t.Fatal("old manual refresh interfered with automatic edit lookup")
	}
	next, cmd = m.Update(refreshMetadataResult(m, "Current"))
	m = next.(Model)
	if cmd != nil || m.gameMetadataLoading || m.gameMetadataRefreshing ||
		m.themeNotice == "GAMES REFRESHED" || m.games[0].PCMetadata.Developer != "Current" {
		t.Fatal("new automatic lookup did not supersede manual request")
	}
}

func TestMixedPlaylistGamesFailureAndDisabledArcade(t *testing.T) {
	m := refreshTestModel(t)
	m.loading, m.gameMetadataLoading = false, false
	m.source, m.playlistIndex = library.SourcePlaylists, 0
	next, _ := m.Update(refreshKey())
	m = next.(Model)
	next, cmd := m.Update(gameMetadataLoadedMsg{generation: m.gameMetadataGeneration, err: errors.New("bad catalogue")})
	m = next.(Model)
	if cmd != nil || m.themeNotice != "" || m.playlistRefreshPending != refreshArcade {
		t.Fatal("PC failure must wait for the other source")
	}
	next, cmd = m.Update(arcadeLoadedMsg{Refresh: true})
	m = next.(Model)
	if cmd == nil || m.themeNotice != "PLAYLIST REFRESH INCOMPLETE" || !strings.Contains(m.status, "bad catalogue") {
		t.Fatal("successful ARCADE refresh hid PC failure")
	}
	m = refreshTestModel(t)
	m.loading, m.gameMetadataLoading = false, false
	m.cfg.Arcade.Enabled = false
	m.source, m.playlistIndex = library.SourcePlaylists, 0
	next, cmd = m.Update(refreshKey())
	m = next.(Model)
	if cmd == nil || m.loading || m.playlistRefreshPending != refreshGames {
		t.Fatal("disabled ARCADE should not prevent PC metadata refresh")
	}
	next, cmd = m.Update(refreshMetadataResult(m, "Developer"))
	m = next.(Model)
	if cmd == nil || m.themeNotice != "PLAYLIST REFRESH INCOMPLETE" || m.status != "ARCADE REFRESH DISABLED" {
		t.Fatal("disabled source must be reported as incomplete")
	}
}
