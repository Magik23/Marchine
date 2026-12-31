package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/magik23/marchine/internal/library"
	"strings"
)

func specialKey(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: code})
}

func textKey(text string) tea.KeyPressMsg {
	runes := []rune(text)
	if len(runes) == 0 {
		return tea.KeyPressMsg{}
	}

	return tea.KeyPressMsg(tea.Key{
		Text: text,
		Code: runes[0],
	})
}

func ctrlKey(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg(tea.Key{Code: r, Mod: tea.ModCtrl})
}

// INFO uses a compact two-column layout. Only the key, not its padding, is accented.
func (m Model) renderShortcutReference(control, action string) string {
	key := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true)
	label := lipgloss.NewStyle().Foreground(m.theme.Text)
	gap := max(1, 18-lipgloss.Width(control))
	return key.Render(control) + strings.Repeat(" ", gap) + label.Render(action)
}

func (m Model) renderMainItems(width, height int, items []library.Game) string {
	return m.renderMainItemsWithArtwork(width, height, items, true)
}

// Both input devices display the same draft in the same fixed field.
func (m Model) renderDetailGame(width, height int, g library.Game, ok bool) string {
	return m.renderDetailGameWithArtwork(width, height, g, ok, true)
}
