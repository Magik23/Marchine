package ui

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Retained only for legacy plain-text view assertions.
var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func TestFightstickResponsiveGeometry(t *testing.T) {
	theme := ThemeByName("violet")
	previous := 0
	for width := minFightstickCols; width <= maxFightstickCols; width++ {
		cols, rows := fightstickSize(width, 32)
		if cols != width || rows < previous || rows > maxFightstickRows {
			t.Fatalf("size at width %d: %dx%d", width, cols, rows)
		}
		previous = rows
		art := FightstickSculpture(width, 32, theme)
		if lipgloss.Width(art) != width || lipgloss.Height(art) != rows {
			t.Fatalf("width %d: rendered %dx%d want %dx%d", width, lipgloss.Width(art), lipgloss.Height(art), width, rows)
		}
		if !strings.Contains(ansi.Strip(art), "█") {
			t.Fatalf("width %d: opaque ball missing", width)
		}
		if art != FightstickSculpture(width, 32, theme) {
			t.Fatalf("width %d: non-deterministic drawing", width)
		}
		for _, line := range strings.Split(art, "\n") {
			if ansi.StringWidth(line) != width {
				t.Fatalf("width %d: irregular row", width)
			}
		}
	}
	for _, tc := range []struct{ width, height int }{{0, 20}, {43, 24}, {100, 9}, {100, 10}, {55, 15}, {72, 18}, {196, 50}} {
		cols, rows := fightstickSize(tc.width, tc.height)
		art := FightstickSculpture(tc.width, tc.height, theme)
		if cols == 0 {
			if art != "" {
				t.Fatal("undersized viewport produced partial artwork")
			}
		} else if cols > tc.width || rows > tc.height || cols > maxFightstickCols || rows > maxFightstickRows || lipgloss.Width(art) != tc.width || lipgloss.Height(art) != rows {
			t.Fatalf("art escaped bounds: %v, %dx%d", tc, cols, rows)
		}
	}
}

func TestFightstickFullscreenCap(t *testing.T) {
	cols, rows := fightstickSize(200, 100)
	if cols != 48 || rows != 15 {
		t.Fatalf("fullscreen artwork size = %dx%d, want 48x15", cols, rows)
	}
}

func TestFightstickHasEightSeparatedRings(t *testing.T) {
	for _, cols := range []int{minFightstickCols, 46, maxFightstickCols} {
		_, rows := fightstickSize(cols, 32)
		c := drawFightstick(cols, rows)
		centers := []artPoint{{153, 80}, {188, 70}, {223, 72}, {258, 81}, {149, 113}, {185, 103}, {221, 105}, {260, 114}}
		for _, p := range centers {
			x, y := c.point(p)
			if c.dots[y*c.w+x] != 0 {
				t.Fatalf("width %d: button at %v lost its open center", cols, p)
			}
			// Each normalized ring has ink in all four cardinal directions.
			for _, edge := range []artPoint{{p.x - 13, p.y}, {p.x + 13, p.y}, {p.x, p.y - 8}, {p.x, p.y + 8}} {
				ex, ey := c.point(edge)
				if c.dots[ey*c.w+ex] != artSecondary {
					t.Fatalf("width %d: button at %v missing contour %v", cols, p, edge)
				}
			}
		}
		x, y := c.point(artPoint{91, 47})
		if c.dots[y*c.w+x] != artBall {
			t.Fatal("ball center not filled")
		}
	}
}

func BenchmarkFightstickSculpture(b *testing.B) {
	for _, width := range []int{minFightstickCols, 46, maxFightstickCols} {
		b.Run(fmt.Sprint(width), func(b *testing.B) {
			theme := ThemeByName("violet")
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = FightstickSculpture(width, 30, theme)
			}
		})
	}
}
