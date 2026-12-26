package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
)

func TestDedicatedWindowsFooterGeometry(t *testing.T) {
	for _, height := range []int{48, 49, 64} {
		for _, screen := range []screenMode{screenLibrary, screenInfo, screenCredits, screenSetup, screenCategories, screenPlaylists, screenGamePicker, screenGameEditor, screenGameImportPath} {
			m := NewModel(config.Default(), "", false, true)
			m.width, m.height = 128, height
			m.screen = screen
			lines := strings.Split(ansi.Strip(m.viewWithTopGutter(0).Content), "\n")
			if len(lines) != height {
				t.Fatalf("height %d screen %v got %d rows", height, screen, len(lines))
			}
			if strings.TrimSpace(lines[height-1]) != "" || strings.TrimSpace(lines[height-2]) == "" {
				t.Fatalf("height %d screen %v lost anchored footer", height, screen)
			}
			if !strings.HasSuffix(strings.TrimSpace(lines[height-2]), "F11 FULL") {
				t.Fatalf("height %d screen %v lost F11 hint: %q", height, screen, lines[height-2])
			}
			// For library, both columns' bottom borders must be visible, with
			// exactly two empty rows before the anchored shortcut footer.
			if screen == screenLibrary {
				bottom := -1
				for i, line := range lines[:height-2] {
					if strings.Count(line, "└") >= 2 && strings.Count(line, "┘") >= 2 {
						bottom = i
					}
				}
				if bottom < 0 || height-3-bottom != 2 {
					t.Fatalf("height %d library bottom=%d gap=%d", height, bottom, height-3-bottom)
				}
			}
		}
	}
}

func TestDedicatedWindowsFullscreenHint(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width,m.height = 124,48
	private := ansi.Strip(m.viewWithTopGutter(0).Content)
	ordinary := ansi.Strip(m.viewWithTopGutter(1).Content)
	lines := strings.Split(private, "\n")
	if len(lines) != 48 || !strings.HasSuffix(strings.TrimSpace(lines[46]), "F11 FULL") || !strings.Contains(lines[46], "Q QUIT") || strings.Contains(ordinary, "F11 FULL") {
		t.Fatal("private-host F11 guidance leaked or missing")
	}
	m.width,m.height = minTerminalWidth-1, minTerminalHeight
	if !strings.Contains(ansi.Strip(m.viewWithTopGutter(0).Content), "F11 FULLSCREEN") {
		t.Fatal("too-small recovery screen lost fullscreen guidance")
	}
}

func TestCompactControllerFullscreenFooter(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.controllerHints = true
	m.width, m.height = 124, 48
	w, hint := m.footerGeometry(m.width-2, 0)
	footer := ansi.Strip(m.pageFooter(m.renderFooter(w), hint, w))
	if strings.Contains(footer, "\n") || !strings.HasSuffix(footer, "VIEW+LT FULL") {
		t.Fatalf("default controller footer must fit on one row: %q", footer)
	}
}
