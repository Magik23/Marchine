package ui

import (
	"image/color"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/magik23/marchine/internal/config"
)

func TestSignalThemesCycleAndPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.cfg.WindowsBackground = "navy"
	seen := map[string]bool{}
	for i := 0; i < 22; i++ {
		name := m.theme.Name
		if seen[name] {
			t.Fatalf("theme cycle repeated early: %s", name)
		}
		seen[name] = true
		if i < 4 && name != []string{"violet", "cyan", "green", "amber"}[i] {
			t.Fatalf("legacy order changed: %s", name)
		}
		if i >= 4 && (m.theme.Background == "" || m.hasBackgroundSetting()) {
			t.Fatalf("coordinated theme does not own its canvas: %s", name)
		}
		m.cycleTheme()
		loaded, err := config.Load(path)
		if err != nil || loaded.Theme != m.theme.Name || loaded.WindowsBackground != "navy" {
			t.Fatalf("theme preference not preserved: %+v %v", loaded, err)
		}
	}
	if m.theme.Name != "violet" || canvasFor(m.theme.Name, m.cfg.WindowsBackground) != "#0B1321" {
		t.Fatal("legacy selection or fixed canvas not restored")
	}
}

func TestSignalCanvasAndView(t *testing.T) {
	for _, theme := range signalThemes {
		t.Run(theme.Name, func(t *testing.T) {
			for _, bg := range backgroundNames {
				if canvasFor(theme.Name, bg) != theme.Background {
					t.Fatalf("legacy preference overrode coordinated canvas: %s", bg)
				}
			}
			v := coordinatedView(tea.NewView(""), theme)
			if v.BackgroundColor != lipgloss.Color(theme.Background) || v.ForegroundColor != theme.Text {
				t.Fatal("terminal default colors missing")
			}
			for _, col := range []color.Color{theme.Text, theme.Accent, theme.Accent2, theme.Muted, theme.Border, theme.Warning, theme.Success, theme.Selection, theme.SelectText} {
				if col == nil {
					t.Fatal("missing semantic theme color")
				}
			}
			// A new legacy view relinquishes OSC 10/11 to the renderer.
			legacy := coordinatedView(tea.NewView(""), ThemeByName("violet"))
			if legacy.BackgroundColor != nil || legacy.ForegroundColor != nil {
				t.Fatal("legacy terminal defaults changed")
			}
		})
	}
}
