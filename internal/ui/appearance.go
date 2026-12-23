package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/magik23/marchine/internal/config"
)

// Bubble Tea owns OSC 10/11 and resets them when the view relinquishes the
// colors or the program exits. Do not write global terminal settings.
func coordinatedView(v tea.View, t Theme) tea.View {
	if t.Background != "" {
		v.BackgroundColor = lipgloss.Color(t.Background)
		v.ForegroundColor = t.Text
	}
	return v
}

func themeCanvas(name string) string {
	switch name {
	case "cyan":
		return "#071016"
	case "green":
		return "#08110C"
	case "amber":
		return "#140F08"
	default:
		return "#100C15"
	}
}

var backgroundNames = []string{"match", "black", "navy", "charcoal", "amber night"}

func backgroundLabel(name string) string {
	switch name {
	case "black":
		return "ORIGINAL DARK"
	case "navy":
		return "MIDNIGHT NAVY"
	case "charcoal":
		return "CHARCOAL"
	case "amber night":
		return "AMBER NIGHT"
	default:
		return "MATCH THEME"
	}
}

func canvasFor(theme, background string) string {
	if palette, ok := coordinatedTheme(theme); ok {
		return palette.Background
	}
	switch background {
	case "black":
		return "#0C0C0C"
	case "navy":
		return "#0B1321"
	case "charcoal":
		return "#17191D"
	case "amber night":
		return "#1B1208"
	default:
		return themeCanvas(theme)
	}
}

// Fixed canvas preferences continue to apply only to the four legacy themes.
// The saved preference is retained when visiting a coordinated theme.
func (m Model) hasBackgroundSetting() bool {
	return privateAppearance() && m.theme.Background == ""
}
func (m Model) infoSettingsCount() int {
	if m.hasBackgroundSetting() {
		return infoSettingCount + 1
	}
	return infoSettingCount
}
func (m *Model) cycleBackground() {
	if m.theme.Background != "" {
		return
	}
	index := 0
	for i, name := range backgroundNames {
		if name == m.cfg.WindowsBackground {
			index = i
			break
		}
	}
	next := backgroundNames[(index+1)%len(backgroundNames)]
	before := m.cfg.WindowsBackground
	m.cfg.WindowsBackground = next
	m.status = "BACKGROUND · " + backgroundLabel(next)
	if !m.demo {
		if err := config.Save(m.configPath, m.cfg); err != nil {
			m.cfg.WindowsBackground = before
			m.status = "BACKGROUND SAVE FAILED: " + err.Error()
		}
	}
}
