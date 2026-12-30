// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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

// Playlist names already have an active text screen before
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
		shortcutHint{m.pLabel("virtual_type"), "TYPE"}, shortcutHint{m.pLabel("virtual_delete"), "DEL"}, shortcutHint{m.pLabel("virtual_space"), "SPACE"},
		shortcutHint{m.pLabel("virtual_case"), "CASE"}, shortcutHint{m.pLabel("virtual_symbols"), "SYMBOLS"}, shortcutHint{m.pLabel("text_caret_left") + "/" + m.pLabel("text_caret_right"), "CURSOR"},
		shortcutHint{m.pLabel("virtual_apply"), "APPLY"}, shortcutHint{m.pLabel("virtual_cancel"), "BACK"},
	}
	if m.canOpenContextualHelp() {
		hints = append(hints, shortcutHint{m.pLabel("virtual_help"), "HELP"})
	}
	return m.renderShortcutHints(hints...)
}

func (m Model) virtualTextKey(key routedKey) (tea.Model, tea.Cmd) {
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
			return m.virtualTextKey(actionKey("text_accept"))
		case "SPACE":
			return m.virtualTextKey(routedKey{raw: tea.Key{Text: " "}})
		case "DEL":
			return m.virtualTextKey(actionKey("text_delete_before"))
		case "CLEAR":
			return m.virtualTextKey(actionKey("text_clear"))
		default:
			return m.virtualTextKey(routedKey{raw: tea.Key{Text: m.virtualLabel(key)}})
		}
	case gamepad.ActionHideNonArcade: // LB: case
		m.virtualUpper = !m.virtualUpper
		return m, nil
	case gamepad.ActionTheme: // RB: symbols
		m.virtualSymbols = !m.virtualSymbols
		m.virtualKey = 0
		return m, nil
	case gamepad.ActionToggleHints, gamepad.ActionPreviousLetter: // LT: caret
		return m.virtualTextKey(actionKey("text_left"))
	case gamepad.ActionNextLetter: // RT: caret
		return m.virtualTextKey(actionKey("text_right"))
	case gamepad.ActionInfo: // X
		return m.virtualTextKey(actionKey("text_delete_before"))
	case gamepad.ActionCategories: // Y
		return m.virtualTextKey(routedKey{raw: tea.Key{Text: " "}})
	case gamepad.ActionMenu:
		return m.virtualTextKey(actionKey("text_accept"))
	case gamepad.ActionView:
		if m.canOpenContextualHelp() {
			return m.Update(actionKey("contextual_help"))
		}
		return m, nil
	case gamepad.ActionBack, gamepad.ActionSearch:
		return m.virtualTextKey(actionKey("text_cancel"))
	default:
		return m, nil
	}
	m.virtualKey = starts[row] + col
	return m, nil
}

func (m Model) updateControllerPhysicalSearch(action gamepad.Action) (tea.Model, tea.Cmd) {
	switch action {
	case gamepad.ActionConfirm, gamepad.ActionMenu:
		return m.virtualTextKey(actionKey("text_accept"))
	case gamepad.ActionLeft, gamepad.ActionToggleHints, gamepad.ActionPreviousLetter:
		return m.virtualTextKey(actionKey("text_left"))
	case gamepad.ActionRight, gamepad.ActionNextLetter:
		return m.virtualTextKey(actionKey("text_right"))
	case gamepad.ActionBack:
		return m.virtualTextKey(actionKey("text_cancel"))
	}
	return m, nil
}

func (m Model) renderPhysicalSearchFooter() string {
	return m.pickHints(
		[]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.backLabel(), "CANCEL"}, {m.kLabel("text_clear"), "CLEAR"}, {m.kLabel("text_toggle_hints"), "HINTS"}},
		[]shortcutHint{{m.pLabel("search"), "KEYBOARD"}, {m.pLabel("confirm"), "APPLY"}, {m.pLabel("back"), "CANCEL"}, {m.pLabel("text_toggle_hints"), "HINTS"}},
	)
}

// The virtual keyboard intentionally takes focus at the center of the viewport.
// Keeping its location predictable is more important than preserving a field or
// artwork beneath the opaque rectangle. Never paint over the navigation footer.
func (m Model) overlayTextKeyboard(content string, w, h, top, footerHeight int) string {
	box := m.renderVirtualKeyboardBox()
	bw, bh := lipgloss.Width(box), lipgloss.Height(box)
	y := (h - bh) / 2
	if bw > w || bh > h || y < top || y+bh > h-1-footerHeight {
		return content
	}
	return centerOverlay(content, box, w, h)
}
