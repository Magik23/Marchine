// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// Entries, not pre-rendered terminal rows, are the searchable directory.
// Context headings are retained for matching commands; IDs are their stable
// positions in this directory and preserve reading anchors across resizing.
type infoEntry struct {
	section, key, detail, aliases string
}

func (m Model) infoDirectory() []infoEntry {
	triggerHelp := "Prev / Next Letter (legacy Linux mapping; HELP: reference)"
	if runtime.GOOS == "windows" {
		triggerHelp = "Switch footer hints / Categories (outside text and confirmations)"
	}
	entries := []infoEntry{
		{"DISPLAY", "Ctrl+ + / - / 0", "Font larger / smaller / reset (terminal)", "zoom"},
		{"DISPLAY", "T / Ctrl+T", "Next theme", "appearance palette color colour"},
		{"DISPLAY", "F3 / " + controllerAppearanceKey(), "Appearance: select theme or background", "palette color"},
		{"DISPLAY", "← / → / Tab", "Appearance: switch columns (D-Pad / LS left/right or View)", "theme background navigation"},
		{"DISPLAY", "Shift+T", "Previous theme", "appearance palette color colour"},
	}
	if privateAppearance() {
		entries = append(entries, infoEntry{"DISPLAY", "F11 / View+LT", "Toggle native fullscreen (hold View first, tap L2)", "window display controller"})
	}
	if runtime.GOOS == "windows" {
		entries = append(entries, infoEntry{"DISPLAY", "Ctrl+R / View+RT", "Rotate focused display", "portrait tate"})
	} else {
		entries = append(entries, infoEntry{"DISPLAY", "View+RB", "Hypr Rotate (if installed)", "portrait tate"})
	}
	entries = append(entries, []infoEntry{
		{"BASIC NAVIGATION", "↑ / ↓ / J / K", "Navigate lists", "arrows move"},
		{"BASIC NAVIGATION", "Enter", "Launch / Open / Apply", "select confirm play"},
		{"BASIC NAVIGATION", "Esc", "Back / Cancel / clear filter / exit at root", "escape"},
		{"BASIC NAVIGATION", "Home / End", "Beginning / End of list (where supported)", ""},
		{"BASIC NAVIGATION", "PgUp / PgDn", "Page navigation (library, HELP, import)", ""},
		{"BASIC NAVIGATION", "/", "Search directly in library or HELP", "find filter keyboard shortcuts commands"},
		{"BASIC NAVIGATION", "[ / ]", "Prev / Next Letter; Enter confirms, Esc cancels", "index jump"},
		{"BASIC NAVIGATION", "Tab", "Arcade / Games / Playlists; Appearance: switch columns", "source switch"},
		{"BASIC NAVIGATION", "P", "Save to Playlist", "collection"},
		{"BASIC NAVIGATION", "C", "Categories (ARCADE)", "genre filter"},
		{"BASIC NAVIGATION", "R", "Refresh Arcade Library", "reindex scan"},
		{"BASIC NAVIGATION", "S / F2", "Setup (section shortcut)", "configuration"},
		{"BASIC NAVIGATION", "F", "Switch keyboard / controller footer hints for this session", "footer display shortcuts"},
		{"BASIC NAVIGATION", "H", "Hide Non-Arcade (library, categories)", "filter"},
		{"BASIC NAVIGATION", "I / F1", "Help", "help shortcuts directory"},
		{"BASIC NAVIGATION", "F1 / X", "Help during editing/import (X deletes in virtual keyboard); Back resumes draft", "draft text import playlist"},
		{"BASIC NAVIGATION", "O / F9", "About (section shortcut)", "license"},
		{"BASIC NAVIGATION", "Ctrl+C", "Ignored; not Quit", "copy"},
		{"BASIC NAVIGATION", "Q", "Quit (confirmation: Y or select Yes)", "exit"},
		{"HELP DIRECTORY", "↑ / ↓", "Scroll reference", ""},
		{"HELP DIRECTORY", "← / → / PgUp / PgDn", "Browse reference; Home / End first / last", ""},
		{"HELP DIRECTORY", "/", "Search shortcuts, action names and descriptions", "find"},
		{"HELP DIRECTORY", "Enter / Esc", "Apply filter / Cancel: restore previous filter and position", ""},
		{"TEXT ENTRY", "← / → / Home / End", "Move the text insertion point", "cursor caret"},
		{"TEXT ENTRY", "Backspace / Delete", "Delete before / after cursor", "erase"},
		{"TEXT ENTRY", "Ctrl+U", "Clear search or text buffer; apply empty search to reset filter", "erase"},
		{"TEXT ENTRY", "Ctrl+Shift+V", "Paste (terminal)", "clipboard"},
		{"TEXT ENTRY", "Enter / Esc", "Apply search / cancel and restore previous filter", ""},
		{"PLAYLISTS", "N / R / D", "New / Rename / Delete playlist (overview)", "collection"},
		{"PLAYLISTS", "D", "Remove selected game from open playlist", "delete"},
		{"PLAYLISTS", "Y / N / Esc", "Confirm / cancel delete or removal", ""},
		{"PLAYLISTS", "Enter / Esc", "Open / Back; Save picker: add / cancel", ""},
		{"SETUP & GAME EDITOR", "↑ / ↓ / Tab / Shift+Tab", "Select field; Enter edits", ""},
		{"SETUP & GAME EDITOR", "Ctrl+S", "Save configuration or game", ""},
		{"SETUP & GAME EDITOR", "R", "Rescan Arcade library using saved paths", ""},
		{"SETUP & GAME EDITOR", "", "Save an empty primary ROM path to restore MAME auto-detection.", "rompath directory auto-detect"},
		{"SETUP & GAME EDITOR", "Enter / Esc", "Accept / cancel text edit", ""},
		{"SETUP & GAME EDITOR", "A", "Remove all games (Remove Game list)", "delete"},
		{"SETUP & GAME EDITOR", "Y / N / Esc", "Confirm / cancel removal", ""},
		{"IMPORT GAMES", "Ctrl+N", "Manual game entry from import path", "add"},
		{"IMPORT GAMES", "Enter / Esc", "Preview import / Back", ""},
		{"IMPORT GAMES", "Space / Enter", "Toggle selected candidate", ""},
		{"IMPORT GAMES", "A / N", "Select all / none", ""},
		{"IMPORT GAMES", "I / Ctrl+S", "Request import confirmation", ""},
		{"IMPORT GAMES", "Y / N / Esc", "Confirm / cancel import", ""},
		{"CONTROLLER", "D-Pad / LS ↑↓", "Navigate lists / scroll Help", ""},
		{"CONTROLLER", "D-Pad / LS ←→", "Prev / Next Letter (HELP: reference; Appearance: columns)", "index"},
		{"CONTROLLER", "A", "Launch / apply / open / accept", ""},
		{"CONTROLLER", "B", "Back / cancel / exit at root", ""},
		{"CONTROLLER", "X", "Help", "help shortcuts directory"},
		{"CONTROLLER", controllerCategoryKey(), "Categories (ARCADE)", ""},
		{"CONTROLLER", "View", "Arcade / Games / Playlists; Appearance: switch columns", "source switch"},
		{"CONTROLLER", "Menu", "About (except contextual saves and import/remove actions)", ""},
		{"CONTROLLER", "LB / RB", "Hide Non-Arcade / Next theme (except contextual actions)", "appearance"},
		{"CONTROLLER", "LT / RT", triggerHelp, "footer setup index"},
		{"CONTROLLER", "View + X / A", "Font Larger / Smaller", "zoom"},
		{"CONTROLLER", controllerPlaylistSaveKey(), "Save to Playlist", ""},
		{"CONTROLLER", "View + Menu", "Quit (confirmation)", "exit"},
		{"CONTROLLER", controllerRotationKey(), "Rotate display (platform dependent)", "portrait tate"},
		{"CONTROLLER", controllerSetupKey(), "Setup", "configuration"},
		{"CONTROLLER", controllerAppearanceKey(), "Appearance", "theme"},
		{"CONTROLLER", "View + B", "Search library or HELP with virtual keyboard", "find filter text"},
		{"CONTROLLER", "", "Hold View first for face buttons. View/Menu/RB standalone fire on release.", "chord"},
		{"CONTROLLER", "Menu", "Manual entry (import path); import confirmation (preview); remove all (Remove Game list)", ""},
		{"CONTROLLER", "A / B", "Open keyboard for editable form field / cancel", "text path"},
		{"CONTROLLER", "Menu / Y", "Arcade Setup: save paths / refresh saved paths", "configuration"},
		{"CONTROLLER", "Menu", "Game editor: save game after applying fields", "configuration"},
		{"CONTROLLER", "Y / RB / LB", "Playlist manager: create / rename / delete playlist", "collection"},
		{"CONTROLLER", "LB", "Remove selected game from open playlist", "delete"},
		{"CONTROLLER", "← / → / A / B", "Confirmations: choose NO / YES, A confirms YES, B cancels", "delete import safety"},
		{"CONTROLLER", "A / LB / RB", "Import preview: toggle candidate / all / none", ""},
		{"VIRTUAL KEYBOARD", "D-Pad / LS", "Move between keys", ""},
		{"VIRTUAL KEYBOARD", "A", "Type character or activate highlighted action", ""},
		{"VIRTUAL KEYBOARD", "X / Y", "Delete before cursor / insert space", ""},
		{"VIRTUAL KEYBOARD", "LB / RB", "Switch case / toggle symbols and digits", "uppercase lowercase punctuation"},
		{"VIRTUAL KEYBOARD", "LT / RT", "Move text cursor left / right", "caret"},
		{"VIRTUAL KEYBOARD", "APPLY / Menu", "Apply field or search; preview import path; save playlist name", ""},
		{"VIRTUAL KEYBOARD", "View / F1", "Open Help from a form keyboard; Back restores the draft and keyboard", "resume"},
		{"VIRTUAL KEYBOARD", "B", "Cancel edit and restore previous state; Back again leaves form", ""},
	}...)

	return entries
}

