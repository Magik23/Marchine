package ui

import (
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
)

// PLAYLISTS is a third, user-curated source. Its library is unified: MAME ROMs
// and configured GAMES launch through their existing mechanisms. Playlist
// management never changes the underlying game/ROM files or launch commands.
func (m *Model) openPlaylistManager() {
	m.source = library.SourcePlaylists
	m.screen = screenPlaylists
	m.clearPlaylistResume()
	m.playlistRemovePending = false
	m.playlistDeletePending = false
	m.searchMode = false
	m.search = ""
	m.cursor = 0
	m.normalizePlaylistCursor()
}

// Source changes suspend an open collection; Back explicitly closes it.
// The playlist index is stable while away: creation, rename and deletion
// are only available in the manager, after closing the open collection.
func (m *Model) clearPlaylistResume() {
	m.playlistIndex = -1
	m.playlistResumeCursor = 0
	m.playlistResumeSearch = ""
	m.playlistResumeGameID = ""
}

func (m *Model) rememberPlaylistSource() {
	if m.playlistIndex < 0 {
		return
	}
	m.playlistResumeCursor = m.cursor
	m.playlistResumeSearch = m.search
	m.playlistResumeGameID = ""
	if game, ok := m.selected(); ok {
		m.playlistResumeGameID = game.ID
	}
}

func (m *Model) resumePlaylistSource() {
	if m.playlistIndex < 0 || m.playlistIndex >= len(m.cfg.Playlists) {
		m.openPlaylistManager()
		return
	}
	m.source = library.SourcePlaylists
	m.screen = screenLibrary
	m.playlistCursor = m.playlistIndex
	m.playlistRemovePending = false
	m.playlistDeletePending = false
	m.searchMode = false
	m.virtualSearch = false
	m.letterJump = ""
	m.filter = ""
	m.search = m.playlistResumeSearch
	m.cursor = m.playlistResumeCursor
	for i, game := range m.filtered() {
		if game.ID == m.playlistResumeGameID {
			m.cursor = i
			break
		}
	}
	m.normalizeCursor()
	m.status = "PLAYLIST · " + m.cfg.Playlists[m.playlistIndex].Name
}

func (m *Model) normalizePlaylistCursor() {
	if len(m.cfg.Playlists) == 0 || m.playlistCursor < 0 {
		m.playlistCursor = 0
	} else if m.playlistCursor >= len(m.cfg.Playlists) {
		m.playlistCursor = len(m.cfg.Playlists) - 1
	}
}

func (m *Model) openPlaylistSave() {
	if m.source == library.SourcePlaylists || m.screen != screenLibrary {
		return
	}
	game, ok := m.selected()
	if !ok {
		m.status = "NO GAME SELECTED"
		return
	}
	if len(m.cfg.Playlists) == 0 {
		m.status = "CREATE A PLAYLIST IN PLAYLISTS FIRST"
		return
	}
	m.playlistSaveGame = game
	m.playlistCursor = 0
	m.screen = screenPlaylistSave
	m.status = "SAVE TO PLAYLIST"
}

// Missing references remain visible and nonlaunchable, retaining the original
// display name so temporarily disconnected drives/ROMs don't erase curation.
func (m Model) playlistGames() []library.Game {
	if m.playlistIndex < 0 || m.playlistIndex >= len(m.cfg.Playlists) {
		return nil
	}
	byID := make(map[string]library.Game, len(m.arcade)+len(m.games))
	for _, game := range m.arcade {
		byID[game.ID] = game
	}
	for _, game := range m.games {
		byID[game.ID] = game
	}
	entries := m.cfg.Playlists[m.playlistIndex].Items
	out := make([]library.Game, 0, len(entries))
	for _, entry := range entries {
		if game, ok := byID[entry.ID]; ok {
			out = append(out, game)
		} else {
			source := library.SourceGames
			if strings.HasPrefix(entry.ID, "mame:") {
				source = library.SourceArcade
			}
			name := entry.Name
			if name == "" {
				name = entry.ID
			}
			out = append(out, library.Game{ID: entry.ID, Name: name + " [UNAVAILABLE]", Source: source})
		}
	}
	return out
}

