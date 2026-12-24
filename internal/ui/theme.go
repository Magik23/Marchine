package ui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

type Theme struct {
	Name        string
	DisplayName string // coordinated palettes; legacy display names are unchanged
	Background  string // non-empty only for coordinated themes
	Accent      color.Color
	Accent2     color.Color
	Text        color.Color
	Muted       color.Color
	Border      color.Color
	Success     color.Color
	Warning     color.Color
	Selection   color.Color
	SelectText  color.Color
}

// compactSelection highlights the label, never its layout padding. Use the
// terminal foreground inversion for menus; data rows and active fields keep
// their existing selection styles.
func compactSelection(t Theme, label string) string {
	return lipgloss.NewStyle().Foreground(t.Text).Reverse(true).Render(strings.TrimRight(label, " "))
}

var themeOrder = func() []string {
	order := []string{"violet", "cyan", "green", "amber"}
	for _, theme := range signalThemes {
		order = append(order, theme.Name)
	}
	return order
}()

func coordinatedTheme(name string) (Theme, bool) {
	for _, theme := range signalThemes {
		if theme.Name == name {
			return theme, true
		}
	}
	return Theme{}, false
}

func ThemeByName(name string) Theme {
	name = strings.ToLower(name)
	if theme, ok := coordinatedTheme(name); ok {
		return theme
	}
	switch name {
	case "cyan":
		return Theme{
			Name: "cyan", Accent: lipgloss.Color("#2DE2E6"), Accent2: lipgloss.Color("#708BFF"),
			Text: lipgloss.Color("#D7F8FF"), Muted: lipgloss.Color("#7088A8"), Border: lipgloss.Color("#4D63C8"),
			Success: lipgloss.Color("#62F5A8"), Warning: lipgloss.Color("#FFD166"), Selection: lipgloss.Color("#2DE2E6"),
			SelectText: lipgloss.Color("#061014"),
		}
	case "green":
		return Theme{
			Name: "green", Accent: lipgloss.Color("#5CFF8D"), Accent2: lipgloss.Color("#45D9FF"),
			Text: lipgloss.Color("#D8FFE4"), Muted: lipgloss.Color("#659EA3"), Border: lipgloss.Color("#258FA8"),
			Success: lipgloss.Color("#8BFFB2"), Warning: lipgloss.Color("#FFD166"), Selection: lipgloss.Color("#5CFF8D"),
			SelectText: lipgloss.Color("#06100A"),
		}
	case "amber":
		return Theme{
			Name: "amber", Accent: lipgloss.Color("#FFB83E"), Accent2: lipgloss.Color("#FF6F91"),
			Text: lipgloss.Color("#FFE7B5"), Muted: lipgloss.Color("#B27A83"), Border: lipgloss.Color("#B9576B"),
			Success: lipgloss.Color("#B7F774"), Warning: lipgloss.Color("#FF8A5B"), Selection: lipgloss.Color("#FFB83E"),
			SelectText: lipgloss.Color("#140D03"),
		}
	default:
		return Theme{
			Name: "violet", Accent: lipgloss.Color("#F03CFF"), Accent2: lipgloss.Color("#8D7CFF"),
			Text: lipgloss.Color("#E4DEFF"), Muted: lipgloss.Color("#8880B7"), Border: lipgloss.Color("#7A4FCC"),
			Success: lipgloss.Color("#73F8B0"), Warning: lipgloss.Color("#FFD166"), Selection: lipgloss.Color("#E83BFF"),
			SelectText: lipgloss.Color("#110717"),
		}
	}
}

func NextTheme(current string) Theme {
	idx := 0
	for i, n := range themeOrder {
		if n == strings.ToLower(current) {
			idx = i
			break
		}
	}
	return ThemeByName(themeOrder[(idx+1)%len(themeOrder)])
}

// ThemeDisplayName is presentation-only. Keep the saved TOML identifiers stable.
func ThemeDisplayName(name string) string {
	name = strings.ToLower(name)
	if theme, ok := coordinatedTheme(name); ok {
		return theme.DisplayName
	}
	switch name {
	case "cyan":
		return "PLASMA"
	case "green":
		return "PHOSPHOR"
	case "amber":
		return "EMBER"
	default:
		return "MARCHINE"
	}
}