func infoMatch(e infoEntry, query string) bool {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return true
	}
	if utf8.RuneCountInString(query) == 1 {
		keys := strings.Split(e.key, " / ")
		for _, key := range keys {
			key = strings.ToLower(strings.TrimSpace(key))
			if key == query || key == "shift+"+query {
				return true
			}
		}
		return false
	}
	compactKey := strings.ReplaceAll(e.key, " + ", "+")
	return containsAll(strings.ToLower(strings.Join([]string{e.section, e.key, compactKey, e.detail, e.aliases}, " ")), query)
}

type infoRow struct {
	entry   int
	text    string
	heading bool
}

func (m Model) infoRows(width int, query string) []infoRow {
	var rows []infoRow
	section := ""
	entries := m.infoDirectory()
	column := 18
	for _, entry := range entries {
		column = max(column, ansi.StringWidth(entry.key)+2)
	}
	column = min(column, max(1, width/2))
	keyStyle := lipgloss.NewStyle().Foreground(m.theme.Text)
	labelStyle := lipgloss.NewStyle().Foreground(m.theme.Text)
	for i, entry := range entries {
		if !infoMatch(entry, query) {
			continue
		}
		if entry.section != section {
			if section != "" {
				rows = append(rows, infoRow{i, "", true})
			}
			section = entry.section
			rows = append(rows, infoRow{i, section, true})
		}
		if entry.key == "" {
			for _, line := range strings.Split(ansi.Wrap(entry.detail, max(1, width-column), ""), "\n") {
				rows = append(rows, infoRow{i, strings.Repeat(" ", column) + labelStyle.Render(line), false})
			}
			continue
		}
		prefix := keyStyle.Render(entry.key)
		if ansi.StringWidth(entry.key) >= column {
			for _, line := range strings.Split(ansi.Wrap(entry.key, max(1, width), ""), "\n") {
				rows = append(rows, infoRow{i, keyStyle.Render(line), false})
			}
			prefix = ""
		}
		for _, line := range strings.Split(ansi.Wrap(entry.detail, max(1, width-column), ""), "\n") {
			rows = append(rows, infoRow{i, pad(prefix, column) + labelStyle.Render(line), false})
			prefix = ""
		}
	}
	return rows
}