func (m *Model) savePlaylists(next config.Config) bool {
	if m.demo {
		m.status = "PLAYLIST EDIT DISABLED IN DEMO MODE"
		return false
	}
	if err := config.SaveChecked(m.configPath, &next); err != nil {
		m.status = "PLAYLIST SAVE FAILED: " + err.Error()
		return false
	}
	m.cfg = next
	m.status = "READY"
	return true
}

func (m Model) updatePlaylists(input keyInput) (tea.Model, tea.Cmd) {
	var msg routedKey
	if m.playlistDeletePending {
		msg = m.routeKey(input, bindConfirm)
	} else {
		msg = m.routeKey(input, bindPlaylists)
	}
	m.normalizePlaylistCursor()
	key := msg.id
	if m.playlistDeletePending {
		if len(m.cfg.Playlists) == 0 {
			m.playlistDeletePending = false
			return m, nil
		}
		switch key {
		case "confirm_yes":
			idx := m.playlistCursor
			next := m.cfg
			next.Playlists = append([]config.PlaylistConfig(nil), m.cfg.Playlists[:idx]...)
			next.Playlists = append(next.Playlists, m.cfg.Playlists[idx+1:]...)
			if m.savePlaylists(next) {
				m.normalizePlaylistCursor()
				m.playlistDeletePending = false
				cmd := m.showTemporaryNotice("PLAYLIST DELETED")
				return m, cmd
			}
			m.playlistDeletePending = false
		case "confirm_no":
			m.playlistDeletePending = false
		}
		return m, nil
	}
	switch key {
	case "quit":
		return m.requestExit()
	case "cycle_source":
		m.toggleSource()
	case "back":
		return m.requestExit()
	case "navigate_up", "previous_field":
		if len(m.cfg.Playlists) > 0 {
			m.playlistCursor = (m.playlistCursor - 1 + len(m.cfg.Playlists)) % len(m.cfg.Playlists)
		}
	case "navigate_down":
		if len(m.cfg.Playlists) > 0 {
			m.playlistCursor = (m.playlistCursor + 1) % len(m.cfg.Playlists)
		}
	case "first":
		m.playlistCursor = 0
	case "last":
		if len(m.cfg.Playlists) > 0 {
			m.playlistCursor = len(m.cfg.Playlists) - 1
		}
	case "confirm":
		if len(m.cfg.Playlists) == 0 {
			m.beginPlaylistName(-1)
		} else {
			m.playlistIndex = m.playlistCursor
			m.cursor, m.search = 0, ""
			m.screen = screenLibrary
			m.status = "PLAYLIST · " + m.cfg.Playlists[m.playlistIndex].Name
		}
	case "new_playlist":
		m.beginPlaylistName(-1)
	case "rename_playlist":
		if len(m.cfg.Playlists) > 0 {
			m.beginPlaylistName(m.playlistCursor)
		}
	case "delete_playlist":
		if len(m.cfg.Playlists) > 0 {
			m.playlistDeletePending = true
			m.confirmYes = false
			m.status = "CONFIRM PLAYLIST DELETION"
		}
	}
	return m, nil
}

func (m *Model) beginPlaylistName(idx int) {
	if m.demo {
		m.status = "PLAYLIST EDIT DISABLED IN DEMO MODE"
		return
	}
	m.playlistEditIndex = idx
	m.editCursor = 0
	m.virtualSearch = false
	m.playlistName = ""
	if idx >= 0 {
		m.playlistName = m.cfg.Playlists[idx].Name
	}
	m.screen = screenPlaylistName
	m.status = "PLAYLIST NAME"
}

