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
		cols := arcadeListColumns(tc.width)
		if len(cols) != tc.count {
			t.Fatalf("width %d: got %d columns, want %d", tc.width, len(cols), tc.count)
		}
		if cols[0].width < min(50, tc.width) {
			t.Fatalf("title squeezed at %d", tc.width)
		}
		if cols[len(cols)-1].label == "PLAYERS" || (tc.count == 4 && (cols[1].width < 9 || cols[2].label != "MANUFACTURER" || cols[3].label != "CATEGORY")) {
			t.Fatalf("unexpected columns at %d: %v", tc.width, cols)
		}
		row := arcadeListRow(cols, library.Game{Name: "A very long arcade game title with a regional revision", Manufacturer: "An unusually long manufacturer name", Year: "1991", Category: "FIGHTING", Orientation: "H", Players: 2}, "> ", false)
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
			right := m.renderDetail(sculpturePanelWidth(), h)
			if strings.Count(left, "\n") != strings.Count(right, "\n") {
				t.Fatalf("panel heights differ at %d (%s)", h, status)
			}
			if strings.Contains(ansi.Strip(right), "only_buttons") {
				t.Fatal("raw control identifier")
			}
		}
	}
}
