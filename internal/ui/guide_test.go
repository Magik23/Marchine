package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"strings"
	"testing"
)

func TestGuideReturnAndInput(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	for _, origin := range []screenMode{screenLibrary, screenSetup, screenAppearance, screenPlaylists, screenCredits} {
		m.screen = origin
		next, _ := m.Update(specialKey(tea.KeyF2))
		g := next.(Model)
		if g.screen != screenGuide {
			t.Fatalf("guide did not open from %v", origin)
		}
		next, _ = g.Update(specialKey(tea.KeyEscape))
		if next.(Model).screen != origin {
			t.Fatal("wrong return screen")
		}
	}
	m.screen = screenInfo
	m.infoQuery = "theme"
	m.infoHelpPage = 0
	next, _ := m.updateGamepad(gamepad.ActionGuide)
	g := next.(Model)
	if g.screen != screenGuide {
		t.Fatal("Help guide chord did not open guide")
	}
	next, _ = g.updateGamepad(gamepad.ActionConfirm)
	g = next.(Model)
	if !g.guideReading {
		t.Fatal("chapter did not open")
	}
	next, _ = g.updateGamepad(gamepad.ActionBack)
	g = next.(Model)
	if g.screen != screenInfo || g.infoQuery != "theme" {
		t.Fatal("Help state lost")
	}
	m.infoSearching = true
	next, _ = m.Update(textKey("g"))
	if next.(Model).screen != screenInfo {
		t.Fatal("guide intercepted search")
	}
}

func TestGuideContentAndCompactView(t *testing.T) {
	if len(guideChapters()) < 10 {
		t.Fatal("missing guide chapters")
	}
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 80, 34
	m.openGuide()
	for _, reading := range []bool{false, true} {
		m.guideReading = reading
		view := ansi.Strip(m.View().Content)
		if !strings.Contains(view, "USER GUIDE") || !strings.Contains(view, "BACK") {
			t.Fatal("guide or footer missing")
		}
	}
}