func (m Model) infoCapacity(width, height int) int {
	// Border, padding, fixed search field and one breathing row.
	return max(1, height-8)
}

func (m Model) infoGeometry() (int, int) {
	w, h, top := m.interactionGeometry()
	fw, hint := m.footerGeometry(w, top)
	base := m
	if m.infoSearching {
		base.infoSearching = false
	}
	footer := m.pageFooter(base.renderInfoFooter(fw), hint, fw)
	return w, availableBodyHeight(h, top, 12, m.renderHeader(w, h), m.renderSourceTabsCount(w, 0), footer)
}

func infoPageStart(page, count, size int) int {
	return min(max(0, page), max(0, count-size))
}

// An anchor distinguishes headings, separators and wrapped shortcut rows.
// The top sentinel preserves the beginning even when the viewport changes.
type infoAnchor struct {
	entry, line         int
	heading, blank, top bool
}

func infoAnchorAt(rows []infoRow, start int) infoAnchor {
	if len(rows) == 0 || start == 0 {
		return infoAnchor{top: true}
	}
	row := rows[start]
	anchor := infoAnchor{entry: row.entry, heading: row.heading, blank: row.heading && row.text == ""}
	for i := start - 1; i >= 0 && rows[i].entry == row.entry; i-- {
		if rows[i].heading == row.heading && (!row.heading || (rows[i].text == "") == anchor.blank) {
			anchor.line++
		}
	}
	return anchor
}

