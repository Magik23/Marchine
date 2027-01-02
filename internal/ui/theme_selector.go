// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/magik23/marchine/internal/config"
)

type themeNoticeExpiredMsg struct{ id uint64 }

func themeIndex(name string) int {
	for i, id := range themeOrder {
		if id == name {
			return i
		}
	}
	return 0
}

func (m *Model) cycleTheme() tea.Cmd {
	return m.stepTheme(1)
}

func (m *Model) stepTheme(delta int) tea.Cmd {
	n := len(themeOrder)
	return m.applyTheme(themeOrder[(themeIndex(m.theme.Name)+delta+n)%n])
}

// One persistence and appearance path, regardless of input device.
func (m *Model) applyTheme(name string) tea.Cmd {
	if name == m.theme.Name && !m.themeSaveFailed {
		return nil
	}
	m.theme = ThemeByName(name)
	next := m.cfg.Clone()
	next.Theme = m.theme.Name
	notice := "THEME: " + ThemeDisplayName(m.theme.Name)
	m.themeSaveFailed = false
	if !m.demo {
		if err := config.SaveChecked(m.configPath, &next); err != nil {
			m.themeSaveFailed = true
			m.setStatus("THEME SAVE FAILED: " + err.Error())
			notice += " (not saved)"
		} else {
			m.cfg = next
			if strings.HasPrefix(m.status, "THEME SAVE FAILED:") {
				m.setStatus("READY")
			}
		}
	} else {
		m.cfg = next
	}
	return m.showTemporaryNotice(notice)
}

// Share the footer notice and expiry generation across transient feedback.
func (m *Model) showTemporaryNotice(notice string) tea.Cmd {
	m.themeNotice = notice
	m.themeNoticeID++
	id := m.themeNoticeID
	return tea.Tick(2500*time.Millisecond, func(time.Time) tea.Msg {
		return themeNoticeExpiredMsg{id: id}
	})
}

func (m Model) canThemeShortcut() bool {
	if m.contextualHelpActive() || m.searchMode || m.infoSearching || m.virtualSearch || m.confirmationPending() || m.launching || m.rotating {
		return false
	}
	if m.screen == screenGuide {
		// A guide opened over a suspended operation must not discard it.
		if n := len(m.overlayHistory); n > 0 {
			m.screen = m.overlayHistory[n-1]
			m.overlayHistory = m.overlayHistory[:n-1]
			return m.canThemeShortcut()
		}
		return true
	}
	switch m.screen {
	case screenLibrary, screenPlaylists, screenCategories, screenCredits, screenInfo, screenAppearance:
		return true
	case screenSetup:
		return !m.setupEditing
	}
	return false
}

// Reading over a suspended form may change the theme, but cannot switch
// to a section that would overwrite the form's state.
func (m Model) canCycleTheme() bool {
	if m.confirmationPending() || m.launching || m.rotating || m.activeText() != nil || m.virtualSearch {
		return false
	}
	return m.screen == screenGuide || m.screen == screenInfo || m.canThemeShortcut()
}

// Use a currently empty separator row above the footer. Neither the artwork,
// status messages nor the footer itself move as the notice appears/expires.
func (m Model) renderThemeNotice(content string, w, footerHeight int) string {
	notice := displayText(m.themeNotice)
	if notice == "" && m.bindingWarning != "" {
		notice = "KEYBINDINGS WARNING · SEE HELP"
	}
	if notice == "" || m.exitPending {
		return content
	}
	rows := strings.Split(content, "\n")
	// Linux retains two trailing blank rows in its ordinary frame;
	// Windows retains one. Locate the actual footer, not an assumed row.
	end := len(rows) - 1
	for end >= 0 && strings.TrimSpace(ansi.Strip(rows[end])) == "" {
		end--
	}
	row := end - footerHeight
	// Prefer the first empty row below the body, leaving a gap above hints.
	for row > 0 && strings.TrimSpace(ansi.Strip(rows[row])) == "" && strings.TrimSpace(ansi.Strip(rows[row-1])) == "" {
		row--
	}
	if row < 0 || row >= len(rows) || strings.TrimSpace(ansi.Strip(rows[row])) != "" {
		return content
	}
	label := lipgloss.NewStyle().Foreground(m.theme.Accent2).Render(trim(notice, w-4))
	rows[row] = strings.Repeat(" ", max(1, w-2-lipgloss.Width(label))) + label + "  "
	return strings.Join(rows, "\n")
}

