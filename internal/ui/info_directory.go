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
// positions in this directory and let Enter return to the unfiltered entry.
type infoEntry struct {
	section, key, detail, aliases string
}

func (m Model) infoDirectory() []infoEntry {
	entries := []infoEntry{
		{"DISPLAY", "Ctrl+ + / - / 0", "Font larger / smaller / reset (terminal)", "zoom"},
		{"DISPLAY", "T / Ctrl+T", "Next theme", "appearance palette color colour"},
		{"DISPLAY", "F3 / View+LB", "Appearance: select theme or background", "palette color"},
		{"DISPLAY", "← / → / Tab", "Appearance: switch columns (D-Pad / LS left/right or View)", "theme background navigation"},
		{"DISPLAY", "Shift+T", "Previous theme", "appearance palette color colour"},
	}
	if privateAppearance() {
		entries = append(entries, infoEntry{"DISPLAY", "F11", "Toggle native fullscreen", "window display"})
	}
	if runtime.GOOS == "windows" {
		entries = append(entries, infoEntry{"DISPLAY", "Ctrl+R / View+RB", "Rotate focused display", "portrait tate"})
	} else {
		entries = append(entries, infoEntry{"DISPLAY", "View+RB", "Hypr Rotate (if installed)", "portrait tate"})
	}
	entries = append(entries, []infoEntry{
		{"BASIC NAVIGATION", "↑ / ↓ / J / K", "Navigate lists", "arrows move"},
		{"BASIC NAVIGATION", "Enter", "Launch / Open / Apply", "select confirm play"},
		{"BASIC NAVIGATION", "Esc", "Back / Cancel / clear filter / exit at root", "escape"},
		{"BASIC NAVIGATION", "Home / End", "Beginning / End of list (where supported)", ""},
		{"BASIC NAVIGATION", "PgUp / PgDn", "Page navigation (library, HELP, import)", ""},
		{"BASIC NAVIGATION", "/", "Search library or HELP", "find filter keyboard shortcuts commands"},
		{"BASIC NAVIGATION", "[ / ]", "Prev / Next Letter; Enter confirms, Esc cancels", "index jump"},
		{"BASIC NAVIGATION", "Tab", "Arcade / Games / Playlists; Appearance: switch columns", "source switch"},
		{"BASIC NAVIGATION", "P", "Save to Playlist", "collection"},
		{"BASIC NAVIGATION", "C", "Categories (ARCADE)", "genre filter"},
		{"BASIC NAVIGATION", "R", "Refresh Arcade Library", "reindex scan"},
		{"BASIC NAVIGATION", "S / F2", "Setup (section shortcut)", "configuration"},
		{"BASIC NAVIGATION", "H", "Hide Non-Arcade (library, categories)", "filter"},
		{"BASIC NAVIGATION", "I / F1", "Help", "help shortcuts directory"},
		{"BASIC NAVIGATION", "F1 / X", "Help during editing or import; Back resumes the operation", "draft text import playlist"},
		{"BASIC NAVIGATION", "O / F9", "About (section shortcut)", "license"},
		{"BASIC NAVIGATION", "Ctrl+C", "Ignored; not Quit", "copy"},
		{"BASIC NAVIGATION", "Q", "Quit (confirmation: Y or select Yes)", "exit"},
		{"HELP DIRECTORY", "↑ / ↓", "Scroll reference", ""},
		{"HELP DIRECTORY", "← / → / PgUp / PgDn", "Browse reference; Home / End first / last", ""},
		{"HELP DIRECTORY", "/", "Search shortcuts, action names and descriptions", "find"},
		{"HELP DIRECTORY", "↑ / ↓ / PgUp / PgDn", "Scroll search results (Home / End first / last)", ""},
		{"HELP DIRECTORY", "Enter / Esc", "Done: jump to match / Cancel: restore position", ""},
		{"TEXT ENTRY", "Backspace", "Delete last character", "erase"},
		{"TEXT ENTRY", "Ctrl+U", "Clear search or text buffer", "erase"},
		{"TEXT ENTRY", "Ctrl+Shift+V", "Paste (terminal)", "clipboard"},
		{"TEXT ENTRY", "Enter / Esc", "Finish library search (keep filter); Esc cancels forms", ""},
		{"TEXT ENTRY", "↑ / ↓", "Navigate library matches while search is focused", ""},
		{"PLAYLISTS", "N / R / D", "New / Rename / Delete playlist (overview)", "collection"},
		{"PLAYLISTS", "D", "Remove selected game from open playlist", "delete"},
		{"PLAYLISTS", "Y / N / Esc", "Confirm / cancel delete or removal (keyboard only)", ""},
		{"PLAYLISTS", "Enter / Esc", "Open / Back; Save picker: add / cancel", ""},
		{"SETUP & GAME EDITOR", "↑ / ↓ / Tab / Shift+Tab", "Select field; Enter edits", ""},
		{"SETUP & GAME EDITOR", "Ctrl+S", "Save configuration or game", ""},
		{"SETUP & GAME EDITOR", "R", "Rescan Arcade library using saved paths", ""},
		{"SETUP & GAME EDITOR", "", "Save an empty primary ROM path to restore MAME auto-detection.", "rompath directory auto-detect"},
		{"SETUP & GAME EDITOR", "Enter / Esc", "Accept / cancel text edit", ""},
		{"SETUP & GAME EDITOR", "A", "Remove all games (Remove Game list)", "delete"},
		{"SETUP & GAME EDITOR", "Y / N / Esc", "Confirm / cancel removal (keyboard only)", ""},
		{"IMPORT GAMES", "Ctrl+N", "Manual game entry from import path", "add"},
		{"IMPORT GAMES", "Enter / Esc", "Preview import / Back", ""},
		{"IMPORT GAMES", "Space / Enter", "Toggle selected candidate", ""},
		{"IMPORT GAMES", "A / N", "Select all / none", ""},
		{"IMPORT GAMES", "I / Ctrl+S", "Request import confirmation", ""},
		{"IMPORT GAMES", "Y / N / Esc", "Confirm / cancel import (keyboard only)", ""},
		{"CONTROLLER", "D-Pad / LS ↑↓", "Navigate lists / scroll Help", ""},
		{"CONTROLLER", "D-Pad / LS ←→", "Prev / Next Letter (HELP: reference; Appearance: columns)", "index"},
		{"CONTROLLER", "A", "Launch / apply / open / accept", ""},
		{"CONTROLLER", "B", "Back / cancel / exit at root", ""},
		{"CONTROLLER", "X", "Help", "help shortcuts directory"},
		{"CONTROLLER", "Y", "Categories (ARCADE)", ""},
		{"CONTROLLER", "View", "Arcade / Games / Playlists; Appearance: switch columns", "source switch"},
		{"CONTROLLER", "Menu", "About (where available)", ""},
		{"CONTROLLER", "LB / RB", "Hide Non-Arcade / Next theme", "appearance"},
		{"CONTROLLER", "LT / RT", "Prev / Next Letter (HELP: reference)", "index"},
		{"CONTROLLER", "View + X / A", "Font Larger / Smaller", "zoom"},
		{"CONTROLLER", "View + Y", "Save to Playlist", ""},
		{"CONTROLLER", "View + Menu", "Quit (confirmation)", "exit"},
		{"CONTROLLER", "View + RB", "Rotate display (platform dependent)", "portrait tate"},
		{"CONTROLLER", "View + B", "Search library or HELP with virtual keyboard", "find filter text"},
		{"CONTROLLER", "", "Hold View first for face buttons. View/Menu/RB standalone fire on release.", "chord"},
		{"CONTROLLER", "Menu", "Manual entry (import path); import confirmation (preview); remove all (Remove Game list)", ""},
		{"CONTROLLER", "A / B", "Accept / cancel text forms; destructive actions require keyboard Y", ""},
		{"CONTROLLER", "A", "Toggle candidate / Menu requests confirmation in import preview", ""},
		{"VIRTUAL KEYBOARD", "D-Pad / LS", "Move between keys", ""},
		{"VIRTUAL KEYBOARD", "A", "Type highlighted key", ""},
		{"VIRTUAL KEYBOARD", "X / Y", "Delete last character / insert space", ""},
		{"VIRTUAL KEYBOARD", "LT / RT", "Navigate live results", ""},
		{"VIRTUAL KEYBOARD", "Menu", "Finish search (never launches a game)", ""},
		{"VIRTUAL KEYBOARD", "B", "Close library keyboard / cancel HELP search", ""},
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

func (m Model) infoBreathing(height int) int {
	if m.virtualSearch && m.infoSearching && height < 20 {
		return 0
	}
	return 2
}

func (m Model) infoCapacity(width, height int) int {
	// Border, padding, search field, two breathing rows,
	// and optional inline keyboard. At the supported minimum, all these
	// remain visible alongside at least one reference row.
	room := height - 7 - m.infoBreathing(height)
	if m.virtualSearch && m.infoSearching {
		room -= lipgloss.Height(m.renderVirtualKeyboard(width - 6))
	}
	return max(1, room)
}

func (m Model) infoGeometry() (int, int) {
	w, h, top := m.interactionGeometry()
	fw, hint := m.footerGeometry(w, top)
	footer := m.pageFooter(m.renderInfoFooter(fw), hint, fw)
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
	rows := m.infoRows(w-6, "")
	return infoAnchorAt(rows, infoPageStart(m.infoHelpPage, len(rows), m.infoCapacity(w, h)))
}

func (m Model) infoRestorePage(anchor infoAnchor) int {
	w, h := m.infoGeometry()
	return infoAnchorPosition(m.infoRows(w-6, ""), anchor, m.infoCapacity(w, h))
}

func (m Model) infoPageFor(entry int) int {
	return m.infoRestorePage(infoAnchor{entry: entry})
}

func (m Model) infoSearchAnchor() infoAnchor {
	w, h := m.infoGeometry()
	rows := m.infoRows(w-6, m.infoQuery)
	return infoAnchorAt(rows, infoPageStart(m.infoSearchTop, len(rows), m.infoCapacity(w, h)))
}

func (m Model) infoSearchPosition(anchor infoAnchor) int {
	w, h := m.infoGeometry()
	return infoAnchorPosition(m.infoRows(w-6, m.infoQuery), anchor, m.infoCapacity(w, h))
}

func (m *Model) beginInfoSearch() {
	m.infoOrigin = m.infoPageAnchor()
	m.infoSearching = true
	m.infoQuery = ""
	m.infoSearchTop = 0
}

func (m *Model) appendInfoQuery(value string) {
	for _, r := range value {
		if utf8.RuneCountInString(m.infoQuery) >= 120 {
			break
		}
		if unicode.IsPrint(r) {
			m.infoQuery += string(r)
		}
	}
	m.infoSearchTop = 0
}

func (m *Model) finishInfoSearch(accept bool) {
	w, h := m.infoGeometry()
	rows := m.infoRows(w-6, m.infoQuery)
	origin := m.infoOrigin
	if accept && len(rows) > 0 {
		top := min(max(0, m.infoSearchTop), max(0, len(rows)-m.infoCapacity(w, h)))
		for _, row := range rows[top:] {
			if !row.heading {
				origin = infoAnchor{entry: row.entry}
				break
			}
		}
	}
	m.virtualSearch, m.infoSearching = false, false
	m.infoQuery = ""
	m.infoSearchTop = 0
	m.infoHelpPage = m.infoRestorePage(origin)
}

func (m Model) updateInfoSearch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	w, h := m.infoGeometry()
	rows := m.infoRows(w-6, m.infoQuery)
	size := m.infoCapacity(w, h)
	last := max(0, len(rows)-size)
	m.infoSearchTop = min(max(0, m.infoSearchTop), last)
	switch msg.String() {
	case "esc":
		m.finishInfoSearch(false)
	case "enter":
		m.finishInfoSearch(true)
	case "up":
		m.infoSearchTop = max(0, m.infoSearchTop-1)
	case "down":
		m.infoSearchTop = min(last, m.infoSearchTop+1)
	case "pgup":
		m.infoSearchTop = max(0, m.infoSearchTop-size)
	case "pgdown":
		m.infoSearchTop = min(last, m.infoSearchTop+size)
	case "home":
		m.infoSearchTop = 0
	case "end":
		m.infoSearchTop = last
	case "backspace":
		if m.infoQuery != "" {
			_, size := utf8.DecodeLastRuneInString(m.infoQuery)
			m.infoQuery = m.infoQuery[:len(m.infoQuery)-size]
			m.infoSearchTop = 0
		}
	case "ctrl+u":
		m.infoQuery = ""
		m.infoSearchTop = 0
	default:
		m.appendInfoQuery(msg.Text)
	}
	return m, nil
}

func (m Model) renderInfo(width, height int) string {
	t := m.theme
	inner := width - 6
	accent := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	rows := m.infoRows(inner, m.infoQuery)
	size := m.infoCapacity(width, height)
	start := infoPageStart(m.infoHelpPage, len(rows), size)
	search := muted.Render("Search Help")
	if m.infoSearching {
		start = min(max(0, m.infoSearchTop), max(0, len(rows)-size))
		search = tailFit(m.infoQuery, inner-4) + accent.Render("▌")
	}
	border := lipgloss.NewStyle().Foreground(t.Border)
	if m.infoSearching {
		border = lipgloss.NewStyle().Foreground(t.Accent)
	}
	field := border.Render("┌"+strings.Repeat("─", inner-2)+"┐") + "\n" +
		border.Render("│") + pad(" "+search, inner-2) + border.Render("│") + "\n" +
		border.Render("└"+strings.Repeat("─", inner-2)+"┘")
	body := []string{field}
	for i := 0; i < m.infoBreathing(height); i++ {
		body = append(body, "")
	}
	if m.virtualSearch && m.infoSearching {
		body = append(body, m.renderVirtualKeyboard(inner))
	}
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
