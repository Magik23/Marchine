package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
)

func TestShortcutHintsAcrossThemes(t *testing.T) {
	want := "Y YES     N NO     ESC CANCEL"
	for _, name := range themeOrder {
		t.Run(name, func(t *testing.T) {
			m := Model{theme: ThemeByName(name), gameDeletePending: true}
			for title, got := range map[string]string{
				"remove footer": m.renderGamePickerFooter(122),
				"import footer": func() string { m.importConfirm = true; return m.renderGameImportFooter(122) }(),
				"hint":          m.renderShortcutHints(shortcutHint{"Y", "YES"}, shortcutHint{"N", "NO"}, shortcutHint{"ESC", "CANCEL"}),
			} {
				expected := want
				if title != "hint" {
					expected = ""
				}
				if plain := ansi.Strip(got); plain != expected {
					t.Fatalf("%s: got %q, want %q", title, plain, want)
				}
				if lipgloss.Width(got) != lipgloss.Width(expected) {
					t.Fatalf("%s: styled width changed", title)
				}
			}
		})
	}
}

func TestShortcutHintsPreserveEditorActions(t *testing.T) {
	m := Model{theme: ThemeByName("violet"), setupEditing: true}
	for _, word := range []string{"CTRL+S SAVE", "CTRL+SHIFT+V PASTE", "ESC CANCEL"} {
		if !strings.Contains(ansi.Strip(m.renderSetupFooter(122)), word) {
			t.Fatalf("Setup footer lost %s", word)
		}
	}
	m.gameEditing = true
	for _, word := range []string{"CTRL+S SAVE", "CTRL+SHIFT+V PASTE", "ESC CANCEL"} {
		if !strings.Contains(ansi.Strip(m.renderGameEditorFooter(122)), word) {
			t.Fatalf("GAMES editor footer lost %s", word)
		}
	}
}

func TestShortcutHintViewportAndReference(t *testing.T) {
	m := Model{theme: ThemeByName("green")}
	line := m.renderShortcutHintsFit(22,
		[]shortcutHint{{"CTRL+SHIFT+V", "PASTE"}, {"ENTER", "APPLY"}},
		[]shortcutHint{{"ESC", "BACK"}},
	)
	if lipgloss.Width(line) > 22 || ansi.Strip(line) != "ESC BACK" {
		t.Fatalf("bad compact hint: %q", ansi.Strip(line))
	}
	for _, k := range []string{"View + RB", "D-Pad / LS ↑↓", "A"} {
		got := m.renderShortcutReference(k, "Action")
		if !strings.HasSuffix(ansi.Strip(got), "Action") || lipgloss.Width(got) != 18+len("Action") {
			t.Fatalf("bad INFO alignment for %q: %q", k, ansi.Strip(got))
		}
	}
}

func TestSetupFooterFollowsSelectedSection(t *testing.T) {
	m := Model{theme: ThemeByName("violet")}
	for field := setupFieldMAME; field < setupFieldCount; field++ {
		m.setupField = field
		want := "ENTER EDIT     CTRL+S SAVE     R REFRESH     ESC BACK     I HELP"
		if field >= setupFieldAddGame {
			want = "ENTER SELECT     ESC BACK     I HELP"
		}
		if got := ansi.Strip(m.renderSetupFooter(122)); got != want {
			t.Fatalf("field %d: got %q, want %q", field, got, want)
		}
	}
}

func TestContextualSectionFooters(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 160, 48
	for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
		m.source = source
		if got := strings.Contains(ansi.Strip(m.renderFooter(158)), "S SETUP"); got != (source != library.SourcePlaylists) {
			t.Fatalf("unexpected Setup hint for %v", source)
		}
	}
	if strings.Contains(ansi.Strip(m.renderCreditsFooter(158)), "S SETUP") || !strings.Contains(ansi.Strip(m.renderInfoFooter(158)), "S SETUP") {
		t.Fatal("incorrect About/Help Setup hints")
	}
	m.openAppearance()
	view := ansi.Strip(m.View().Content)
	if strings.Contains(view, "←/→ LISTS") || !strings.Contains(view, "ENTER APPLY") {
		t.Fatal("incorrect Appearance footer")
	}
}

func TestLibraryFooterOmitsPlaylistSaveHint(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 160, 48
	for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
		m.source = source
		for _, controller := range []bool{false, true} {
			m.controllerHints = controller
			if strings.Contains(ansi.Strip(m.renderFooter(158)), "SAVE TO PLAYLIST") {
				t.Fatalf("unexpected playlist save hint for %v (controller=%v)", source, controller)
			}
		}
	}
}