func (m Model) updatePlaylistName(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindPlaylistText)
	switch msg.id {
	case "text_cancel":
		if m.virtualSearch {
			m.cancelVirtualDraft(&m.playlistName)
			return m, nil
		}
		m.screen = screenPlaylists
		m.status = "READY"
	case "text_accept":
		name := strings.TrimSpace(m.playlistName)
		if name == "" {
			m.status = "PLAYLIST NAME IS REQUIRED"
			return m, nil
		}
		if utf8.RuneCountInString(name) > 48 {
			m.status = "PLAYLIST NAME TOO LONG (48 MAX)"
			return m, nil
		}
		for i, list := range m.cfg.Playlists {
			if i != m.playlistEditIndex && strings.EqualFold(name, strings.TrimSpace(list.Name)) {
				m.status = "PLAYLIST NAME ALREADY EXISTS"
				return m, nil
			}
		}
		next := m.cfg
		next.Playlists = append([]config.PlaylistConfig(nil), m.cfg.Playlists...)
		if m.playlistEditIndex < 0 {
			next.Playlists = append(next.Playlists, config.PlaylistConfig{Name: name})
		} else if m.playlistEditIndex < len(next.Playlists) {
			next.Playlists[m.playlistEditIndex].Name = name
		} else {
			m.status = "PLAYLIST NO LONGER EXISTS"
			return m, nil
		}
		if m.savePlaylists(next) {
			if m.playlistEditIndex < 0 {
				m.playlistCursor = len(m.cfg.Playlists) - 1
			}
			m.screen = screenPlaylists
			m.virtualSearch = false
			cmd := m.showTemporaryNotice("PLAYLIST SAVED · " + name)
			return m, cmd
		}
	default:
		m.editText(&m.playlistName, msg, 0)
	}
	return m, nil
}

func (m Model) updatePlaylistSave(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindPlaylistSave)
	if len(m.cfg.Playlists) == 0 {
		m.screen = screenLibrary
		m.status = "CREATE A PLAYLIST IN PLAYLISTS FIRST"
		return m, nil
	}
	m.normalizePlaylistCursor()
	switch msg.id {
	case "quit":
		return m.requestExit()
	case "back":
		m.screen = screenLibrary
		m.status = "READY"
	case "navigate_up", "previous_field":
		m.playlistCursor = (m.playlistCursor - 1 + len(m.cfg.Playlists)) % len(m.cfg.Playlists)
	case "navigate_down", "next_field":
		m.playlistCursor = (m.playlistCursor + 1) % len(m.cfg.Playlists)
	case "first":
		m.playlistCursor = 0
	case "last":
		m.playlistCursor = len(m.cfg.Playlists) - 1
	case "confirm":
		idx := m.playlistCursor
		game := m.playlistSaveGame
		for _, item := range m.cfg.Playlists[idx].Items {
			if item.ID == game.ID {
				m.status = "ALREADY IN · " + m.cfg.Playlists[idx].Name
				return m, nil
			}
		}
		next := m.cfg
		next.Playlists = append([]config.PlaylistConfig(nil), m.cfg.Playlists...)
		next.Playlists[idx].Items = append(append([]config.PlaylistItem(nil), next.Playlists[idx].Items...), config.PlaylistItem{ID: game.ID, Name: game.Name})
		if m.savePlaylists(next) {
			m.screen = screenLibrary
			cmd := m.showTemporaryNotice("SAVED TO · " + m.cfg.Playlists[idx].Name)
			return m, cmd
		}
	}
	return m, nil
}

func (m Model) playlistRemovalName() string {
	if m.playlistIndex >= 0 && m.playlistIndex < len(m.cfg.Playlists) {
		for _, item := range m.cfg.Playlists[m.playlistIndex].Items {
			if item.ID == m.playlistRemoveID && item.Name != "" {
				return item.Name
			}
		}
	}
	return m.playlistRemoveID
}

func (m Model) renderPlaylistRemoval(background string, w, h int) string {
	title := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true).Render("REMOVE FROM PLAYLIST?")
	name := lipgloss.NewStyle().Foreground(m.theme.Text).Render(trim(displayText(m.playlistRemovalName()), min(42, w-10)))
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(m.theme.Border).
		Width(min(46, w-4)).Padding(1, 2).Align(lipgloss.Center).
		Render(title + "\n" + name + "\n\n" + m.confirmationChoices())
	return centerOverlay(background, box, w, h)
}

