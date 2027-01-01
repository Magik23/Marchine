package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
)

func TestArcadeColumnsProtectTitles(t *testing.T) {
	for _, tc := range []struct{ width, count int }{{29, 1}, {30, 1}, {42, 1}, {52, 1}, {56, 1}, {75, 1}, {92, 1}, {119, 1}, {120, 4}, {180, 4}} {
		cols := libraryListColumns(tc.width, library.SourceArcade)
		if len(cols) != tc.count {
			t.Fatalf("width %d: got %d columns, want %d", tc.width, len(cols), tc.count)
		}
		if cols[0].width < min(50, tc.width) {
			t.Fatalf("title squeezed at %d", tc.width)
		}
		if cols[len(cols)-1].label == "PLAYERS" || (tc.count == 4 && (cols[1].width < 9 || cols[2].label != "MANUFACTURER" || cols[3].label != "CATEGORY")) {
			t.Fatalf("unexpected columns at %d: %v", tc.width, cols)
		}
		row := libraryListRow(cols, library.Game{Name: "A very long arcade game title with a regional revision", Manufacturer: "An unusually long manufacturer name", Year: "1991", Category: "FIGHTING", Orientation: "H", Players: 2}, library.SourceArcade, "> ", false)
		if ansi.StringWidth(row) != tc.width {
			t.Fatalf("row width %d, want %d", ansi.StringWidth(row), tc.width)
		}
	}
}

func TestArcadeDetailCuratedMetadata(t *testing.T) {
	g := library.Game{Year: "1991", Manufacturer: "Capcom", Category: "FIGHTING", Players: 2, Orientation: "H", Video: "384×224 · 59.64 Hz", Controls: "8-way joystick · 6 buttons", Emulation: "good"}
	lines := arcadeDetailLines(g, 60)
	if len(lines) != 4 {
		t.Fatalf("expected four lines, got %v", lines)
	}
	for _, want := range []string{"Capcom", "2 players", "Horizontal", "59.64 Hz", "6 buttons"} {
		if !strings.Contains(strings.Join(lines, "\n"), want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Contains(strings.Join(lines, "\n"), "Emulation") {
		t.Fatal("emulation status must not be displayed")
	}
	if got := arcadeDetailLines(library.Game{Category: "UNCLASSIFIED"}, 60); len(got) != 0 {
		t.Fatalf("invented metadata: %v", got)
	}
}

func TestArcadeDetailFitsPanel(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.source = library.SourceArcade
	m.arcade = []library.Game{{Name: "Test game", Source: library.SourceArcade, Year: "1991", Manufacturer: "Capcom", Category: "FIGHTING", Players: 2, Orientation: "H", Video: "384×224 · 59.64 Hz", Controls: "only_buttons · 3 buttons", Emulation: "good"}}
	m.cursor = 0
	for _, h := range []int{30, 32, 34, 48, 72} {
		for _, status := range []string{"READY", "ROM DIRECTORY UNAVAILABLE — SAVED LIBRARY KEPT"} {
			m.status = status
			left := m.renderList(54, h)
			right := m.renderDetail(66, h)
			if strings.Count(left, "\n") != strings.Count(right, "\n") {
				t.Fatalf("panel heights differ at %d (%s)", h, status)
			}
			if strings.Contains(ansi.Strip(right), "only_buttons") {
				t.Fatal("raw control identifier")
			}
		}
	}
}

func TestLibraryColumnsSharedLayout(t *testing.T) {
	g := library.Game{Name: "Example game", Year: "1984", Manufacturer: "Arcade maker", Category: "SPORTS", PCMetadata: &library.PCMetadata{Year: "2024", Developer: "PC studio", Genre: "Action"}, PCCategories: []string{"SHMUPS", "SHOOTER"}}
	for _, width := range []int{18, 29, 75, 119, 120, 180, 240} {
		arcade := libraryListColumns(width, library.SourceArcade)
		pc := libraryListColumns(width, library.SourceGames)
		if len(arcade) != len(pc) {
			t.Fatalf("width %d: different column counts", width)
		}
		for i := range arcade {
			if arcade[i].width != pc[i].width {
				t.Fatalf("width %d: different column widths", width)
			}
		}
		for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
			cols := libraryListColumns(width, source)
			if len(cols) != len(arcade) {
				t.Fatalf("%s width %d: different column count", source, width)
			}
			for i := range cols {
				if cols[i].width != arcade[i].width {
					t.Fatalf("%s width %d: different column widths", source, width)
				}
			}
			header := libraryListRow(cols, library.Game{}, source, "", true)
			g.Source = library.SourceArcade
			row := libraryListRow(cols, g, source, "> ", false)
			if ansi.StringWidth(header) != width || ansi.StringWidth(row) != width {
				t.Fatalf("%s width %d: incorrect row or header width", source, width)
			}
			if width < 120 {
				if strings.TrimSpace(header) != "NAME" || strings.TrimSpace(row) != "> Example game" {
					t.Fatalf("%s width %d: unexpected compact row %q", source, width, row)
				}
				continue
			}
			want := []string{"1984", "Arcade maker", "SPORTS"}
			label := "MANUFACTURER"
			if source == library.SourcePlaylists {
				label = "COMPANY"
			}
			if source == library.SourceGames {
				want = []string{"2024", "PC studio", "SHMUPS, SHOOTER"}
				label = "DEVELOPER"
			}
			if !strings.Contains(header, label) || !strings.Contains(header, "CATEGORY") {
				t.Fatalf("%s: incorrect header %q", source, header)
			}
			for _, value := range want {
				if !strings.Contains(row, value) {
					t.Fatalf("%s: missing %q in %q", source, value, row)
				}
			}
		}
	}
}

func TestPCListMissingAndLongMetadata(t *testing.T) {
	cols := libraryListColumns(120, library.SourceGames)
	g := library.Game{Name: "Unknown game", Year: "1984", Manufacturer: "Wrong maker", Category: "SPORTS"}
	if row := libraryListRow(cols, g, library.SourceGames, "> ", false); strings.TrimSpace(row) != "> Unknown game" {
		t.Fatalf("unexpected fallback metadata: %q", row)
	}
	g.PCCategories = []string{"PINBALL"}
	if row := libraryListRow(cols, g, library.SourceGames, "> ", false); !strings.Contains(row, "PINBALL") {
		t.Fatalf("manual category missing without metadata: %q", row)
	}
	g.Name = strings.Repeat("長い名前", 40)
	g.PCMetadata = &library.PCMetadata{Year: "2024", Developer: strings.Repeat("開発者", 40)}
	g.PCCategories = []string{"ACTION", "ADVENTURE", "METROIDVANIA", "PLATFORM"}
	row := libraryListRow(cols, g, library.SourceGames, "> ", false)
	if ansi.StringWidth(row) != 120 || !strings.Contains(row, "2024") || !strings.Contains(row, "…") {
		t.Fatalf("long metadata broke column layout: %q", row)
	}
}

func TestGamesListRendersMetadataColumns(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.source = library.SourceGames
	g := library.Game{Name: "Example game", Source: library.SourceGames, PCMetadata: &library.PCMetadata{Year: "2024", Developer: "PC studio"}, PCCategories: []string{"SHMUPS"}}
	for _, width := range []int{121, 122, 182} {
		plain := ansi.Strip(m.renderListItems(width, 30, []library.Game{g}))
		for _, value := range []string{"DEVELOPER", "2024", "PC studio", "SHMUPS"} {
			if strings.Contains(plain, value) != (width >= 122) {
				t.Fatalf("width %d: unexpected visibility of %q", width, value)
			}
		}
	}
}
