package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
	"github.com/magik23/marchine/internal/mame"
)

func TestStatusLaunchExpiryAndReplacement(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.source = library.SourceGames
	next, cmd := m.Update(launchFinishedMsg{Name: "First", DesktopHandoff: true})
	m = next.(Model)
	if cmd == nil || !strings.Contains(m.status, "FIRST") {
		t.Fatal("missing launch feedback or expiry")
	}
	old := m.statusID
	next, cmd = m.Update(launchFinishedMsg{Name: "First", DesktopHandoff: true})
	m = next.(Model)
	if cmd == nil || m.statusID == old {
		t.Fatal("identical launch must renew expiry")
	}
	next, _ = m.Update(statusExpiredMsg{id: old})
	m = next.(Model)
	if !strings.Contains(m.status, "FIRST") {
		t.Fatal("obsolete timer cleared newer launch")
	}
	next, _ = m.Update(statusExpiredMsg{id: m.statusID})
	m = next.(Model)
	if m.status != "READY" || strings.Contains(m.renderDetail(66, 48), "LAUNCH REQUEST SENT") {
		t.Fatal("launch feedback survived expiry")
	}
	next, cmd = m.Update(launchFinishedMsg{Name: "Second", Err: errors.New("denied")})
	m = next.(Model)
	if cmd == nil || !strings.Contains(m.status, "denied") {
		t.Fatal("failure missing")
	}
	next, _ = m.Update(statusExpiredMsg{id: m.statusID})
	if next.(Model).status != "READY" {
		t.Fatal("failure did not expire")
	}
}

func TestStatusPersistentArcadeDiagnostic(t *testing.T) {
	cfg := config.Default()
	cfg.Arcade.Enabled = true
	m := NewModel(cfg, "", false, false)
	m.source = library.SourceArcade
	next, cmd := m.Update(arcadeLoadedMsg{Result: mame.Result{Warning: "NO ROMS FOUND"}})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("missing status expiry")
	}
	next, _ = m.Update(statusExpiredMsg{id: m.statusID})
	m = next.(Model)
	if !strings.Contains(m.renderDetail(66, 48), "NO ROMS FOUND") {
		t.Fatal("unresolved warning disappeared")
	}
	m.source = library.SourceGames
	if strings.Contains(m.renderDetail(66, 48), "NO ROMS FOUND") {
		t.Fatal("arcade warning leaked into GAMES")
	}
	m.source = library.SourceArcade
	next, _ = m.Update(arcadeLoadedMsg{})
	m = next.(Model)
	if m.arcadeDiagnostic() != "" {
		t.Fatal("successful refresh retained warning")
	}
	m.arcadeStale = true
	if !strings.Contains(m.renderDetail(66, 48), "REFRESH REQUIRED") {
		t.Fatal("stale index warning disappeared")
	}
}

func TestStatusExpiryPolicy(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	for _, status := range []string{"GAME SAVE FAILED: denied", "PLAYLIST NAME IS REQUIRED", "IMPORT COMPLETE · 2 ADDED · 1 SKIPPED", "FIELD UPDATED · CTRL+S TO SAVE", "SAVED TO · Favorites", "GAMES REFRESH FAILED", "CACHE SAVE FAILED"} {
		m.setStatus(status)
		if m.statusExpiryCmd() == nil {
			t.Fatalf("no expiry for %q", status)
		}
	}
	m.loading = true
	m.setStatus("REFRESHING ARCADE LIBRARY…")
	if m.statusExpiryCmd() != nil {
		t.Fatal("active refresh should not expire")
	}
	m.loading = false
	if m.statusExpiryCmd() == nil {
		t.Fatal("inactive progress should expire")
	}
	m.setStatus("GAME SAVE FAILED: denied")
	m.exitPending = true
	next, _ := m.Update(statusExpiredMsg{id: m.statusID})
	if !next.(Model).exitPending {
		t.Fatal("expiry dismissed confirmation")
	}
}

// Blocked actions may schedule feedback expiry, but no launch or quit command.
func assertOnlyStatusExpiry(t *testing.T, m Model, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("missing feedback expiry command")
	}
	msg := cmd()
	expired, ok := msg.(statusExpiredMsg)
	if !ok || expired.id != m.statusID {
		t.Fatalf("expected only current status expiry, got %T", msg)
	}
	next, followup := m.Update(expired)
	if followup != nil || next.(Model).launching || next.(Model).status != "READY" {
		t.Fatal("expiry triggered unexpected action or retained status")
	}
}
