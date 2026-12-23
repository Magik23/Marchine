// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"math"
	"strings"

	"charm.land/lipgloss/v2"
)

// Approved V6 pixel-art geometry, rasterized at two by two pixels per cell.
const (
	minFightstickCols = 44
	maxFightstickCols = 48
	maxFightstickRows = 18
	drawingWidth      = 340
	drawingHeight     = 150
)

func fightstickSize(width, height int) (cols, rows int) {
	if width < minFightstickCols || height <= 0 {
		return 0, 0
	}
	// Preserve the approved V6 aspect ratio.
	cols = min(width, maxFightstickCols, min(height, maxFightstickRows)*16/5)
	if cols < minFightstickCols {
		return 0, 0
	}
	rows = (cols*5 + 15) / 16
	return cols, rows
}

type artPoint struct{ x, y float64 }

type artCanvas struct {
	w, h int
	dots []uint8
}

const (
	artOutline   uint8 = 1
	artSecondary uint8 = 2
	artBall      uint8 = 3
	artShaft     uint8 = 4
)

func (c artCanvas) point(p artPoint) (int, int) {
	return int(math.Round(p.x * float64(c.w-1) / drawingWidth)),
		int(math.Round((p.y - 20) * float64(c.h-1) / drawingHeight))
}

func (c artCanvas) put(x, y int, role uint8) {
	if x >= 0 && x < c.w && y >= 0 && y < c.h {
		c.dots[y*c.w+x] = role
	}
}

func (c artCanvas) line(a, b artPoint, role uint8) {
	x0, y0 := c.point(a)
	x1, y1 := c.point(b)
	dx, dy := x1-x0, y1-y0
	steps := max(int(math.Abs(float64(dx))), int(math.Abs(float64(dy))))
	if steps == 0 {
		c.put(x0, y0, role)
		return
	}
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x, y := x0+int(math.Round(float64(dx)*t)), y0+int(math.Round(float64(dy)*t))
		c.put(x, y, role)

	}
}

func (c artCanvas) path(role uint8, points ...artPoint) {
	for i := 1; i < len(points); i++ {
		c.line(points[i-1], points[i], role)
	}
}

func (c artCanvas) ellipse(x, y, rx, ry float64, role uint8) {
	// Bounding-box sampling for the solid ball; a bounded polyline for rings.
	if role == artBall {
		left, top := c.point(artPoint{x - rx, y - ry})
		right, bottom := c.point(artPoint{x + rx, y + ry})
		for j := top; j <= bottom; j++ {
			for i := left; i <= right; i++ {
				dx := (float64(i)*drawingWidth/float64(c.w-1) - x) / rx
				dy := (float64(j)*drawingHeight/float64(c.h-1) + 20 - y) / ry
				if dx*dx+dy*dy <= 1 {
					c.put(i, j, role)
				}
			}
		}
		return
	}
	last := artPoint{x + rx, y}
	const segments = 64
	for i := 1; i <= segments; i++ {
		a := float64(i) * 2 * math.Pi / segments
		next := artPoint{x + rx*math.Cos(a), y + ry*math.Sin(a)}
		c.line(last, next, role)
		last = next
	}
}

func drawFightstick(cols, rows int) artCanvas {
	c := artCanvas{cols * 2, rows * 2, make([]uint8, cols*rows*4)}
	// Shallow frontal perspective, one contour and a restrained depth line.
	c.path(artOutline, artPoint{13, 137}, artPoint{17, 158}, artPoint{25, 164}, artPoint{315, 164}, artPoint{323, 158}, artPoint{327, 137})
	c.path(artOutline, artPoint{50, 47}, artPoint{290, 47}, artPoint{298, 54},
		artPoint{327, 133}, artPoint{321, 141}, artPoint{19, 141}, artPoint{13, 133},
		artPoint{42, 54}, artPoint{50, 47})
	// Two staggered rows of four single-outline buttons.
	for _, p := range [...]artPoint{{153, 80}, {188, 70}, {223, 72}, {258, 81},
		{149, 113}, {185, 103}, {221, 105}, {260, 114}} {
		c.ellipse(p.x, p.y, 13, 8, artSecondary)
	}
	c.ellipse(91, 106, 23, 8, artOutline)
	c.path(artShaft, artPoint{91, 103}, artPoint{91, 56})
	// Paint over the shaft/top edge where the opaque colored ball meets them.
	c.ellipse(91, 47, 17, 13, artBall)
	return c
}

var quadrants = [16]rune{' ', '▘', '▝', '▀', '▖', '▌', '▞', '▛', '▗', '▚', '▐', '▜', '▄', '▙', '▟', '█'}

func (c artCanvas) glyph(x, y int) (rune, uint8) {
	var mask, ball uint8
	role := artSecondary
	for j := 0; j < 2; j++ {
		for i := 0; i < 2; i++ {
			r := c.dots[(y+j)*c.w+x+i]
			bit := uint8(1 << (j*2 + i))
			if r == artBall {
				ball |= bit
			} else if r != 0 {
				mask |= bit
				if r == artShaft || (r == artOutline && role != artShaft) {
					role = r
				}
			}
		}
	}
	if ball != 0 {
		return quadrants[ball], artBall
	}
	if mask == 0 {
		return ' ', 0
	}
	return quadrants[mask], role
}

// FightstickSculpture returns a complete centered sketch, never a cropped
// asset. Geometry is capped to keep allocation/work bounded on large screens.
// If eight separate buttons cannot fit, omit the decorative drawing.
func FightstickSculpture(width, height int, theme Theme) string {
	cols, rows := fightstickSize(width, height)
	if cols == 0 {
		return ""
	}
	c := drawFightstick(cols, rows)
	styles := [5]lipgloss.Style{
		lipgloss.NewStyle(), lipgloss.NewStyle().Foreground(theme.Muted),
		lipgloss.NewStyle().Foreground(theme.Border), lipgloss.NewStyle().Foreground(theme.Accent),
		lipgloss.NewStyle().Foreground(theme.Border),
	}
	left := (width - cols) / 2
	var out strings.Builder
	for y := 0; y < c.h; y += 2 {
		if y > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(strings.Repeat(" ", left))
		// Coalesce adjacent cells with the same semantic color.
		var run strings.Builder
		var previous uint8
		for x := 0; x < c.w; x += 2 {
			glyph, role := c.glyph(x, y)
			if role != previous && run.Len() > 0 {
				out.WriteString(styles[previous].Render(run.String()))
				run.Reset()
			}
			previous = role
			run.WriteRune(glyph)
		}
		if run.Len() > 0 {
			out.WriteString(styles[previous].Render(run.String()))
		}
		out.WriteString(strings.Repeat(" ", width-cols-left))
	}
	return out.String()
}