func (m Model) interactionGeometry() (width, height, top int) {
	w, h := m.width, m.height
	if w < minTerminalWidth {
		w = minTerminalWidth
	}
	if h < minTerminalHeight {
		h = minTerminalHeight
	}
	top = platformTopGutter()
	return w - 2, h - 1 - top, top
}

func (m *Model) openAppearance() {
	m.openOverlay(screenAppearance)
	m.appearanceGroup = 0
	m.appearanceCursor = [2]int{themeIndex(m.theme.Name), 0}
	for i, name := range backgroundNames {
		if name == m.cfg.WindowsBackground {
			m.appearanceCursor[1] = i
		}
	}
}

func (m Model) updateAppearance(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindAppearance)
	group := m.appearanceGroup
	count := len(themeOrder)
	if group == 1 {
		count = len(backgroundNames)
	}
	switch msg.id {
	case "back":
		m.closeOverlay()
	case "quit":
		return m.requestExit()
	case "navigate_left", "navigate_right", "next_field", "previous_field":
		m.appearanceGroup = 1 - group
	case "navigate_up":
		m.appearanceCursor[group] = (m.appearanceCursor[group] + count - 1) % count
	case "navigate_down":
		m.appearanceCursor[group] = (m.appearanceCursor[group] + 1) % count
	case "confirm":
		if group == 0 {
			cmd := m.applyTheme(themeOrder[m.appearanceCursor[0]])
			return m, cmd
		}
		cmd := m.applyBackground(backgroundNames[m.appearanceCursor[1]])
		return m, cmd
	}
	return m, nil
}

func (m Model) renderAppearance(width, height int) string {
	t := m.theme
	inner := width - 6
	left := (inner - 3) / 2
	right := inner - left - 3
	room := max(1, height-9)
	heading := lipgloss.NewStyle().Foreground(t.Muted).Bold(true)
	normal := lipgloss.NewStyle().Foreground(t.Text)
	lists := [2][]string{themeOrder, backgroundNames}
	columns := [2][]string{}
	for group, names := range lists {
		cw := left
		title := "Themes"
		if group == 1 {
			cw = right
			title = "Backgrounds"
		}
		columns[group] = append(columns[group], heading.Render(pad(title, cw)))
		cursor := m.appearanceCursor[group]
		start := max(0, cursor-room+1)
		// Match Theme is a behavior, not a fixed background. Reserve a
		// visual separator only while both kinds of choices are visible.
		visible := room
		if group == 1 && start == 0 && room >= 3 && len(names) > 1 {
			if cursor >= room-1 {
				start = 1
			} else {
				visible--
			}
		}
		for i := start; i < min(len(names), start+visible); i++ {
			if group == 1 && start == 0 && i == 1 && room >= 3 {
				columns[group] = append(columns[group], "")
			}
			name := names[i]
			label := ThemeDisplayName(name)
			chosen := name == m.theme.Name
			if group == 1 {
				label = backgroundLabel(name)
				chosen = name == m.cfg.WindowsBackground || (name == "match" && m.cfg.WindowsBackground == "")
			}
			prefix := "  "
			if chosen {
				prefix = "✓ "
			}
			line := trim(prefix+label, cw)
			if group == m.appearanceGroup && i == cursor {
				line = compactSelection(t, line)
			} else {
				line = normal.Render(line)
			}
			columns[group] = append(columns[group], pad(line, cw))
		}
	}
	rows := []string{heading.Render("APPEARANCE"), ""}
	for i := 0; i < max(len(columns[0]), len(columns[1])); i++ {
		a, b := strings.Repeat(" ", left), ""
		if i < len(columns[0]) {
			a = columns[0][i]
		}
		if i < len(columns[1]) {
			b = columns[1][i]
		}
		rows = append(rows, a+"   "+b)
	}
	if strings.Contains(m.status, "SAVE FAILED") {
		rows = append(rows, normal.Render(trim(displayText(m.status), inner)))
	}
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).Width(width).Height(height).Padding(1, 2).Render(strings.Join(rows, "\n"))
}
