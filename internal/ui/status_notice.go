package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

type statusExpiredMsg struct{ id uint64 }

// Every write, even identical text, supersedes earlier expiry commands.
func (m *Model) setStatus(status string) {
	m.status = status
	m.statusID++
}

func (m Model) statusExpiryCmd() tea.Cmd {
	switch m.status {
	case "", "READY", "SEARCH", "ARCADE SETUP", "ARCADE SETTINGS SAVED", "PLAYLISTS", "CATEGORIES", "PLAYLIST NAME", "SAVE TO PLAYLIST", "IMPORT PATH", "ADD GAMES", "ADD GAMES · ENTER PATH OR PATTERN", "SELECT ADD, EDIT OR REMOVE GAME", "CONFIRM PLAYLIST DELETION", "CONFIRM PLAYLIST ITEM REMOVAL":
		return nil
	}
	if m.statusIsActiveProgress() {
		return nil
	}
	if strings.HasPrefix(m.status, "ARCADE READY") || strings.HasPrefix(m.status, "JUMP TO ·") || strings.HasPrefix(m.status, "PLAYLIST ·") {
		return nil
	}
	id := m.statusID
	duration := 6 * time.Second
	if strings.HasPrefix(m.status, "LAUNCH REQUEST SENT ·") || strings.HasPrefix(m.status, "RETURNED FROM ") {
		duration = 3 * time.Second
	}
	return tea.Tick(duration, func(time.Time) tea.Msg { return statusExpiredMsg{id: id} })
}

// Persistent diagnostics are derived from the last accepted index state,
// not from the most recent unrelated user action.
func (m Model) arcadeDiagnostic() string {
	if m.loading || !m.cfg.Arcade.Enabled {
		return ""
	}
	if m.arcadeStale {
		return "ARCADE SETTINGS CHANGED · REFRESH REQUIRED"
	}
	if m.arcadeIndexError != "" {
		return m.arcadeIndexError
	}
	var warnings []string
	for _, warning := range strings.Split(m.arcadeMeta.Warning, " · ") {
		if warning != "CACHE SAVE FAILED" && warning != "DEMO MODE" && warning != "" {
			warnings = append(warnings, warning)
		}
	}
	return strings.Join(warnings, " · ")
}

// Progress is tied to actual operation state, not a timer.
func (m Model) statusIsActiveProgress() bool {
	return (m.launching && strings.HasPrefix(m.status, "LAUNCHING ·")) || (m.rotating && m.status == "ROTATING DISPLAY…") ||
		(m.loading && (m.status == "REFRESHING ARCADE LIBRARY…" || m.status == "ARCADE REFRESH ALREADY IN PROGRESS")) ||
		(m.gameMetadataLoading && (m.status == "REFRESHING GAMES METADATA…" || m.status == "GAMES REFRESH ALREADY IN PROGRESS")) ||
		(m.playlistRefreshPending != 0 && (m.status == "REFRESHING PLAYLIST…" || m.status == "PLAYLIST REFRESH ALREADY IN PROGRESS"))
}
