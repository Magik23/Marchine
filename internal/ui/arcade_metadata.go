package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/library"
)

type libraryColumn struct {
	label string
	width int
}

// Widths are terminal cells, not pixels. Keep secondary metadata out of
// compact lists and reveal manufacturer and category together on wide lists.
func libraryListColumns(width int, source library.Source) []libraryColumn {
	if width < 120 {
		return []libraryColumn{{"NAME", width}}
	}
	// Allocate the usable cells after the three inter-column separators.
	usable := width - 3
	year := usable * 8 / 100
	maker := usable * 27 / 100
	category := usable * 15 / 100
	makerLabel := "MANUFACTURER"
	if source == library.SourceGames {
		makerLabel = "DEVELOPER"
	} else if source == library.SourcePlaylists {
		makerLabel = "COMPANY"
	}
	return []libraryColumn{{"NAME", usable - year - maker - category}, {"YEAR", year}, {makerLabel, maker}, {"CATEGORY", category}}
}

func libraryListRow(cols []libraryColumn, g library.Game, source library.Source, marker string, header bool) string {
	// Mixed playlists retain each game’s original source.
	if source == library.SourcePlaylists {
		source = g.Source
	}
	var cells []string
	for _, c := range cols {
		var v string
		if header {
			v = c.label
		} else {
			switch c.label {
			case "NAME":
				v = marker + trim(displayText(g.Name), c.width-2)
			case "YEAR":
				if source == library.SourceGames {
					if g.PCMetadata != nil {
						v = g.PCMetadata.Year
					}
				} else {
					v = g.Year
				}
			case "MANUFACTURER":
				v = g.Manufacturer
			case "DEVELOPER", "COMPANY":
				if source == library.SourceGames {
					if g.PCMetadata != nil {
						v = g.PCMetadata.Developer
					}
				} else if source == library.SourceArcade {
					v = g.Manufacturer
				}
			case "CATEGORY":
				if source == library.SourceGames {
					v = strings.Join(g.PCCategories, ", ")
				} else {
					v = g.Category
				}
			}
		}
		cells = append(cells, pad(displayText(v), c.width))
	}
	return strings.Join(cells, " ")
}

func arcadeDetailLines(g library.Game, width int) []string {
	var lines []string
	add := func(values ...string) {
		var parts []string
		for _, v := range values {
			if strings.TrimSpace(v) != "" {
				parts = append(parts, displayText(v))
			}
		}
		if len(parts) > 0 {
			joined := strings.Join(parts, " · ")
			if len(parts) > 1 && ansi.StringWidth(joined) > width {
				for _, part := range parts {
					lines = append(lines, strings.Split(ansi.Wrap(part, width, ""), "\n")...)
				}
			} else {
				lines = append(lines, strings.Split(ansi.Wrap(joined, width, ""), "\n")...)
			}
		}
	}
	add(g.Year, g.Manufacturer)
	players := ""
	if g.Players == 1 {
		players = "1 player"
	} else if g.Players > 1 {
		players = fmt.Sprintf("%d players", g.Players)
	}
	category := g.Category
	if category == "UNCLASSIFIED" {
		category = ""
	}
	add(category, players)
	orientation := g.Orientation
	switch orientation {
	case "H":
		orientation = "Horizontal"
	case "V":
		orientation = "Vertical"
	case "Mixed":
		orientation = "Mixed orientation"
	case "":
		if g.Vertical {
			orientation = "Vertical"
		}
	}
	add(orientation, g.Video)
	add(strings.ReplaceAll(g.Controls, "only_buttons · ", ""))
	return lines
}

func detailStatusVisible(status string) bool {
	status = strings.TrimSpace(status)
	if status == "" || status == "READY" || status == "SEARCH" || strings.HasPrefix(status, "THEME ·") {
		return false
	}
	for _, word := range []string{"FAILED", "ERROR", "NOT FOUND", "UNAVAILABLE", "NO ROMS", "INVALID", "INDEX", "REFRESH", "LAUNCH", "RETURNED"} {
		if strings.Contains(status, word) {
			return true
		}
	}
	return strings.HasPrefix(status, "CREATE A PLAYLIST") || strings.HasPrefix(status, "SAVED TO") || strings.HasPrefix(status, "REMOVED FROM PLAYLIST")
}
