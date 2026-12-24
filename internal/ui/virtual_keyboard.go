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
	"1", "2", "3", "4", "5", "6", "7", "8", "9", "0",
	"Q", "W", "E", "R", "T", "Y", "U", "I", "O", "P",
	"A", "S", "D", "F", "G", "H", "J", "K", "L", "-",
	"Z", "X", "C", "V", "B", "N", "M", ".", "'", "/",
	"&", ":", "+", "!", "?", "(", ")", "SPACE", "DEL", "CLEAR",
}

func (m *Model) openVirtualSearch() bool {
	if m.exitPending || m.launching || m.rotating || m.playlistRemovePending {
		return false
	}
	switch m.screen {
	case screenLibrary:
		m.letterJump = ""
		m.searchMode = true
		m.status = "SEARCH"
	case screenInfo:
		if !m.infoSearching {
			m.beginInfoSearch()
		}
	default:
		return false
	}
	m.virtualSearch = true
	m.virtualKey = 10
	return true
}

func (m Model) renderVirtualKeyboard(width int) string {
	normal := lipgloss.NewStyle().Foreground(m.theme.Text)
	selected := lipgloss.NewStyle().Foreground(m.theme.SelectText).Background(m.theme.Selection).Bold(true)
	muted := lipgloss.NewStyle().Foreground(m.theme.Muted)
	// Six cells per key, so all five rows fit at the shared 80-column minimum.
	cell := max(5, min(7, width/virtualColumns))
	lines := make([]string, 0, 6)
	for i := 0; i < len(virtualKeys); i += virtualColumns {
		var row strings.Builder
		for j := i; j < i+virtualColumns; j++ {
			style := normal
			if j == m.virtualKey {
				style = selected
			}
			row.WriteString(style.Render(pad(virtualKeys[j], cell)))
		}
		lines = append(lines, row.String())
	}
	lines = append(lines, muted.Render(trim("A Type  X Delete  Y Space  LT/RT Results  Menu Done  B Back", width)))
	return strings.Join(lines, "\n")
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
	rows := len(virtualKeys) / virtualColumns
	row, col := m.virtualKey/virtualColumns, m.virtualKey%virtualColumns
	switch action {
	case gamepad.ActionUp:
		row = (row - 1 + rows) % rows
	case gamepad.ActionDown:
		row = (row + 1) % rows
	case gamepad.ActionLeft:
		col = (col - 1 + virtualColumns) % virtualColumns
	case gamepad.ActionRight:
		col = (col + 1) % virtualColumns
	case gamepad.ActionConfirm:
		switch key := virtualKeys[m.virtualKey]; key {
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
	case gamepad.ActionPreviousLetter:
		return m.searchKey(specialKey(tea.KeyUp))
	case gamepad.ActionNextLetter:
		return m.searchKey(specialKey(tea.KeyDown))
	case gamepad.ActionMenu:
		return m.searchKey(specialKey(tea.KeyEnter))
	case gamepad.ActionBack, gamepad.ActionSearch:
		return m.searchKey(specialKey(tea.KeyEscape))
	default:
		return m, nil
	}
	m.virtualKey = row*virtualColumns + col
	return m, nil
}

func (m Model) updateControllerPhysicalSearch(action gamepad.Action) (tea.Model, tea.Cmd) {
	switch action {
	case gamepad.ActionUp, gamepad.ActionPreviousLetter:
		return m.searchKey(specialKey(tea.KeyUp))
	case gamepad.ActionDown, gamepad.ActionNextLetter:
		return m.searchKey(specialKey(tea.KeyDown))
	case gamepad.ActionConfirm:
		return m.searchKey(specialKey(tea.KeyEnter))
	case gamepad.ActionBack:
		return m.searchKey(specialKey(tea.KeyEscape))
	}
	return m, nil
}