func infoAnchorPosition(rows []infoRow, anchor infoAnchor, size int) int {
	if anchor.top {
		return 0
	}
	last := -1
	for i, row := range rows {
		if row.entry != anchor.entry || row.heading != anchor.heading || (row.heading && (row.text == "") != anchor.blank) {
			continue
		}
		last = i
		if anchor.line == 0 {
			break
		}
		anchor.line--
	}
	return infoPageStart(max(0, last), len(rows), size)
}

func (m Model) infoPageAnchor() infoAnchor {
	w, h := m.infoGeometry()
	rows := m.infoRows(w-6, m.infoQuery)
	return infoAnchorAt(rows, infoPageStart(m.infoHelpPage, len(rows), m.infoCapacity(w, h)))
}

func (m Model) infoRestorePage(anchor infoAnchor) int {
	w, h := m.infoGeometry()
	return infoAnchorPosition(m.infoRows(w-6, m.infoQuery), anchor, m.infoCapacity(w, h))
}

func (m *Model) beginInfoSearch() {
	m.infoOrigin = m.infoPageAnchor()
	m.infoPreviousQuery = m.infoQuery
	m.infoSearching = true
	m.editCursor = 0
}

func (m *Model) finishInfoSearch(accept bool) {
	m.virtualSearch, m.infoSearching = false, false
	if accept {
		m.infoHelpPage = 0
	} else {
		m.infoQuery = m.infoPreviousQuery
		m.infoHelpPage = m.infoRestorePage(m.infoOrigin)
	}
	m.infoPreviousQuery = ""
}

func (m Model) updateInfoSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.finishInfoSearch(false)
	case "enter":
		m.finishInfoSearch(true)
	default:
		m.editText(&m.infoQuery, msg, 120)
	}
	return m, nil
}

func (m Model) renderInfo(width, height int) string {
	t := m.theme
	inner := width - 6
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	rows := m.infoRows(inner, m.infoQuery)
	size := m.infoCapacity(width, height)
	start := infoPageStart(m.infoHelpPage, len(rows), size)
	if m.infoSearching {
		start = 0
	}
	body := []string{m.renderSearchField(inner, m.infoQuery, "Search Help", m.infoSearching), ""}
	if len(rows) == 0 {
		body = append(body, muted.Render("No matching shortcuts"))
	}
	for _, row := range rows[start:min(len(rows), start+size)] {
		if row.heading {
			body = append(body, muted.Bold(true).Render(row.text))
		} else {
			body = append(body, row.text)
		}
	}
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).
		Width(width).Height(height).Padding(1, 2).Render(strings.Join(body, "\n"))
}

func printableSearchText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, value)
}
