// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/magik23/marchine/internal/gamepad"
)

const (
	virtualColumns   = 10
	virtualCellWidth = 4
	virtualGridWidth = virtualColumns * virtualCellWidth
)

// Reusable terminal-native input surface. All targets use their existing
// physical-key handlers for editing, validation, acceptance and cancellation.
var virtualKeys = []string{
	"A", "B", "C", "D", "E", "F", "G", "H", "I", "J",
	"K", "L", "M", "N", "O", "P", "Q", "R", "S", "T",
	"U", "V", "W", "X", "Y", "Z", "-", ".", "'", "/",
	"1", "2", "3", "4", "5", "6", "7", "8", "9", "0",
	"&", ":", "+", "!", "?", "(", ")", ",", "\"", "*",
	"SPACE", "DEL", "CLEAR", "APPLY",
}

// All printable ASCII punctuation and digits are available without changing
// the familiar alphabetical layout. The last symbol row is intentionally short.
var virtualSymbolKeys = []string{
	"1", "2", "3", "4", "5", "6", "7", "8", "9", "0",
	"!", "@", "#", "$", "%", "^", "&", "*", "(", ")",
	"-", "_", "=", "+", "[", "]", "{", "}", "\\", "|",
	";", ":", "'", "\"", ",", ".", "<", ">", "/", "?",
	"`", "~",
	"SPACE", "DEL", "CLEAR", "APPLY",
}

// Rows have independent lengths; the action row uses wider cells.
var virtualRowStarts = [...]int{0, 10, 20, 30, 40, 50, 54}

var virtualSymbolRowStarts = [...]int{0, 10, 20, 30, 40, 42, 46}

func (m Model) virtualLayout() ([]string, []int) {
	if m.virtualSymbols {
		return virtualSymbolKeys, virtualSymbolRowStarts[:]
	}
	return virtualKeys, virtualRowStarts[:]
}

func (m Model) virtualLabel(key string) string {
	if len(key) == 1 && !m.virtualUpper && m.virtualSearch {
		return strings.ToLower(key)
	}
	return key
}

func (m *Model) openVirtualText() bool {
	if m.confirmationPending() || m.launching || m.rotating || m.virtualSearch {
		return false
	}
	field := m.activeText()
	if field == nil {
		return false
	}
	m.virtualOrigin, m.virtualOriginCursor = *field, m.editCursor
	m.virtualSearch = true
	m.virtualUpper, m.virtualSymbols = false, false
	m.virtualKey = 0
	return true
}

func (m *Model) openVirtualSearch() bool {
	if m.screen != screenLibrary && m.screen != screenInfo {
		return false
	}
	if m.confirmationPending() || m.launching || m.rotating {
		return false
	}
	if m.activeText() == nil {
		switch m.screen {
		case screenLibrary:
			m.beginLibrarySearch()
		case screenInfo:
			m.beginInfoSearch()
		default:
			return false
		}
	}
	return m.openVirtualText()
}

// Import paths and playlist names already have an active text screen before
// the keyboard opens. Cancel the keyboard transaction first, then allow Back
// to leave the screen; Setup/game field cancellation is handled by its editor.
func (m *Model) cancelVirtualDraft(field *string) {
	*field = m.virtualOrigin
	m.editCursor = m.virtualOriginCursor
	m.virtualSearch = false
}

