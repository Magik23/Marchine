// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/magik23/marchine/internal/gamepad"
)

const virtualColumns = 10

// A search-only, terminal-native input surface. Both consumers use the
// existing physical-key handler for editing, deleting and finishing.
var virtualKeys = []string{
	"A", "B", "C", "D", "E", "F", "G", "H", "I", "J",
	"K", "L", "M", "N", "O", "P", "Q", "R", "S", "T",
	"U", "V", "W", "X", "Y", "Z", "-", ".", "'", "/",
	"1", "2", "3", "4", "5", "6", "7", "8", "9", "0",
	"&", ":", "+", "!", "?", "(", ")", ",", "\"", "*",
	"SPACE", "DEL", "CLEAR", "APPLY",
}

// Rows have independent lengths; the action row uses wider cells.
var virtualRowStarts = [...]int{0, 10, 20, 30, 40, 50, 54}

func (m *Model) openVirtualSearch() bool {
	if m.exitPending || m.launching || m.rotating || m.playlistRemovePending {
		return false
	}
	switch m.screen {
	case screenLibrary:
		m.beginLibrarySearch()
	case screenInfo:
		if !m.infoSearching {
			m.beginInfoSearch()
		}
	default:
		return false
	}
	m.virtualSearch = true
	m.virtualKey = 0
	return true
}

func (m Model) renderVirtualKeyboard(width int) string {
	normal := lipgloss.NewStyle().Foreground(m.theme.Text)
	selected := lipgloss.NewStyle().Foreground(m.theme.SelectText).Background(m.theme.Selection).Bold(true)
	cell := max(5, min(7, width/virtualColumns))
	gridWidth := cell * virtualColumns
	keyLabel := func(j int) string {
		style := normal
		if j == m.virtualKey {
			style = selected
		}
		return style.Render(" " + virtualKeys[j] + " ")
	}
	lines := make([]string, 0, 10)
	for r := 0; r < len(virtualRowStarts)-1; r++ {
		start, end := virtualRowStarts[r], virtualRowStarts[r+1]
		if r == len(virtualRowStarts)-2 {
			lines = append(lines, "", lipgloss.NewStyle().Foreground(m.theme.Border).Render(strings.Repeat("─", gridWidth)))
			left := keyLabel(start) + "  " + keyLabel(start+1)
			right := keyLabel(start+2) + "  " + keyLabel(start+3)
			lines = append(lines, left+strings.Repeat(" ", max(0, gridWidth-lipgloss.Width(left)-lipgloss.Width(right)))+right)
			continue
		}
		var row strings.Builder
		for j := start; j < end; j++ {
			row.WriteString(pad(keyLabel(j), cell))
		}
		lines = append(lines, row.String())
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderSearchBox(width int) string {
	inner := max(5, min(7, (width-8)/virtualColumns)) * virtualColumns
	query, title := m.search, "SEARCH GAMES"
	if m.screen == screenInfo {
		query, title = m.infoQuery, "SEARCH HELP"
	}
	accent := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true)
	if !m.virtualSearch {
		inner = min(50, width-8)
	}
	field := tailFit(query, inner-1) + accent.Render("▌")
	body := accent.Render(title) + "\n\n" + pad(field, inner)
	if m.virtualSearch {
		body += "\n" + lipgloss.NewStyle().Foreground(m.theme.Border).Render(strings.Repeat("─", inner)) + "\n\n" + m.renderVirtualKeyboard(inner)
	}
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(m.theme.Border).
		Width(inner+6).Padding(1, 2).Render(body)
}

func (m Model) renderVirtualSearchFooter() string {
	return strings.Join([]string{m.renderShortcutHint(shortcutHint{"X", "DEL"}), m.renderShortcutHint(shortcutHint{"Y", "SPACE"}), m.renderShortcutHint(shortcutHint{"MENU", "APPLY"}), m.renderShortcutHint(shortcutHint{"B", "BACK"})}, lipgloss.NewStyle().Foreground(m.theme.Muted).Render(" · "))
}

func (m Model) searchKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.screen == screenInfo && m.infoSearching {
		return m.updateInfoSearch(key)
	}
	if m.screen == screenLibrary && m.searchMode {
		return m.updateSearch(key)
	}
	return m, nil
}

func (m Model) updateVirtualSearch(action gamepad.Action) (tea.Model, tea.Cmd) {
	rows := len(virtualRowStarts) - 1
	row := 0
	for row+1 < rows && m.virtualKey >= virtualRowStarts[row+1] {
		row++
	}
	col := m.virtualKey - virtualRowStarts[row]
	count := virtualRowStarts[row+1] - virtualRowStarts[row]
	switch action {
	case gamepad.ActionUp, gamepad.ActionDown:
		oldRow := row
		if action == gamepad.ActionUp {
			row = (row - 1 + rows) % rows
		} else {
			row = (row + 1) % rows
		}
		// Map by horizontal position when entering or leaving the wider action row.
		if row == rows-1 {
			switch {
			case col < 2:
				col = 0
			case col < 5:
				col = 1
			case col < 8:
				col = 2
			default:
				col = 3
			}
		} else if oldRow == rows-1 {
			col = [...]int{0, 2, 7, 9}[col]
		}
		col = min(col, virtualRowStarts[row+1]-virtualRowStarts[row]-1)
	case gamepad.ActionLeft:
		col = (col - 1 + count) % count
	case gamepad.ActionRight:
		col = (col + 1) % count
	case gamepad.ActionConfirm:
		switch key := virtualKeys[m.virtualKey]; key {
		case "APPLY":
			return m.searchKey(specialKey(tea.KeyEnter))
		case "SPACE":
			return m.searchKey(textKey(" "))
		case "DEL":
			return m.searchKey(specialKey(tea.KeyBackspace))
		case "CLEAR":
			return m.searchKey(tea.KeyPressMsg(tea.Key{Code: 'u', Mod: tea.ModCtrl}))
		default:
			return m.searchKey(textKey(strings.ToLower(key)))
		}
	case gamepad.ActionInfo: // X
		return m.searchKey(specialKey(tea.KeyBackspace))
	case gamepad.ActionCategories: // Y
		return m.searchKey(textKey(" "))
	case gamepad.ActionMenu:
		return m.searchKey(specialKey(tea.KeyEnter))
	case gamepad.ActionBack, gamepad.ActionSearch:
		return m.searchKey(specialKey(tea.KeyEscape))
	default:
		return m, nil
	}
	m.virtualKey = virtualRowStarts[row] + col
	return m, nil
}

func (m Model) updateControllerPhysicalSearch(action gamepad.Action) (tea.Model, tea.Cmd) {
	switch action {
	case gamepad.ActionConfirm:
		return m.searchKey(specialKey(tea.KeyEnter))
	case gamepad.ActionBack:
		return m.searchKey(specialKey(tea.KeyEscape))
	}
	return m, nil
}
