// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"runtime"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// activeText is the existing draft for the focused field, never a second input.
func (m *Model) activeText() *string {
	switch m.screen {
	case screenLibrary:
		if m.searchMode {
			return &m.search
		}
	case screenInfo:
		if m.infoSearching {
			return &m.infoQuery
		}
	case screenSetup:
		if m.setupEditing {
			return &m.setupBuffer
		}
	case screenGameEditor:
		if m.gameEditing {
			return &m.gameBuffer
		}
	case screenGameImportPath:
		return &m.importPattern
	case screenPlaylistName:
		return &m.playlistName
	}
	return nil
}

func (m Model) textLimit() int {
	if m.screen == screenInfo {
		return 120
	}
	return 0
}

func (m *Model) insertText(field *string, value string, limit int) {
	runes := []rune(*field)
	if m.screen == screenLibrary || m.screen == screenInfo {
		value = printableSearchText(value)
	}
	insert := []rune(value)
	if limit > 0 {
		insert = insert[:min(len(insert), max(0, limit-len(runes)))]
	}
	m.editCursor = min(max(0, m.editCursor), len(runes))
	i := len(runes) - m.editCursor
	*field = string(runes[:i]) + string(insert) + string(runes[i:])
}

// Return true only for mutations, so live search does not reset its selection
// when the user merely moves the insertion point.
func (m *Model) editText(field *string, msg tea.KeyPressMsg, limit int) bool {
	runes := []rune(*field)
	m.editCursor = min(max(0, m.editCursor), len(runes))
	i := len(runes) - m.editCursor
	switch msg.String() {
	case "left":
		m.editCursor = min(len(runes), m.editCursor+1)
	case "right":
		m.editCursor = max(0, m.editCursor-1)
	case "home":
		m.editCursor = len(runes)
	case "end":
		m.editCursor = 0
	case "backspace":
		if i > 0 {
			*field = string(runes[:i-1]) + string(runes[i:])
			return true
		}
	case "delete":
		if i < len(runes) {
			*field = string(runes[:i]) + string(runes[i+1:])
			m.editCursor--
			return true
		}
	case "ctrl+u":
		*field = ""
		m.editCursor = 0
		return true
	case "up", "down", "pgup", "pgdown":
		// The text owns focus; never navigate underlying results.
	default:
		if msg.Text != "" {
			before := *field
			m.insertText(field, msg.Text, limit)
			return before != *field
		}
	}
	return false
}

// One terminal-cell viewport around the actual insertion point. Never slice
// byte offsets or assume one rune occupies one cell.
func (m Model) renderEditValue(value string, width int) string {
	if width <= 0 {
		return ""
	}
	runes := []rune(value)
	i := len(runes) - min(max(0, m.editCursor), len(runes))
	visible := func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return '�'
	}
	left, right := strings.Map(visible, string(runes[:i])), strings.Map(visible, string(runes[i:]))
	room := width - 1
	// Prefer a meaningful prefix, but reserve space on the right when editing
	// inside a long string. At End, this behaves like the original tailFit.
	rightRoom := min(ansi.StringWidth(right), room)
	if ansi.StringWidth(left) > room-rightRoom {
		rightRoom = min(rightRoom, room/2)
	}
	left = tailFit(left, room-rightRoom)
	right = trim(right, max(0, room-ansi.StringWidth(left)))
	return left + "▌" + right
}

// Help can suspend an editor (including its overlay) without sharing its
// cursor or keyboard page with Help's own independent search field.
type suspendedTextEdit struct {
	active, virtual, upper, symbols bool
	key, cursor, originCursor       int
	origin                          string
}

func (m *Model) suspendTextEdit() {
	m.suspendedEdit = suspendedTextEdit{
		active: true, virtual: m.virtualSearch, upper: m.virtualUpper, symbols: m.virtualSymbols,
		key: m.virtualKey, cursor: m.editCursor, originCursor: m.virtualOriginCursor, origin: m.virtualOrigin,
	}
	m.virtualSearch = false
	m.editCursor = 0
}

func (m *Model) restoreTextEdit() {
	draft := m.suspendedEdit
	if !draft.active {
		return
	}
	m.virtualSearch, m.virtualUpper, m.virtualSymbols = draft.virtual, draft.upper, draft.symbols
	m.virtualKey, m.editCursor = draft.key, draft.cursor
	m.virtualOrigin, m.virtualOriginCursor = draft.origin, draft.originCursor
	m.suspendedEdit = suspendedTextEdit{}
}

func ctrlKey(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: r, Mod: tea.ModCtrl})
}

// Keep the mode notice and hint presentation session-local.
func (m Model) toggleFooterHints() (tea.Model, tea.Cmd) {
	var anchor infoAnchor
	guideAnchor := 0
	if m.screen == screenGuide && m.guideReading {
		guideAnchor = m.guideReadingAnchor()
	}
	if m.screen == screenInfo {
		anchor = m.infoPageAnchor()
	}
	m.controllerHints = !m.controllerHints
	if m.screen == screenGuide && m.guideReading {
		m.guideOffset = m.guideRestoreOffset(guideAnchor)
	}
	if m.screen == screenInfo {
		m.infoHelpPage = m.infoRestorePage(anchor)
	}
	label := "KEYBOARD SHORTCUTS"
	if m.controllerHints {
		label = "CONTROLLER SHORTCUTS"
	}
	cmd := m.showTemporaryNotice(label)
	return m, cmd
}

func (m Model) confirmationPending() bool {
	return m.exitPending || m.gameDeletePending || m.gameDeleteAllPending || m.importConfirm || m.playlistDeletePending || m.playlistRemovePending
}

// Confirmations keep the keyboard Y/N path intact. Controller A is accepted
// only after explicitly selecting YES; B cancels without moving the target.
func (m Model) confirmationHints() string {
	if !m.controllerHints {
		return m.renderShortcutHints(shortcutHint{"Y", "YES"}, shortcutHint{"N", "NO"}, shortcutHint{"ESC", "CANCEL"})
	}
	return m.renderShortcutHints(shortcutHint{"←→", "CHOOSE"}, shortcutHint{"A", "CONFIRM"}, shortcutHint{"B", "CANCEL"})
}

func (m Model) confirmationChoices() string {
	no, yes := "NO", "YES"
	if m.confirmYes {
		yes = compactSelection(m.theme, yes)
	} else {
		no = compactSelection(m.theme, no)
	}
	return strings.Join([]string{no, yes}, "    ")
}

func controllerSetupKey() string {
	if runtime.GOOS == "windows" {
		return "VIEW+LB"
	}
	return "" // Linux has no standalone controller Setup chord yet.
}

func controllerCategoryKey() string {
	if runtime.GOOS == "windows" {
		return "RT"
	}
	return "Y"
}
func controllerPlaylistSaveKey() string {
	if runtime.GOOS == "windows" {
		return "LB"
	}
	return "VIEW+Y"
}
func controllerSearchKey() string {
	if runtime.GOOS == "windows" {
		return "Y"
	}
	return "VIEW+B"
}
func controllerAboutKey() string {
	if runtime.GOOS == "windows" {
		return "VIEW+B"
	}
	return "MENU"
}
func controllerGuideKey() string {
	if runtime.GOOS == "windows" {
		return "VIEW+Y"
	}
	return "A"
}

func controllerAppearanceKey() string {
	if runtime.GOOS == "windows" {
		return "View+RB"
	}
	return "View+LB"
}

func controllerRotationKey() string {
	if runtime.GOOS == "windows" {
		return "View+RT"
	}
	return "View+RB"
}