func (m *Model) removePlaylistSelected() tea.Cmd {
	if m.playlistIndex < 0 || m.playlistIndex >= len(m.cfg.Playlists) {
		return nil
	}
	id := m.playlistRemoveID
	if id == "" {
		return nil
	}
	name := m.playlistRemovalName()
	next := m.cfg
	next.Playlists = append([]config.PlaylistConfig(nil), m.cfg.Playlists...)
	old := next.Playlists[m.playlistIndex].Items
	next.Playlists[m.playlistIndex].Items = make([]config.PlaylistItem, 0, len(old))
	for _, item := range old {
		if item.ID != id {
			next.Playlists[m.playlistIndex].Items = append(next.Playlists[m.playlistIndex].Items, item)
		}
	}
	if m.savePlaylists(next) {
		m.normalizeCursor()
		return m.showTemporaryNotice("REMOVED FROM PLAYLIST · " + name)
	}
	return nil
}

// Playlist manager and its nested dialogs use the same full-width framed
// viewport as the other Marchine screens. The short selectable list remains
// intentionally compact; the surrounding border must not be compacted.
func (m Model) renderPlaylistPanel(width, height int, title string, rows []string, cursor int, notice string) string {
	t := m.theme
	accent := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	normal := lipgloss.NewStyle().Foreground(t.Text)
	selected := lipgloss.NewStyle().Foreground(t.SelectText).Background(t.Selection).Bold(true)
	warn := lipgloss.NewStyle().Foreground(t.Warning)

	// Border + two cells of padding on each side. The content never
	// consumes cells that belong to the enclosing frame.
	innerW := max(1, width-6)
	listW := min(innerW, 60)
	var b strings.Builder
	b.WriteString(accent.Render(trim(displayText(title), innerW)))
	b.WriteString("\n\n")
	if notice != "" {
		b.WriteString(warn.Render(trim(notice, innerW)))
		b.WriteString("\n\n")
	}
	if len(rows) == 0 && m.screen == screenPlaylists {
		label := "NO PLAYLISTS YET · PRESS " + m.kLabel("new_playlist") + " TO CREATE ONE"
		if m.controllerHints {
			label = "NO PLAYLISTS YET · PRESS " + m.pLabel("new_playlist") + " TO CREATE ONE"
		}
		b.WriteString(muted.Render(trim(label, innerW)))
	}
	visible := max(1, height-7)
	if notice != "" {
		visible = max(1, visible-2)
	}
	start := max(0, cursor-visible+1)
	for i := start; i < len(rows) && i < start+visible; i++ {
		row := pad(trim(rows[i], listW-2), listW-2)
		if i == cursor {
			if m.screen == screenPlaylistName {
				b.WriteString(selected.Render("> " + row))
			} else if m.screen == screenPlaylists {
				nameWidth := min(44, max(12, width-26))
				nameWidth = min(nameWidth, listW-2)
				label := "> " + ansi.Cut(row, 0, nameWidth)
				b.WriteString(pad(compactSelection(t, label), nameWidth+2) + normal.Render(ansi.Cut(row, nameWidth, listW-2)))
			} else {
				b.WriteString(compactSelection(t, "> "+row))
			}
		} else {
			b.WriteString(normal.Render("  " + row))
		}
		b.WriteByte('\n')
	}
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).
		Width(max(20, width)).Height(max(10, height)).Padding(1, 2).Render(b.String())
}

func (m Model) renderPlaylists(width, height int) string {
	rows := make([]string, 0, len(m.cfg.Playlists))
	for _, p := range m.cfg.Playlists {
		label := "GAMES"
		if len(p.Items) == 1 {
			label = "GAME"
		}
		count := groupedCount(len(p.Items)) + " " + label
		nameWidth := min(44, max(12, width-26))
		rows = append(rows, pad(trim(displayText(p.Name), nameWidth), nameWidth)+"  "+count)
	}
	notice := ""
	if m.playlistDeletePending && m.playlistCursor >= 0 && m.playlistCursor < len(m.cfg.Playlists) {
		notice = "DELETE '" + displayText(m.cfg.Playlists[m.playlistCursor].Name) + "'?    " + m.confirmationChoices()
	}
	if strings.Contains(m.status, "FAILED") && notice == "" {
		notice = displayText(m.status)
	}
	return m.renderPlaylistPanel(width, height, "PLAYLISTS", rows, m.playlistCursor, notice)
}

