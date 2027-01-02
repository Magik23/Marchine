package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/magik23/marchine/internal/library"
)

type refreshSources uint8

const (
	refreshArcade refreshSources = 1 << iota
	refreshGames
)

// Keep the existing refresh_arcade binding ID (and user overrides). In a
// library it now acts on the current source; Arcade Setup still rescans MAME.
func (m *Model) refreshLibrary() tea.Cmd {
	switch m.source {
	case library.SourceGames:
		return m.refreshGamesMetadata()
	case library.SourcePlaylists:
		return m.refreshOpenPlaylist()
	default:
		return m.refreshArcadeLibrary()
	}
}

func (m *Model) refreshArcadeLibrary() tea.Cmd {
	if m.demo {
		m.setStatus("DEMO MODE · REFRESH DISABLED")
		return nil
	}
	if m.loading {
		m.setStatus("ARCADE REFRESH ALREADY IN PROGRESS")
		return nil
	}
	if !m.cfg.Arcade.Enabled {
		m.setStatus("ARCADE REFRESH DISABLED")
		return nil
	}
	m.loading = true
	m.arcadeRefreshing = true
	m.setStatus("REFRESHING ARCADE LIBRARY…")
	return m.loadArcadeCmd(true)
}

// A refresh only re-resolves metadata for the saved in-memory game entries.
// It does not rediscover, remove or rewrite installed games or preferences.
func (m *Model) refreshGamesMetadata() tea.Cmd {
	if m.demo {
		m.setStatus("DEMO MODE · REFRESH DISABLED")
		return nil
	}
	if m.gameMetadataLoading {
		m.setStatus("GAMES REFRESH ALREADY IN PROGRESS")
		return nil
	}
	if len(m.games) == 0 {
		m.setStatus("NO GAMES TO REFRESH")
		return m.showTemporaryNotice(m.status)
	}
	m.gameMetadataGeneration++
	m.gameMetadataLoading = true
	m.gameMetadataRefreshing = true
	m.setStatus("REFRESHING GAMES METADATA…")
	return m.gameMetadataCmd()
}

func (m Model) openPlaylistRefreshSources() refreshSources {
	if m.playlistIndex < 0 || m.playlistIndex >= len(m.cfg.Playlists) {
		return 0
	}
	var sources refreshSources
	// Use stored IDs, not the filtered/available rows: disconnected ROMs and
	// searches must not prevent refreshing a source represented in the list.
	for _, entry := range m.cfg.Playlists[m.playlistIndex].Items {
		if strings.HasPrefix(entry.ID, "mame:") {
			sources |= refreshArcade
		} else {
			sources |= refreshGames
		}
	}
	return sources
}

func (m *Model) refreshOpenPlaylist() tea.Cmd {
	if m.demo {
		m.setStatus("DEMO MODE · REFRESH DISABLED")
		return nil
	}
	sources := m.openPlaylistRefreshSources()
	if sources == 0 {
		m.setStatus("NO PLAYLIST GAMES TO REFRESH")
		return m.showTemporaryNotice(m.status)
	}
	// No configured PC games means there is no catalogue request to run.
	if len(m.games) == 0 {
		sources &^= refreshGames
	}
	if sources == 0 {
		m.setStatus("NO GAMES TO REFRESH")
		return m.showTemporaryNotice(m.status)
	}
	if m.playlistRefreshPending != 0 ||
		(sources&refreshArcade != 0 && m.loading) ||
		(sources&refreshGames != 0 && m.gameMetadataLoading) {
		m.setStatus("PLAYLIST REFRESH ALREADY IN PROGRESS")
		return nil
	}
	if sources&refreshArcade != 0 && !m.cfg.Arcade.Enabled {
		m.setStatus("ARCADE REFRESH DISABLED")
		// Still update PC metadata for a mixed collection; report the
		// incomplete refresh rather than claiming both sources succeeded.
		if sources&refreshGames == 0 {
			return m.showTemporaryNotice("PLAYLIST REFRESH INCOMPLETE")
		}
		sources &^= refreshArcade
		m.playlistRefreshFailure = m.status
	} else {
		m.playlistRefreshFailure = ""
	}
	m.playlistRefreshPending = sources
	var cmds []tea.Cmd
	if sources&refreshArcade != 0 {
		cmds = append(cmds, m.refreshArcadeLibrary())
	}
	if sources&refreshGames != 0 {
		cmds = append(cmds, m.refreshGamesMetadata())
	}
	m.setStatus("REFRESHING PLAYLIST…")
	return tea.Batch(cmds...)
}

// The collection receives one completion notice, only after every requested
// source returns. Cached fallback or a failed source is not full success.
func (m *Model) finishPlaylistRefresh(source refreshSources, failure string) tea.Cmd {
	if m.playlistRefreshPending&source == 0 {
		return nil
	}
	if failure != "" && m.playlistRefreshFailure == "" {
		m.playlistRefreshFailure = failure
	}
	m.playlistRefreshPending &^= source
	if m.playlistRefreshPending != 0 {
		return nil
	}
	if m.playlistRefreshFailure != "" {
		m.setStatus(m.playlistRefreshFailure)
		m.playlistRefreshFailure = ""
		return m.showTemporaryNotice("PLAYLIST REFRESH INCOMPLETE")
	}
	if m.status == "REFRESHING PLAYLIST…" || m.status == "PLAYLIST REFRESH ALREADY IN PROGRESS" {
		m.setStatus("READY")
	}
	return m.showTemporaryNotice("PLAYLIST REFRESHED")
}

func (m *Model) finishArcadeRefresh(msg arcadeLoadedMsg, failure string) tea.Cmd {
	if m.playlistRefreshPending&refreshArcade != 0 {
		return m.finishPlaylistRefresh(refreshArcade, failure)
	}
	if msg.Refresh && failure == "" {
		return m.showTemporaryNotice("ARCADE REFRESHED")
	}
	return nil
}

// When a saved game edit replaces the metadata generation, cancel obsolete
// manual refresh feedback. The normal edit starts its own automatic lookup.
func (m *Model) resetGamesRefresh() {
	if m.status == "REFRESHING GAMES METADATA…" || m.status == "GAMES REFRESH ALREADY IN PROGRESS" || m.status == "REFRESHING PLAYLIST…" || m.status == "PLAYLIST REFRESH ALREADY IN PROGRESS" {
		m.setStatus("READY")
	}
	m.gameMetadataRefreshing = false
	if m.playlistRefreshPending&refreshGames != 0 {
		m.playlistRefreshPending = 0
		m.playlistRefreshFailure = ""
	}
}

// Prefer the active source's work when both libraries load concurrently.
// Progress derives from the request state, never a status string written by
// another source or an unrelated operation.
func (m Model) libraryLoadingLabel() string {
	if m.source == library.SourcePlaylists && m.playlistRefreshPending != 0 {
		return "REFRESHING PLAYLIST…"
	}
	if m.gameMetadataLoading && (m.source == library.SourceGames || !m.loading) {
		if m.gameMetadataRefreshing {
			return "REFRESHING GAMES…"
		}
		return "INDEXING GAMES…"
	}
	if m.loading {
		if m.arcadeRefreshing {
			return "REFRESHING ARCADE…"
		}
		return "INDEXING ARCADE…"
	}
	return ""
}
