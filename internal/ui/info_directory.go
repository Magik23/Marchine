// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"runtime"
	"strings"
	"unicode"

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
	triggerKey := "LT / RT"
	triggerHelp := "Prev / Next Letter (HELP: page; Guide: chapters)"
	if runtime.GOOS == "windows" {
		triggerKey = "LT"
		triggerHelp = "Switch footer hints (outside text and confirmations)"
	}
	scopeKey, scopeHelp := "LB / RB", "Hide Non-Arcade / Next theme (except contextual actions)"
	if runtime.GOOS == "windows" {
		scopeKey, scopeHelp = "RB", "Next theme (except contextual actions)"
	}
	rotationHelp := "Hypr Rotate (if installed)"
	guideHelp := "Open guide from HELP"
	if runtime.GOOS == "windows" {
		rotationHelp = "Rotate focused display"
		guideHelp = "Open or close the offline guide"
	}
	entries := []infoEntry{
		{"DISPLAY", "Ctrl+ + / = / - / 0", "Font larger (+ or =) / smaller (-) / reset (0); terminal", "zoom"},
		{"DISPLAY", "T / Ctrl+T", "Next theme", "appearance palette color colour"},
		{"DISPLAY", "A / F4", "Appearance: select theme or background", "palette color"},
		{"DISPLAY", "↑ / ↓ / J / K", "Appearance: navigate choices; Enter applies", "theme background navigation"},
		{"DISPLAY", "← / → / Tab / Shift+Tab", "Appearance: switch columns", "theme background navigation"},
		{"DISPLAY", "Shift+T", "Previous theme", "appearance palette color colour"},
	}
	if privateAppearance() {
		entries = append(entries, infoEntry{"DISPLAY", "Ctrl+F / F11", "Toggle native fullscreen", "window display controller"})
	}
	if runtime.GOOS == "windows" {
		entries = append(entries, infoEntry{"DISPLAY", "Ctrl+R", "Rotate focused display", "portrait tate"})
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
		{"BASIC NAVIGATION", "C", "Open / close Categories (ARCADE)", "genre filter"},
		{"BASIC NAVIGATION", "R", "Refresh Arcade Library", "reindex scan"},
		{"BASIC NAVIGATION", "S / F3", "Setup (section shortcut)", "configuration"},
		{"BASIC NAVIGATION", "F", "Switch keyboard / controller footer hints for this session", "footer display shortcuts"},
		{"BASIC NAVIGATION", "H", "Hide Non-Arcade (library, categories)", "filter"},
		{"BASIC NAVIGATION", "I / F1", "Help", "help shortcuts directory"},
		{"BASIC NAVIGATION", "Ctrl+K / F1", "Help (also during form editing/import); Back resumes draft", "draft text import playlist"},
		{"BASIC NAVIGATION", "O / F9 / Ctrl+G", "About (section shortcut)", "license"},
		{"BASIC NAVIGATION", "Ctrl+C", "Ignored; not Quit", "copy"},
		{"BASIC NAVIGATION", "Q", "Quit (confirmation: Y or select Yes)", "exit"},
		{"BASIC NAVIGATION", "← / → / ↑ / ↓ / Tab / Shift+Tab", "Exit prompt: select NO / YES; Enter accepts, N or Esc cancels", "exit confirmation"},
		{"BASIC NAVIGATION", "", "Ordinary section shortcuts share a source return point. During a nested operation, contextual HELP and GUIDE preserve the operation; return before switching sections.", "back navigation draft"},
		{"HELP DIRECTORY", "↑ / ↓ / J / K", "Scroll reference", ""},
		{"HELP DIRECTORY", "← / → / PgUp / PgDn", "Browse reference; Home / End first / last", ""},
		{"HELP DIRECTORY", "/", "Search shortcuts, action names and descriptions", "find"},
		{"HELP DIRECTORY", "Enter / Esc", "Apply filter / Cancel: restore previous filter and position", ""},
		{"TEXT ENTRY", "← / → / Home / End", "Move the text insertion point", "cursor caret"},
		{"TEXT ENTRY", "Backspace / Delete", "Delete before / after cursor", "erase"},
		{"TEXT ENTRY", "Ctrl+U", "Clear search or text buffer; apply empty search to reset filter", "erase"},
		{"TEXT ENTRY", "Ctrl+Shift+V / Ctrl+Shift+C", "Paste / copy selection (terminal, where supported)", "clipboard"},
		{"TEXT ENTRY", "Enter / Esc", "Apply search / cancel and restore previous filter", ""},
		{"TEXT ENTRY", "Ctrl+K / F1", "Open contextual Help from a form keyboard", "resume"},
		{"PLAYLISTS", "↑ / ↓ / J / K / Home / End", "Navigate playlist manager or save picker", ""},
		{"PLAYLISTS", "Shift+Tab / Tab", "Previous row in manager / switch source; save picker: previous / next row", ""},
		{"PLAYLISTS", "N / R / D", "New / Rename / Delete playlist (overview)", "collection"},
		{"PLAYLISTS", "D", "Remove selected game from open playlist", "delete"},
		{"PLAYLISTS", "Y / N / Esc", "Confirm / cancel delete or removal", ""},
		{"PLAYLISTS", "Enter / Esc", "Open / Back; Save picker: add / cancel", ""},
		{"SETUP & GAME EDITOR", "↑ / ↓ / J / K / Tab / Shift+Tab", "Select field; Enter edits", ""},
		{"SETUP & GAME EDITOR", "Home / End", "First / last game in Edit or Remove Game picker", ""},
		{"SETUP & GAME EDITOR", "Ctrl+S", "Save configuration or game", ""},
		{"SETUP & GAME EDITOR", "R", "Rescan Arcade library using saved paths", ""},
		{"SETUP & GAME EDITOR", "", "Save an empty primary ROM path to restore MAME auto-detection.", "rompath directory auto-detect"},
		{"SETUP & GAME EDITOR", "Enter / Esc", "Accept / cancel text edit", ""},
		{"SETUP & GAME EDITOR", "A", "Remove all games (Remove Game list)", "delete"},
		{"SETUP & GAME EDITOR", "Y / N / Esc", "Confirm / cancel removal", ""},
		{"IMPORT GAMES", "Ctrl+N", "Manual game entry from import path", "add"},
		{"IMPORT GAMES", "Enter / Esc", "Preview import / Back", ""},
		{"IMPORT GAMES", "↑ / ↓ / J / K / Tab / Shift+Tab", "Navigate preview", ""},
		{"IMPORT GAMES", "Home / End / PgUp / PgDn", "First / last candidate; page navigation", ""},
		{"IMPORT GAMES", "Space / Enter", "Toggle selected candidate", ""},
		{"IMPORT GAMES", "A / N", "Select all / none", ""},
		{"IMPORT GAMES", "I / Ctrl+S", "Request import confirmation", ""},
		{"IMPORT GAMES", "Y / N / Esc", "Confirm / cancel import", ""},
		{"USER GUIDE", "G / F2", "Open or close the offline guide; Back returns to the originating screen", "manual documentation chapters"},
		{"USER GUIDE", "↑ / ↓ / J / K", "Select chapter or scroll reading", ""},
		{"USER GUIDE", "← / →", "Select chapter in directory; in reading mode, switch chapters or jump headings", ""},
		{"USER GUIDE", "PgUp / PgDn / Home / End", "Page navigation or beginning / end", ""},
		{"USER GUIDE", "Enter / Esc", "Read / return to directory (Enter); return to origin (Esc)", ""},
	}...)
	entries = append(entries, []infoEntry{
		{"CONTROLLER — NAVIGATION", "D-Pad / LS ↑↓", "Navigate lists / scroll Help", ""},
		{"CONTROLLER — NAVIGATION", "D-Pad / LS ←→", "Prev / Next Letter (HELP: page; Appearance: columns; Guide: chapters)", "index"},
		{"CONTROLLER — NAVIGATION", "A", "Launch / apply / open / accept; confirm letter jump", ""},
		{"CONTROLLER — NAVIGATION", "B", "Back / cancel / exit at root", ""},
		{"CONTROLLER — NAVIGATION", "X", "Help (including contextual editing/import; not virtual keyboard)", "help shortcuts directory"},
		{"CONTROLLER — NAVIGATION", controllerCategoryKey(), "Categories (ARCADE)", ""},
		{"CONTROLLER — NAVIGATION", "View", "Arcade / Games / Playlists; Appearance: switch columns", "source switch"},
		{"CONTROLLER — SECTIONS", controllerAboutKey(), "About", ""},
		{"CONTROLLER — LIBRARY", scopeKey, scopeHelp, "appearance"},

		{"CONTROLLER — DISPLAY", "View + X / A", "Font Larger / Smaller", "zoom"},
		{"CONTROLLER — LIBRARY", controllerPlaylistSaveKey(), "Save to Playlist", ""},
		{"CONTROLLER — LIBRARY", "View + Menu", "Quit (confirmation)", "exit"},

		{"CONTROLLER — LIBRARY", controllerSearchKey(), "Search library or HELP with virtual keyboard", "find filter text"},

		{"CONTROLLER — CONTEXTUAL ACTIONS", "Menu", "Manual entry (import path); import confirmation (preview); remove all (Remove Game list)", ""},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "A / B", "Open keyboard for editable form field / cancel", "text path"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "Menu / Y", "Arcade Setup: save paths / refresh saved paths (path rows)", "configuration"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "Menu", "Game editor: save game after applying fields", "configuration"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "Y / RB / LB", "Playlist manager: create / rename / delete playlist", "collection"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "LB", "Remove selected game from open playlist", "delete"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "D-Pad / LS ←→ / A / B", "Confirmations: choose NO / YES, A confirms YES, B cancels", "delete import safety"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "A / LB / RB", "Import preview: toggle candidate / all / none", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", "D-Pad / LS", "Move between keys", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", "A", "Type character or activate highlighted action", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", "X / Y", "Delete before cursor / insert space", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", "LB / RB", "Switch case / toggle symbols and digits", "uppercase lowercase punctuation"},
		{"CONTROLLER — VIRTUAL KEYBOARD", "LT / RT", "Move text cursor left / right", "caret"},
		{"CONTROLLER — VIRTUAL KEYBOARD", "Menu", "Apply field or search; preview import path; save playlist name", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", "View", "Open Help from a form keyboard; Back restores the draft and keyboard", "resume"},
		{"CONTROLLER — VIRTUAL KEYBOARD", "B", "Cancel edit and restore previous state; Back again leaves form", ""},
	}...)

	entries = append(entries,
		infoEntry{"CONTROLLER — DISPLAY", controllerRotationKey(), rotationHelp, "portrait tate"},
		infoEntry{"CONTROLLER — SECTIONS", controllerAppearanceKey(), "Appearance", "theme"},
		infoEntry{"CONTROLLER — NAVIGATION", triggerKey, triggerHelp, "footer setup index"},
		infoEntry{"CONTROLLER — NAVIGATION", "", "Hold View first for chords. View/Menu/RB standalone fire on release.", "chord"},
		infoEntry{"CONTROLLER — USER GUIDE", controllerGuideKey(), guideHelp, "manual documentation"},
		infoEntry{"CONTROLLER — USER GUIDE", "D-Pad / LS ↑↓", "Select chapter or scroll reading", ""},
		infoEntry{"CONTROLLER — USER GUIDE", "D-Pad / LS ←→", "Switch chapters or jump to chapter headings", ""},
		infoEntry{"CONTROLLER — USER GUIDE", "A / B", "Read / return to directory (A); return to origin (B)", ""},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", "A / Menu / B", "Physical search: A or Menu applies; B cancels", "filter"},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", "LT / RT", "Physical search or form field: move text cursor", "caret"},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", "Menu", "Physical form field: apply (import path: manual game)", "field"},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", "↑ / ↓ / ← / →", "Exit prompt: choose NO / YES; A accepts, B cancels", "exit"},
	)
	if runtime.GOOS == "windows" {
		entries = append(entries,
			infoEntry{"CONTROLLER — SECTIONS", controllerSetupKey(), "Setup", "configuration"},
			infoEntry{"CONTROLLER — NAVIGATION", "Y / RT", "Close Arcade Categories (RT also opens them)", ""},
		)
		if privateAppearance() {
			entries = append(entries, infoEntry{"CONTROLLER — DISPLAY", "View+LT", "Toggle native fullscreen", "window"})
		}
	}
	// Keep each controller subsection contiguous, preserving order within it.
	var ordered []infoEntry
	for _, entry := range entries {
		if !strings.HasPrefix(entry.section, "CONTROLLER — ") {
			ordered = append(ordered, entry)
		}
	}
	for _, section := range []string{"NAVIGATION", "DISPLAY", "SECTIONS", "LIBRARY", "CONTEXTUAL ACTIONS", "USER GUIDE", "VIRTUAL KEYBOARD"} {
		for _, entry := range entries {
			if entry.section == "CONTROLLER — "+section {
				ordered = append(ordered, entry)
			}
		}
	}
	entries = ordered
	return entries
}

func infoMatch(e infoEntry, query string) bool {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return true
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
	width = referenceReadingWidth(width)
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
	inner := referenceReadingWidth(width - 6)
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
