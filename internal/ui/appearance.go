package ui

import "github.com/magik23/marchine/internal/config"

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
func (m Model) infoSettingsCount() int {
	if privateAppearance() {
		return infoSettingCount + 1
	}
	return infoSettingCount
}
func (m *Model) cycleBackground() {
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
