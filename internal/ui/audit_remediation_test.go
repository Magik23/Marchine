package ui

import (
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
	"github.com/magik23/marchine/internal/mame"
	"strings"
	"testing"
)

func TestAuditDistinctEmptyArgumentIdentity(t *testing.T) {
	g := config.GameConfig{Command: "game.exe"}
	a := gameImportKey(g)
	g.Args = []string{""}
	if a == gameImportKey(g) {
		t.Fatal("no args collided with one empty arg")
	}
	g.Args = []string{"a"}
	a = gameImportKey(g)
	g.Args = []string{"a", ""}
	if a == gameImportKey(g) {
		t.Fatal("trailing empty arg omitted")
	}
}

func TestAuditStaleArcadeResultAndSelection(t *testing.T) {
	cfg := config.Default()
	m := NewModel(cfg, "", false, false)
	m.source = library.SourceArcade
	m.arcade = []library.Game{{ID: "mame:a", ROM: "a", Source: library.SourceArcade}, {ID: "mame:b", ROM: "b", Source: library.SourceArcade}}
	m.cursor = 1
	key := mame.IndexKey(cfg.Arcade)
	m.cfg.Arcade.MAMECommand = "other-mame"
	next, _ := m.Update(arcadeLoadedMsg{IndexKey: key, Result: mame.Result{Games: []library.Game{{ID: "mame:old", ROM: "old", Source: library.SourceArcade}}}})
	m = next.(Model)
	if !m.arcadeStale || len(m.arcade) != 2 || m.arcade[1].ID != "mame:b" {
		t.Fatal("stale result applied")
	}
	next, _ = m.Update(arcadeLoadedMsg{IndexKey: mame.IndexKey(m.cfg.Arcade), Result: mame.Result{Games: []library.Game{{ID: "mame:x", ROM: "x", Source: library.SourceArcade}, m.arcade[0], m.arcade[1]}}})
	m = next.(Model)
	if g, ok := m.selected(); !ok || g.ID != "mame:b" || m.arcadeStale {
		t.Fatalf("selection not preserved: %+v", g)
	}
}

func TestAuditDisplayTextDoesNotEmitControl(t *testing.T) {
	s := "A\x1b]0;unsafe\x07\n\u009bB"
	got := displayText(s)
	if strings.ContainsAny(got, "\x1b\x07\n\u009b") || !strings.Contains(got, "unsafe") {
		t.Fatalf("unsafe display: %q", got)
	}
	if displayText("Tokyo 東京 🎮") != "Tokyo 東京 🎮" {
		t.Fatal("ordinary Unicode changed")
	}
}
