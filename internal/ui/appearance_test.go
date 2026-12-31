package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/magik23/marchine/internal/config"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsCanvasMatchAndFixed(t *testing.T) {
	if canvasFor("violet", "") == canvasFor("amber", "match") {
		t.Fatal("theme canvas must follow theme")
	}
	if canvasFor("violet", "navy") != canvasFor("amber", "navy") {
		t.Fatal("fixed background changed with theme")
	}
	if canvasFor("violet", "invalid") != themeCanvas("violet") {
		t.Fatal("invalid should match theme")
	}
}
func TestBackgroundSelectionPersistsAndDoesNotChangeTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.openAppearance()
	m.appearanceGroup = 1
	for i, name := range backgroundNames {
		if name == "black" {
			m.appearanceCursor[1] = i
		}
	}
	next, cmd := m.updateAppearance(specialKey(tea.KeyEnter))
	m = next.(Model)
	if cmd == nil || m.themeNotice != "BACKGROUND · "+backgroundLabel("black") {
		t.Fatal("background change must schedule shared notice")
	}
	cfg, err := config.Load(path)
	if err != nil || cfg.WindowsBackground != "black" || cfg.Theme != "violet" {
		t.Fatalf("%+v %v", cfg, err)
	}
	m.cycleTheme()
	cfg, err = config.Load(path)
	if err != nil || cfg.WindowsBackground != "black" || cfg.Theme != "cyan" {
		t.Fatalf("%+v %v", cfg, err)
	}
}
func TestDedicatedFrameRemovesOnlyTopGutter(t *testing.T) {
	linux := strings.Split(frameViewportWithTop("head\nbody\nfooter", 10, 5, 1), "\n")
	win := strings.Split(frameViewportWithTop("head\nbody\nmore\nfooter", 10, 5, 0), "\n")
	if len(linux) != 5 || len(win) != 5 || strings.TrimSpace(linux[0]) != "" || !strings.Contains(win[0], "head") || !strings.Contains(win[3], "footer") || strings.TrimSpace(win[4]) != "" {
		t.Fatalf("linux=%q win=%q", linux, win)
	}
}

func TestIndependentSignalBackground(t *testing.T) {
	for _, theme := range signalThemes {
		if canvasFor(theme.Name, "match") != theme.Background {
			t.Fatal("match theme lost")
		}
		if canvasFor(theme.Name, "solarized dark") != "#002B36" {
			t.Fatal("fixed background lost")
		}
	}
}