func (m Model) renderPlaylistName(width, height int) string {
	heading := "NEW PLAYLIST"
	if m.playlistEditIndex >= 0 {
		heading = "RENAME PLAYLIST"
	}
	content := m.renderEditValue(m.playlistName, min(width-6, 60)-2)
	notice := ""
	if strings.Contains(m.status, "REQUIRED") || strings.Contains(m.status, "EXISTS") || strings.Contains(m.status, "LONG") || strings.Contains(m.status, "FAILED") {
		notice = displayText(m.status)
	}
	return m.renderPlaylistPanel(width, height, heading, []string{content}, 0, notice)
}

func (m Model) renderPlaylistSave(width, height int) string {
	rows := make([]string, 0, len(m.cfg.Playlists))
	for _, p := range m.cfg.Playlists {
		marker := ""
		for _, item := range p.Items {
			if item.ID == m.playlistSaveGame.ID {
				marker = " [ADDED]"
				break
			}
		}
		rows = append(rows, displayText(p.Name)+marker)
	}
	notice := ""
	if strings.Contains(m.status, "ALREADY") || strings.Contains(m.status, "FAILED") {
		notice = displayText(m.status)
	}
	return m.renderPlaylistPanel(width, height, "SAVE TO PLAYLIST · "+trim(displayText(m.playlistSaveGame.Name), 32), rows, m.playlistCursor, notice)
}

func (m Model) renderPlaylistFooter(width int) string {
	switch m.screen {
	case screenPlaylists:
		if m.playlistDeletePending {
			return m.confirmationHints()
		}
		if len(m.cfg.Playlists) == 0 {
			return m.pickHints(
				[]shortcutHint{{m.acceptLabel(), "NEW"}, {m.kLabel("cycle_source"), "SOURCE"}, {m.kLabel("open_help"), "HELP"}, {m.kLabel("quit"), "QUIT"}},
				[]shortcutHint{{m.pLabel("confirm"), "NEW"}, {m.pLabel("cycle_source"), "SOURCE"}, {m.helpPadLabel(), "HELP"}, {m.pLabel("quit"), "QUIT"}},
			)
		}
		if m.controllerHints {
			return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "OPEN"}, shortcutHint{m.pLabel("new_playlist"), "NEW"}, shortcutHint{m.pLabel("rename_playlist"), "RENAME"}, shortcutHint{m.pLabel("delete_playlist"), "DELETE"}, shortcutHint{m.pLabel("cycle_source"), "SOURCE"}, shortcutHint{m.helpPadLabel(), "HELP"}, shortcutHint{m.pLabel("quit"), "QUIT"})
		}
		return m.renderShortcutHintsFit(width,
			[]shortcutHint{{m.acceptLabel(), "OPEN"}, {m.kLabel("new_playlist"), "NEW"}, {m.kLabel("rename_playlist"), "RENAME"}, {m.kLabel("delete_playlist"), "DELETE"}, {m.kLabel("cycle_source"), "SOURCE"}, {m.kLabel("open_help"), "HELP"}, {m.kLabel("quit"), "QUIT"}},
		)
	case screenPlaylistName:
		if m.virtualSearch {
			return m.renderVirtualSearchFooter()
		}
		if m.controllerHints {
			return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "KEYBOARD"}, shortcutHint{m.pLabel("text_toggle_hints"), "HINTS"}, shortcutHint{m.pLabel("text_apply"), "SAVE"}, shortcutHint{m.pLabel("back"), "CANCEL"}, shortcutHint{m.helpPadLabel(), "HELP"})
		}
		return m.renderShortcutHints(shortcutHint{m.acceptLabel(), "SAVE"}, shortcutHint{m.backLabel(), "CANCEL"}, shortcutHint{m.kLabel("text_toggle_hints"), "HINTS"}, shortcutHint{m.kLabel("contextual_help"), "HELP"})
	case screenPlaylistSave:
		return m.pickHints([]shortcutHint{{m.acceptLabel(), "ADD"}, {m.backLabel(), "CANCEL"}, {m.kLabel("open_help"), "HELP"}}, []shortcutHint{{m.pLabel("confirm"), "ADD"}, {m.pLabel("back"), "CANCEL"}, {m.helpPadLabel(), "HELP"}})
	}
	return ""
}