func TestCompleteGuideNavigation(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	m.openGuide()
	if !strings.Contains(ansi.Strip(m.guideLines(100)[0]), "READ COMPLETE GUIDE") {
		t.Fatal("complete guide entry missing")
	}
	next, _ := m.updateGuide(specialKey(tea.KeyEnter))
	m = next.(Model)
	w, _ := m.guideGeometry()
	lines, starts := completeGuideLines(w - 6)
	if len(starts) != len(guideChapters()) || len(lines) <= starts[len(starts)-1] {
		t.Fatal("incomplete manual")
	}
	next, _ = m.updateGuide(specialKey(tea.KeyRight))
	m = next.(Model)
	if m.guideOffset != starts[1] || m.guideChapter != 0 {
		t.Fatal("next heading failed")
	}
	next, _ = m.updateGuide(specialKey(tea.KeyLeft))
	m = next.(Model)
	if m.guideOffset != 0 {
		t.Fatal("previous heading failed")
	}
	next, _ = m.updateGuide(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.updateGuide(specialKey(tea.KeyDown))
	m = next.(Model)
	next, _ = m.updateGuide(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.guideReading || m.guideChapter != 1 || !strings.Contains(strings.Join(m.guideLines(100), "\n"), "terminal-native") {
		t.Fatal("individual chapter failed")
	}
}

func TestGuideAndAppearanceLetterAliases(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 124, 48
	for _, origin := range []screenMode{screenLibrary, screenSetup, screenAppearance, screenPlaylists, screenCredits, screenInfo} {
		m.screen = origin
		next, _ := m.Update(textKey("g"))
		g := next.(Model)
		if g.screen != screenGuide {
			t.Fatalf("G failed from %v", origin)
		}
		next, _ = g.Update(textKey("g"))
		if next.(Model).screen != origin {
			t.Fatal("G did not restore origin")
		}
	}
	m.screen = screenLibrary
	next, _ := m.Update(textKey("a"))
	if next.(Model).screen != screenAppearance {
		t.Fatal("A did not open Appearance")
	}
	m.searchMode = true
	for _, key := range []string{"a", "g"} {
		next, _ = m.Update(textKey(key))
		m = next.(Model)
		if m.screen != screenLibrary || !m.searchMode {
			t.Fatal("letter intercepted search")
		}
	}
	if m.search != "ag" {
		t.Fatalf("search lost letters: %q", m.search)
	}
	m.searchMode = false
	m.screen = screenSetup
	m.setupEditing = true
	m.setupBuffer = "draft"
	next, _ = m.Update(ctrlKey('k'))
	h := next.(Model)
	if h.screen != screenInfo {
		t.Fatal("Ctrl+K did not open contextual Help")
	}
	next, _ = h.Update(specialKey(tea.KeyEscape))
	if got := next.(Model); got.screen != screenSetup || got.setupBuffer != "draft" || !got.setupEditing {
		t.Fatal("Help lost draft")
	}
}

func TestGuideReadingWidthAndDirectory(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.openGuide()
	directory := m.guideLines(200)
	if ansi.Strip(directory[0]) != "READ COMPLETE GUIDE" || directory[1] != "" || ansi.Strip(directory[2]) != "CHAPTERS" || directory[3] != "" || ansi.Strip(directory[4]) != guideChapters()[0].title {
		t.Fatal("guide directory order or spacing incorrect")
	}
	m.guideReading = true
	for _, chapter := range []int{0, 1} {
		m.guideChapter = chapter
		for _, width := range []int{60, 80, 100, 240} {
			for _, line := range m.guideLines(width) {
				if ansi.StringWidth(line) > min(width, 100) {
					t.Fatalf("reading line exceeds width %d: %q", width, line)
				}
			}
		}
	}
}

func TestGuideGlobalSectionsAndTheme(t *testing.T) {
	for _, msg := range []tea.Msg{textKey("i"), textKey("s"), textKey("a"), textKey("o"), GamepadMsg{Action: gamepad.ActionInfo}, GamepadMsg{Action: gamepad.ActionOpenSetup}, GamepadMsg{Action: gamepad.ActionThemeSelector}, GamepadMsg{Action: gamepad.ActionAbout}} {
		m := NewModel(config.Default(), "", false, true)
		m.width, m.height = 124, 48
		expected, _ := m.Update(msg)
		m.openGuide()
		next, _ := m.Update(msg)
		if next.(Model).screen != expected.(Model).screen {
			t.Fatalf("guide swallowed %v", msg)
		}
	}
	for _, origin := range []screenMode{screenGuide, screenAppearance} {
		for _, msg := range []tea.Msg{textKey("t"), GamepadMsg{Action: gamepad.ActionTheme}} {
			m := NewModel(config.Default(), "", false, true)
			m.width, m.height = 124, 48
			m.screen = origin
			next, _ := m.Update(msg)
			if next.(Model).theme.Name == m.theme.Name || next.(Model).screen != origin {
				t.Fatalf("theme shortcut swallowed in %v", origin)
			}
		}
	}
}

func TestSharedReferenceWidth(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	for _, width := range []int{72, 100, 240} {
		limit := min(width, 100)
		if referenceReadingWidth(width) != limit {
			t.Fatalf("reference width mismatch at %d", width)
		}
		for _, row := range m.infoRows(width, "") {
			if ansi.StringWidth(row.text) > limit {
				t.Fatalf("Help row exceeds %d: %q", limit, row.text)
			}
		}
	}
	wide, capped := m.infoRows(240, ""), m.infoRows(100, "")
	if len(wide) != len(capped) {
		t.Fatal("Help paging changes above maximum reading width")
	}
	for i := range wide {
		if wide[i] != capped[i] {
			t.Fatalf("Help row %d changes above maximum reading width", i)
		}
	}
	lines := strings.Split(m.renderInfo(240, 48), "\n")
	for _, line := range lines[1:] {
		plain := ansi.Strip(line)
		if strings.Contains(plain, "┌") && strings.Contains(plain, "┐") {
			if ansi.StringWidth(plain[strings.Index(plain, "┌"):strings.Index(plain, "┐")+len("┐")]) != 100 {
				t.Fatal("Help search field does not match reading width")
			}
			return
		}
	}
	t.Fatal("Help search field not found")
}

func guideChapters() []guideChapter                  { return (Model{}).guideChapters() }
func completeGuideLines(width int) ([]string, []int) { return (Model{}).completeGuideLines(width) }
