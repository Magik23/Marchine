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
		triggerKey = m.pRef("toggle_hints")
		triggerHelp = "Switch footer hints (outside text and confirmations)"
	}
	scopeKey, scopeHelp := m.pRef("hide_non_arcade", "next_theme"), "Hide Non-Arcade / Next theme (except contextual actions)"
	if runtime.GOOS == "windows" {
		scopeKey, scopeHelp = m.pRef("next_theme"), "Next theme (except contextual actions)"
	}
	rotationHelp := "Hypr Rotate (if installed)"
	guideHelp := "Open guide from HELP"
	if runtime.GOOS == "windows" {
		rotationHelp = "Rotate focused display"
		guideHelp = "Open or close the offline guide"
	}
	entries := []infoEntry{
		{"DISPLAY", "Ctrl+ + / = / - / 0", "Font larger (+ or =) / smaller (-) / reset (0); terminal", "zoom"},
		{"DISPLAY", m.kRef("next_theme"), "Next theme", "appearance palette color colour"},
		{"DISPLAY", m.kRef("open_appearance"), "Appearance: select theme or background", "palette color"},
		{"DISPLAY", m.kRef("navigate_up", "navigate_down"), "Appearance: navigate choices; confirm applies", "theme background navigation"},
		{"DISPLAY", m.kRef("navigate_left", "navigate_right", "next_field", "previous_field"), "Appearance: switch columns", "theme background navigation"},
		{"DISPLAY", m.kRef("previous_theme"), "Previous theme", "appearance palette color colour"},
	}
	if privateAppearance() {
		entries = append(entries, infoEntry{"DISPLAY", "Ctrl+F / F11", "Toggle native fullscreen", "window display controller"})
	}
	if runtime.GOOS == "windows" {
		entries = append(entries, infoEntry{"DISPLAY", m.kRef("rotate_display"), "Rotate focused display", "portrait tate"})
	}
	entries = append(entries, []infoEntry{
		{"BASIC NAVIGATION", m.kRef("navigate_up", "navigate_down"), "Navigate lists", "arrows move"},
		{"BASIC NAVIGATION", m.kRef("confirm"), "Launch / Open / Apply", "select confirm play"},
		{"BASIC NAVIGATION", m.kRef("back"), "Back / Cancel / clear filter / exit at root", "escape"},
		{"BASIC NAVIGATION", m.kRef("first", "last"), "Beginning / End of list (where supported)", ""},
		{"BASIC NAVIGATION", m.kRef("page_up", "page_down"), "Page navigation (library, HELP, import)", ""},
		{"BASIC NAVIGATION", m.kRef("search"), "Search directly in library or HELP", "find filter keyboard shortcuts commands"},
		{"BASIC NAVIGATION", m.kRef("previous_letter", "next_letter"), "Prev / Next Letter; confirm accepts, Back cancels", "index jump"},
		{"BASIC NAVIGATION", m.kRef("cycle_source"), "Arcade / Games / Playlists; Appearance: switch columns", "source switch"},
		{"BASIC NAVIGATION", m.kRef("save_to_playlist"), "Save to Playlist", "collection"},
		{"BASIC NAVIGATION", m.kRef("categories"), "Open / close Categories (ARCADE / GAMES)", "genre filter; GAMES automatic or manual comma-separated categories"},
		{"BASIC NAVIGATION", m.kRef("refresh_arcade"), "Refresh ARCADE index, GAMES metadata or open playlist sources", "reindex scan arcade games playlists metadata refresh"},
		{"BASIC NAVIGATION", m.kRef("open_setup"), "Setup (section shortcut)", "configuration"},
		{"BASIC NAVIGATION", m.kRef("toggle_hints"), "Switch keyboard / controller footer hints for this session", "footer display shortcuts"},
		{"BASIC NAVIGATION", m.kRef("hide_non_arcade"), "Hide Non-Arcade (library, ARCADE categories)", "filter"},
		{"BASIC NAVIGATION", m.kRef("open_help"), "Help", "help shortcuts directory"},
		{"BASIC NAVIGATION", m.kRef("contextual_help"), "Help (also during form editing/import); Back resumes draft", "draft text import playlist"},
		{"BASIC NAVIGATION", m.kRef("open_about"), "About (section shortcut)", "license"},
		{"BASIC NAVIGATION", m.kRef("ignore_copy"), "Ignored; not Quit", "copy"},
		{"BASIC NAVIGATION", m.kRef("quit"), "Quit (confirmation: Y or select Yes)", "exit"},
		{"BASIC NAVIGATION", m.kRef("exit_no", "exit_yes", "exit_toggle"), "Confirmation overlays: select NO / YES; Enter accepts, N or Esc cancels", "exit confirmation"},
		{"BASIC NAVIGATION", "", "Ordinary section shortcuts share a source return point. During a nested operation, contextual HELP and GUIDE preserve the operation; return before switching sections.", "back navigation draft"},
		{"HELP DIRECTORY", m.kRef("navigate_up", "navigate_down"), "Scroll reference", ""},
		{"HELP DIRECTORY", m.kRef("navigate_left", "navigate_right", "page_up", "page_down"), "Browse reference; first / last list actions", ""},
		{"HELP DIRECTORY", m.kRef("search"), "Search shortcuts, action names and descriptions", "find"},
		{"HELP DIRECTORY", m.kRef("text_accept", "text_cancel"), "Apply filter / Cancel: restore previous filter and position", ""},
		{"TEXT ENTRY", m.kRef("text_left", "text_right", "text_start", "text_end"), "Move the text insertion point", "cursor caret"},
		{"TEXT ENTRY", m.kRef("text_delete_before", "text_delete_after"), "Delete before / after cursor", "erase"},
		{"TEXT ENTRY", m.kRef("text_clear"), "Clear search or text buffer; apply empty search to reset filter", "erase"},
		{"TEXT ENTRY", "Ctrl+Shift+V / Ctrl+Shift+C", "Paste / copy selection (terminal, where supported)", "clipboard"},
		{"TEXT ENTRY", m.kRef("text_toggle_hints"), "Switch footer hints during physical text editing", "footer"},
		{"TEXT ENTRY", m.kRef("text_accept", "text_cancel"), "Apply search / cancel and restore previous filter", ""},
		{"TEXT ENTRY", m.kRef("contextual_help"), "Open contextual Help from a form keyboard", "resume"},
		{"PLAYLISTS", m.kRef("navigate_up", "navigate_down", "first", "last"), "Navigate playlist manager or save picker", ""},
		{"PLAYLISTS", m.kRef("previous_field", "next_field", "cycle_source"), "Previous row in manager / switch source; save picker: previous / next row", ""},
		{"PLAYLISTS", m.kRef("new_playlist", "rename_playlist", "delete_playlist"), "New / Rename / Delete playlist (overview)", "collection"},
		{"PLAYLISTS", m.kRef("remove_playlist_item"), "Remove selected game from open playlist", "delete"},
		{"PLAYLISTS", m.kRef("confirm_yes", "confirm_no"), "Confirm / cancel delete or removal", ""},
		{"PLAYLISTS", m.kRef("confirm", "back"), "Open / Back; Save picker: add / cancel", ""},
		{"SETUP & GAME EDITOR", m.kRef("navigate_up", "navigate_down", "next_field", "previous_field"), "Select field; confirm edits", ""},
		{"SETUP & GAME EDITOR", m.kRef("first", "last"), "First / last game in Edit or Remove Game picker", ""},
		{"SETUP & GAME EDITOR", m.kRef("save_configuration"), "Save configuration or game", ""},
		{"SETUP & GAME EDITOR", m.kRef("refresh_arcade"), "Rescan Arcade library using saved paths", ""},
		{"SETUP & GAME EDITOR", "", "Save an empty primary ROM path to restore MAME auto-detection.", "rompath directory auto-detect"},
		{"SETUP & GAME EDITOR", m.kRef("text_accept", "text_cancel"), "Accept / cancel text edit", ""},
		{"SETUP & GAME EDITOR", m.kRef("remove_all_games"), "Remove all games (Remove Game list)", "delete"},
		{"SETUP & GAME EDITOR", m.kRef("confirm_yes", "confirm_no"), "Confirm / cancel removal", ""},
		{"IMPORT GAMES", m.kRef("confirm"), "Edit path or select CUSTOM GAME for explicit command entry", "add custom manual"},
		{"IMPORT GAMES", m.kRef("text_accept", "text_cancel"), "Apply / cancel path; nonempty path discovers a file or previews a scan", ""},
		{"IMPORT GAMES", m.kRef("navigate_up", "navigate_down", "next_field", "previous_field"), "Navigate preview", ""},
		{"IMPORT GAMES", m.kRef("first", "last", "page_up", "page_down"), "First / last candidate; page navigation", ""},
		{"IMPORT GAMES", m.kRef("toggle_candidate", "confirm"), "Toggle selected candidate", ""},
		{"IMPORT GAMES", m.kRef("select_all_candidates", "select_no_candidates"), "Select all / none", ""},
		{"IMPORT GAMES", m.kRef("import_candidates"), "Request import confirmation", ""},
		{"IMPORT GAMES", m.kRef("confirm_yes", "confirm_no"), "Confirm / cancel import", ""},
		{"USER GUIDE", m.kRef("open_guide"), "Open or close the offline guide; Back returns to the originating screen", "manual documentation chapters"},
		{"USER GUIDE", m.kRef("navigate_up", "navigate_down"), "Select chapter or scroll reading", ""},
		{"USER GUIDE", m.kRef("navigate_left", "navigate_right"), "Select chapter in directory; in reading mode, switch chapters or jump headings", ""},
		{"USER GUIDE", m.kRef("page_up", "page_down", "first", "last"), "Page navigation or beginning / end", ""},
		{"USER GUIDE", m.kRef("confirm", "back"), "Read / return to directory; Back returns to origin", ""},
	}...)
	entries = append(entries, []infoEntry{
		{"CONTROLLER — NAVIGATION", "D-Pad / LS ↑↓", "Navigate lists / scroll Help", ""},
		{"CONTROLLER — NAVIGATION", "D-Pad / LS ←→", "Prev / Next Letter (HELP: page; Appearance: columns; Guide: chapters)", "index"},
		{"CONTROLLER — NAVIGATION", m.pRef("confirm"), "Launch / apply / open / accept; confirm letter jump", ""},
		{"CONTROLLER — NAVIGATION", m.pRef("back"), "Back / cancel / exit at root", ""},
		{"CONTROLLER — NAVIGATION", m.pRef("open_help"), "Help (ordinary and nested screens)", "help shortcuts directory"},
		{"CONTROLLER — NAVIGATION", m.pRef("categories"), "Categories (ARCADE / GAMES)", ""},
		{"CONTROLLER — NAVIGATION", m.pRef("cycle_source"), "Arcade / Games / Playlists; Appearance: switch columns", "source switch"},
		{"CONTROLLER — SECTIONS", m.pRef("open_about"), "About", ""},
		{"CONTROLLER — LIBRARY", scopeKey, scopeHelp, "appearance"},

		{"CONTROLLER — DISPLAY", m.pRef("font_increase", "font_decrease"), "Font Larger / Smaller", "zoom"},
		{"CONTROLLER — LIBRARY", m.pRef("save_to_playlist"), "Save to Playlist", ""},
		{"CONTROLLER — LIBRARY", m.pRef("quit"), "Quit (confirmation)", "exit"},

		{"CONTROLLER — LIBRARY", m.pRef("search"), "Search library or HELP with virtual keyboard", "find filter text"},

		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("text_toggle_hints"), "Switch footer hints during physical text editing", "footer"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("contextual_help"), "Help during physical form input", "resume"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("import_candidates"), "Import confirmation (preview); remove all (Remove Game list)", ""},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("confirm"), "ADD GAMES: edit path or select CUSTOM GAME", "add custom"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("confirm", "back"), "Open keyboard for editable form field / cancel", "text path"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("save_configuration", "refresh_arcade"), "Arcade Setup: save paths / refresh saved paths (path rows)", "configuration"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("save_configuration"), "Game editor: save game after applying fields", "configuration"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("new_playlist", "rename_playlist", "delete_playlist"), "Playlist manager: create / rename / delete playlist", "collection"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("remove_playlist_item"), "Remove selected game from open playlist", "delete"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", "D-Pad / LS ←→ / A / B", "Confirmations: choose NO / YES, A accepts selection, B cancels", "delete import safety"},
		{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("confirm", "select_all_candidates", "select_no_candidates"), "Import preview: toggle candidate / all / none", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", "D-Pad / LS", "Move between keys", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", m.pRef("virtual_type"), "Type character or activate highlighted action", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", m.pRef("virtual_delete", "virtual_space"), "Delete before cursor / insert space", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", m.pRef("virtual_case", "virtual_symbols"), "Switch case / toggle symbols and digits", "uppercase lowercase punctuation"},
		{"CONTROLLER — VIRTUAL KEYBOARD", m.pRef("text_caret_left", "text_caret_right"), "Move text cursor left / right", "caret"},
		{"CONTROLLER — VIRTUAL KEYBOARD", m.pRef("virtual_apply"), "Apply field or search; discover entered path; save playlist name", ""},
		{"CONTROLLER — VIRTUAL KEYBOARD", m.pRef("virtual_help"), "Open Help from a form keyboard; Back restores the draft and keyboard", "resume"},
		{"CONTROLLER — VIRTUAL KEYBOARD", m.pRef("virtual_cancel"), "Cancel edit and restore previous state; Back again leaves form", ""},
	}...)

	entries = append(entries,
		infoEntry{"CONTROLLER — DISPLAY", m.pRef("rotate_display"), rotationHelp, "portrait tate"},
		infoEntry{"CONTROLLER — SECTIONS", m.pRef("open_appearance"), "Appearance", "theme"},
		infoEntry{"CONTROLLER — NAVIGATION", triggerKey, triggerHelp, "footer setup index"},
		infoEntry{"CONTROLLER — NAVIGATION", "", "Hold View first for chords. View/Menu/RB standalone fire on release.", "chord"},
		infoEntry{"CONTROLLER — USER GUIDE", m.pRef("open_guide"), guideHelp, "manual documentation"},
		infoEntry{"CONTROLLER — USER GUIDE", "D-Pad / LS ↑↓", "Select chapter or scroll reading", ""},
		infoEntry{"CONTROLLER — USER GUIDE", "D-Pad / LS ←→", "Switch chapters or jump to chapter headings", ""},
		infoEntry{"CONTROLLER — USER GUIDE", m.pRef("confirm", "back"), "Read / return to directory (A); return to origin (B)", ""},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", "A / Menu / B", "Physical search: A or Menu applies; B cancels", "filter"},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", "LT / RT", "Physical search or field: move text cursor (D-pad Left/Right also works)", "caret"},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", m.pRef("text_apply"), "Physical form field: apply; ADD GAMES path: discover", "field"},
		infoEntry{"CONTROLLER — CONTEXTUAL ACTIONS", "↑ / ↓ / ← / →", "Exit prompt: choose NO / YES; A accepts, B cancels", "exit"},
	)
	if runtime.GOOS == "windows" {
		entries = append(entries,
			infoEntry{"CONTROLLER — SECTIONS", m.pRef("open_setup"), "Setup", "configuration"},
			infoEntry{"CONTROLLER — NAVIGATION", m.pRef("close_categories", "categories"), "Close Categories (category binding also opens them)", ""},
		)
		if privateAppearance() {
			entries = append(entries, infoEntry{"CONTROLLER — DISPLAY", m.pRef("toggle_fullscreen"), "Toggle native fullscreen", "window"})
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
	if m.bindingWarning != "" {
		entries = append([]infoEntry{{"KEYBINDINGS WARNING", "", displayText(m.bindingWarning), "configuration override defaults example recovery"}}, entries...)
	}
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

func (m Model) updateInfoSearch(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindInfoText)
	switch msg.id {
	case "text_cancel":
		m.finishInfoSearch(false)
	case "text_accept":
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