func (m Model) renderVirtualKeyboard() string {
	normal := lipgloss.NewStyle().Foreground(m.theme.Text)
	selected := lipgloss.NewStyle().Foreground(m.theme.SelectText).Background(m.theme.Selection).Bold(true)
	gridWidth := virtualGridWidth
	keys, starts := m.virtualLayout()
	keyLabel := func(j int) string {
		style := normal
		if j == m.virtualKey {
			style = selected
		}
		return style.Render(" " + m.virtualLabel(keys[j]) + " ")
	}
	lines := make([]string, 0, 10)
	for r := 0; r < len(starts)-1; r++ {
		start, end := starts[r], starts[r+1]
		if r == len(starts)-2 {
			lines = append(lines, "", lipgloss.NewStyle().Foreground(m.theme.Border).Render(strings.Repeat("─", gridWidth)))
			left := keyLabel(start) + "  " + keyLabel(start+1)
			right := keyLabel(start+2) + "  " + keyLabel(start+3)
			lines = append(lines, left+strings.Repeat(" ", max(0, gridWidth-lipgloss.Width(left)-lipgloss.Width(right)))+right)
			continue
		}
		var row strings.Builder
		for j := start; j < end; j++ {
			row.WriteString(pad(keyLabel(j), virtualCellWidth))
		}
		lines = append(lines, row.String())
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderVirtualKeyboardBox() string {
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(m.theme.Border).
		Width(virtualGridWidth+6).Padding(1, 2).Render(m.renderVirtualKeyboard())
}

func (m Model) renderVirtualSearchFooter() string {
	hints := []shortcutHint{
		shortcutHint{"A", "TYPE"}, shortcutHint{"X", "DEL"}, shortcutHint{"Y", "SPACE"},
		shortcutHint{"LB", "CASE"}, shortcutHint{"RB", "SYMBOLS"}, shortcutHint{"LT/RT", "CURSOR"},
		shortcutHint{"MENU", "APPLY"}, shortcutHint{"B", "BACK"},
	}
	if m.canOpenContextualHelp() {
		hints = append(hints, shortcutHint{"VIEW", "HELP"})
	}
	return m.renderShortcutHints(hints...)
}

func (m Model) virtualTextKey(key tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.activeText() != nil {
		return m.Update(key)
	}
	return m, nil
}

func (m Model) updateVirtualSearch(action gamepad.Action) (tea.Model, tea.Cmd) {
	keys, starts := m.virtualLayout()
	m.virtualKey = min(max(0, m.virtualKey), len(keys)-1)
	rows := len(starts) - 1
	row := 0
	for row+1 < rows && m.virtualKey >= starts[row+1] {
		row++
	}
	col := m.virtualKey - starts[row]
	count := starts[row+1] - starts[row]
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
		col = min(col, starts[row+1]-starts[row]-1)
	case gamepad.ActionLeft:
		col = (col - 1 + count) % count
	case gamepad.ActionRight:
		col = (col + 1) % count
	case gamepad.ActionConfirm:
		switch key := keys[m.virtualKey]; key {
		case "APPLY":
			return m.virtualTextKey(specialKey(tea.KeyEnter))
		case "SPACE":
			return m.virtualTextKey(textKey(" "))
		case "DEL":
			return m.virtualTextKey(specialKey(tea.KeyBackspace))
		case "CLEAR":
			return m.virtualTextKey(ctrlKey('u'))
		default:
			return m.virtualTextKey(textKey(m.virtualLabel(key)))
		}
	case gamepad.ActionHideNonArcade: // LB: case
		m.virtualUpper = !m.virtualUpper
		return m, nil
	case gamepad.ActionTheme: // RB: symbols
		m.virtualSymbols = !m.virtualSymbols
		m.virtualKey = 0
		return m, nil
	case gamepad.ActionToggleHints, gamepad.ActionPreviousLetter: // LT: caret
		return m.virtualTextKey(specialKey(tea.KeyLeft))
	case gamepad.ActionNextLetter: // RT: caret
		return m.virtualTextKey(specialKey(tea.KeyRight))
	case gamepad.ActionInfo: // X
		return m.virtualTextKey(specialKey(tea.KeyBackspace))
	case gamepad.ActionCategories: // Y
		return m.virtualTextKey(textKey(" "))
	case gamepad.ActionMenu:
		return m.virtualTextKey(specialKey(tea.KeyEnter))
	case gamepad.ActionView:
		if m.canOpenContextualHelp() {
			return m.Update(specialKey(tea.KeyF1))
		}
		return m, nil
	case gamepad.ActionBack, gamepad.ActionSearch:
		return m.virtualTextKey(specialKey(tea.KeyEscape))
	default:
		return m, nil
	}
	m.virtualKey = starts[row] + col
	return m, nil
}

func (m Model) updateControllerPhysicalSearch(action gamepad.Action) (tea.Model, tea.Cmd) {
	switch action {
	case gamepad.ActionConfirm, gamepad.ActionMenu:
		return m.virtualTextKey(specialKey(tea.KeyEnter))
	case gamepad.ActionToggleHints, gamepad.ActionPreviousLetter:
		return m.virtualTextKey(specialKey(tea.KeyLeft))
	case gamepad.ActionNextLetter:
		return m.virtualTextKey(specialKey(tea.KeyRight))
	case gamepad.ActionBack:
		return m.virtualTextKey(specialKey(tea.KeyEscape))
	}
	return m, nil
}

func (m Model) renderPhysicalSearchFooter() string {
	return m.pickHints(
		[]shortcutHint{{"ENTER", "APPLY"}, {"ESC", "CANCEL"}, {"CTRL+U", "CLEAR"}},
		[]shortcutHint{{controllerSearchKey(), "KEYBOARD"}, {"A", "APPLY"}, {"B", "CANCEL"}},
	)
}

func (m Model) overlayTextKeyboard(content string, w, h, top, firstBody, footerHeight int) string {
	box := m.renderVirtualKeyboardBox()
	boxHeight := lipgloss.Height(box)
	// The framed viewport has one bottom gutter. Linux also reserves a top gutter.
	footerStart := h - 1 - footerHeight
	if top != 0 {
		footerStart--
	}
	fieldRow := -1
	rows := strings.Split(content, "\n")
	for i := firstBody; i < min(len(rows), footerStart); i++ {
		if strings.Contains(ansi.Strip(rows[i]), "▌") {
			fieldRow = i
			break
		}
	}
	if fieldRow < 0 {
		// Never cover an unidentified field or a footer.
		return content
	}
	gap := 1
	if m.searchMode || m.infoSearching {
		gap = 2 // preserve the bottom border of the fixed search field
	}
	minY := fieldRow + gap
	maxY := footerStart - boxHeight
	if minY <= maxY {
		y := min(max(minY, (h-boxHeight)/2), maxY)
		return overlayAt(content, box, w, h, y)
	}
	// For a lower form field, use the space above it rather than hiding it.
	// Leave its label visible directly above the editable value.
	if fieldRow-1-boxHeight >= firstBody {
		return overlayAt(content, box, w, h, fieldRow-1-boxHeight)
	}
	return content
}
