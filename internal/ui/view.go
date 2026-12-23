// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package ui

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
)

const (
	// The shared layout needs room for source tabs, editing forms, a usable
	// game-name column, metadata and navigation. Artwork is never the gate.
	minTerminalWidth  = 80
	minTerminalHeight = 34
)

func (m Model) View() tea.View {
	return m.viewWithTopGutter(platformTopGutter())
}

// The dedicated Windows session has a native caption and physical bottom
// padding. Reclaim two of the existing unused footer separator rows without
// changing footer anchoring or the Linux composition.
func footerRowsReclaimed(top int) int {
	if top == 0 {
		return 2
	}
	return 0
}

func (m Model) viewWithTopGutter(top int) tea.View {
	w := m.width
	if w <= 0 {
		w = minTerminalWidth
	}
	h := m.height
	if h <= 0 {
		h = minTerminalHeight
	}

	if terminalTooSmall(w, h) {
		content := m.renderTerminalTooSmall(w, h, top == 0)
		if m.exitPending {
			content = m.renderExit(content, w, h)
		}
		v := tea.NewView(content)
		v.AltScreen = true
		return configurePlatformView(v, m.theme, m.cfg.WindowsBackground)
	}

	// One explicit terminal-cell gutter on every edge. Marchine renders into
	// the exact inner rectangle; frameViewport then pads/crops that rectangle
	// so left/right and top/bottom can never drift apart as layouts change.
	contentWidth := w - 2
	contentHeight := h - 1 - top
	footerWidth, displayHint := m.footerGeometry(contentWidth, top)
	categories := m.screen == screenCategories
	if categories {
		// Render the library beneath the modal using this value-copy only.
		m.screen = screenLibrary
	}
	header := m.renderHeader(contentWidth, contentHeight)
	var items []library.Game
	if m.screen == screenLibrary {
		items = m.filtered()
	}
	tabs := m.renderSourceTabsCount(contentWidth, len(items))
	finishFooter := func(footer string) string {
		return m.pageFooter(footer, displayHint, footerWidth)
	}

	var parts []string
	switch m.screen {
	case screenPlaylists, screenPlaylistName, screenPlaylistSave:
		footer := finishFooter(m.renderPlaylistFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		var body string
		switch m.screen {
		case screenPlaylists:
			body = m.renderPlaylists(contentWidth, bodyH)
		case screenPlaylistName:
			body = m.renderPlaylistName(contentWidth, bodyH)
		default:
			body = m.renderPlaylistSave(contentWidth, bodyH)
		}
		parts = []string{header, tabs, body, footer}
	case screenSetup:
		footer := finishFooter(m.renderSetupFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderSetup(contentWidth, bodyH), footer}
	case screenGamePicker:
		footer := finishFooter(m.renderGamePickerFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderGamePicker(contentWidth, bodyH), footer}
	case screenGameEditor:
		footer := finishFooter(m.renderGameEditorFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderGameEditor(contentWidth, bodyH), footer}
	case screenGameImportPath, screenGameImportPreview:
		footer := finishFooter(m.renderGameImportFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderGameImport(contentWidth, bodyH), footer}
	case screenInfo:
		footer := finishFooter(m.renderInfoFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderInfo(contentWidth, bodyH), footer}
	case screenCredits:
		footer := finishFooter(m.renderCreditsFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderCredits(contentWidth, bodyH), footer}
	default:
		search := m.renderSearch(contentWidth)
		footer := finishFooter(m.renderFooter(footerWidth))
		if categories {
			footer = finishFooter(m.renderCategoriesFooter(footerWidth))
		}

		// Five vertical blocks produce four separator rows. Count those rows
		// explicitly; older builds accidentally let the main area run long.
		mainH := availableBodyHeight(contentHeight, top, 9, header, tabs, search, footer)

		parts = []string{
			header,
			tabs,
			search,
			m.renderMainItems(contentWidth, mainH, items),
			footer,
		}
	}

	// Every screen owns the same fixed-height inner viewport. The final footer
	// is anchored to the last row of that viewport so moving between Library,
	// Info, Credits, Categories and Setup can never make the bottom menu jump.
	content := composePage(parts, contentHeight, top == 0)
	content = frameViewportWithTop(content, w, h, top)
	if categories {
		box := m.renderCategoryBox(max(8, contentHeight - lipgloss.Height(header) - lipgloss.Height(tabs) - lipgloss.Height(parts[len(parts)-1]) - 3))
		content = centerOverlay(content, box, w, h)
	}

	if m.exitPending {
		content = m.renderExit(content, w, h)
	}
	v := tea.NewView(content)
	v.AltScreen = true
	return configurePlatformView(v, m.theme, m.cfg.WindowsBackground)
}

func (m Model) footerGeometry(width, top int) (int, string) {
	if top != 0 {
		return width, ""
	}
	hint := lipgloss.NewStyle().Foreground(m.theme.Muted).Render("  ·  ") +
		m.renderShortcutHint(shortcutHint{"F11", "FULL/WINDOW"})
	return max(1, width-lipgloss.Width(hint)), hint
}

func availableBodyHeight(height, top, minimum int, blocks ...string) int {
	room := height - len(blocks) + footerRowsReclaimed(top)
	for _, block := range blocks {
		room -= lipgloss.Height(block)
	}
	return max(minimum, room)
}

// Preserve complete shortcuts at narrow widths rather than clipping the
// final key/action. Body budgeting uses this same wrapped footer.
func (m Model) pageFooter(footer, displayHint string, width int) string {
	if lipgloss.Width(footer) <= width {
		return footer + displayHint
	}
	sep := lipgloss.NewStyle().Foreground(m.theme.Muted).Render("  ·  ")
	var lines []string
	line := ""
	for _, item := range strings.Split(footer, sep) {
		if line != "" && lipgloss.Width(line+sep+item) > width {
			lines = append(lines, line)
			line = ""
		}
		if line != "" {
			line += sep
		}
		line += item
	}
	lines = append(lines, line+displayHint)
	return strings.Join(lines, "\n")
}

func composePage(parts []string, targetHeight int, exactFooter bool) string {
	if len(parts) == 0 || targetHeight <= 0 {
		return ""
	}

	if len(parts) == 1 {
		return lipgloss.NewStyle().
			Height(targetHeight).
			Render(parts[0])
	}

	upper := strings.Join(parts[:len(parts)-1], "\n")
	footer := parts[len(parts)-1]

	// The footer owns the final rows of the viewport. If the content above it
	// grows beyond the available space, trim the upper content instead of
	// allowing frameViewport to clip the footer.
	footerH := lipgloss.Height(footer)
	maxUpperH := max(0, targetHeight-footerH-1)

	if lipgloss.Height(upper) > maxUpperH {
		lines := strings.Split(upper, "\n")
		if len(lines) > maxUpperH {
			lines = lines[:maxUpperH]
		}
		upper = strings.Join(lines, "\n")
	}

	used := lipgloss.Height(upper) + 1 + footerH
	if exactFooter {
		// Concatenating a newline between existing blocks does not add a
		// blank row. The previous count left an accidental extra bottom row.
		used--
	}

	if used < targetHeight {
		upper += strings.Repeat("\n", targetHeight-used)
	}

	return upper + "\n" + footer
}

func frameViewport(content string, width, height int) string {
	return frameViewportWithTop(content, width, height, 1)
}

func frameViewportWithTop(content string, width, height, top int) string {
	if width <= 0 || height <= 0 {
		return ""
	}

	if width < 3 || height < 3 {
		return lipgloss.Place(
			width,
			height,
			lipgloss.Left,
			lipgloss.Top,
			content,
		)
	}

	innerW := width - 2
	innerH := height - 1 - top

	lines := strings.Split(content, "\n")

	if len(lines) > innerH {
		lines = lines[:innerH]
	}

	for len(lines) < innerH {
		lines = append(lines, "")
	}

	blank := strings.Repeat(" ", width)
	out := make([]string, 0, height)
	if top == 1 {
		out = append(out, blank)
	}

	for _, line := range lines {
		line = ansi.Truncate(line, innerW, "")
		padW := max(0, innerW-lipgloss.Width(line))

		out = append(
			out,
			" "+line+strings.Repeat(" ", padW)+" ",
		)
	}

	out = append(out, blank)

	return strings.Join(out, "\n")
}

func (m Model) renderHeader(width, height int) string {
	t := m.theme

	border := lipgloss.NewStyle().
		Foreground(t.Border)

	accent := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	brandTitleStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	text := lipgloss.NewStyle().
		Foreground(t.Text)

	if height >= 40 {
		logoRaw := wordmark()

		// A little more visual mass without turning the secondary identity into
		// another block-art logo: letter spacing makes ordinary terminal text
		// read larger while keeping the header to the same compact height.
		brandTitleRaw := "G  A  M  E     M  A  C  H  I  N  E  R  Y  ."
		brandSubRaw := "BROWSE     /     SELECT     /     LAUNCH"

		brandW := max(
			lipgloss.Width(brandTitleRaw),
			lipgloss.Width(brandSubRaw),
		)

		wideNeeded := lipgloss.Width(logoRaw) + brandW + 8

		if width >= wideNeeded {
			logo := accent.Render(logoRaw)
			brandTitle := brandTitleStyle.Render(brandTitleRaw)

			// Terminals cannot use a different point size for one text run, so
			// the operating line is made slightly stronger with bold weight and
			// roomier spacing while remaining ordinary terminal text.
			brandSubStyle := lipgloss.NewStyle().
				Foreground(t.Text).
				Bold(true)

			brandSub := brandSubStyle.Render(brandSubRaw)

			brandBlockW := max(
				lipgloss.Width(brandTitle),
				lipgloss.Width(brandSub),
			)

			brandBlock := lipgloss.NewStyle().
				Width(brandBlockW).
				Align(lipgloss.Center).
				Render(
					"\n" +
						brandTitle +
						"\n" +
						brandSub +
						"\n",
				)

			// The identity block is centered in the space that remains AFTER the
			// MARCHINE wordmark. This is the visual center the header actually has.
			contentW := max(1, width-4)
			logoW := lipgloss.Width(logoRaw)
			remainingW := max(
				brandBlockW,
				contentW-logoW,
			)

			brandArea := lipgloss.NewStyle().
				Width(remainingW).
				Align(lipgloss.Center).
				Render(brandBlock)

			row := lipgloss.JoinHorizontal(
				lipgloss.Top,
				logo,
				brandArea,
			)

			return border.Render(
				"┌"+strings.Repeat("─", max(0, width-2))+"┐",
			) + "\n" +
				lipgloss.NewStyle().
					Padding(0, 1).
					Width(width-2).
					Render(row) +
				"\n" +
				border.Render(
					"└"+strings.Repeat("─", max(0, width-2))+"┘",
				)
		}
	}

	left := accent.Render("MARCHINE") +
		muted.Render("  //  GAME MACHINERY.")

	right := text.
		Bold(true).
		Render("BROWSE / SELECT / LAUNCH")

	gap := max(
		1,
		width-
			lipgloss.Width(left)-
			lipgloss.Width(right)-
			2,
	)

	return border.Render("─") +
		" " +
		left +
		strings.Repeat(" ", gap) +
		right
}

func (m Model) renderSourceTabsCount(width, gameCount int) string {
	t := m.theme

	border := lipgloss.NewStyle().
		Foreground(t.Border)

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	active := lipgloss.NewStyle().
		Foreground(t.SelectText).
		Background(t.Selection).
		Bold(true).
		Padding(0, 1)

	inactive := lipgloss.NewStyle().
		Foreground(t.Text).
		Padding(0, 1)

		// Each label always remains attached to its real source.
	gameTab := inactive.Render("GAMES")
	arcadeTab := inactive.Render("ARCADE")
	playlistTab := inactive.Render("PLAYLISTS")

	if m.screen == screenLibrary || m.screen == screenPlaylists || m.screen == screenPlaylistName || m.screen == screenPlaylistSave {
		switch m.source {
		case library.SourceArcade:
			arcadeTab = active.Render("ARCADE")
		case library.SourceGames:
			gameTab = active.Render("GAMES")
		case library.SourcePlaylists:
			playlistTab = active.Render("PLAYLISTS")
		}
	}
	line := border.Render("[ ") + arcadeTab + border.Render(" ]   [ ") + gameTab + border.Render(" ]   [ ") + playlistTab + border.Render(" ]")

	if m.loading {
		loadingLabel := "INDEXING ARCADE…"

		if strings.Contains(m.status, "REFRESH") {
			loadingLabel = "REFRESHING ARCADE…"
		}

		line += muted.Render(
			"     " + loadingLabel,
		)
	}

	// Source counters share one right-aligned location, with an inset so
	// the final digit never touches the terminal frame. PLAYLISTS counts
	// collections; ARCADE/GAMES count visible games (or search matches).
	const counterRightInset = 2
	counter := ""
	switch {
	case m.screen == screenPlaylists:
		count := len(m.cfg.Playlists)
		label := "PLAYLISTS"
		if count == 1 {
			label = "PLAYLIST"
		}
		counter = groupedCount(count) + " " + label
	case m.screen == screenLibrary && !(m.loading && m.source == library.SourceArcade && len(m.arcade) == 0):
		count := gameCount
		label := "GAMES"
		if count == 1 {
			label = "GAME"
		}
		if strings.TrimSpace(m.search) != "" || (m.source == library.SourceArcade && m.filter != "" && m.filter != filterAll && (m.filter != filterArcade || !m.cfg.Arcade.HideJunk)) {
			label = "MATCHES"
			if count == 1 {
				label = "MATCH"
			}
		}
		counter = groupedCount(count) + " " + label
	}
	if counter != "" {
		// Don't overlap the tabs or an arcade indexing message.
		if gap := width - lipgloss.Width(line) - lipgloss.Width(counter) - counterRightInset; gap >= 2 {
			line += strings.Repeat(" ", gap) + muted.Render(counter) + strings.Repeat(" ", counterRightInset)
		}
	}

	// Keep the Info version inside the frame with a two-cell right inset.
	// Never overlap source tabs or other status information.
	if m.screen == screenInfo && strings.TrimSpace(m.Version) != "" {
		label := compactVersion(m.Version)
		const rightInset = 2
		if gap := width - lipgloss.Width(line) - lipgloss.Width(label) - rightInset; gap >= 2 {
			line += strings.Repeat(" ", gap) + muted.Render(label)
		}
	}

	return line
}

// Recognize Go build versions derived from git describe.
// Keep commit hashes and dirty status in --version, not in the UI.
var gitDescribeVersion = regexp.MustCompile(
	`^(\d+\.\d+\.\d+)-\d+-g[0-9a-f]+(?:-dirty)?$`,
)

func compactVersion(raw string) string {
	v := strings.TrimPrefix(strings.TrimSpace(raw), "v")
	if v == "" || v == "dev" {
		return "dev"
	}
	if match := gitDescribeVersion.FindStringSubmatch(v); match != nil {
		return "v" + match[1]
	}
	if strings.HasSuffix(v, "-dirty") {
		return "v" + strings.TrimSuffix(v, "-dirty")
	}
	return "v" + v
}

// groupedCount formats an integer for the compact source-bar counter.
func groupedCount(count int) string {
	digits := fmt.Sprintf("%d", count)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return digits
}

func (m Model) renderCategoryBox(height int) string {
	t := m.theme

	border := lipgloss.NewStyle().
		Foreground(t.Border)

	accent := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	text := lipgloss.NewStyle().
		Foreground(t.Text)

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	selected := lipgloss.NewStyle().
		Foreground(t.SelectText).
		Background(t.Selection).
		Bold(true)

	filters := m.filters()

	if len(filters) == 0 {
		return muted.Render("NO CATEGORIES")
	}

	counts := make(map[string]int, len(filters))
	for _, g := range m.arcade {
		if m.cfg.Arcade.HideJunk && g.NonArcade {
			continue
		}
		counts[filterAll]++
		if !g.NonArcade {
			counts[filterArcade]++
		}
		if g.Vertical {
			counts[filterVertical]++
		}
		switch g.Category {
		case filterAll, filterArcade, filterVertical, filterNonArcade:
			// Synthetic filters are counted by their own predicates.
		default:
			counts[g.Category]++
		}
	}

	const innerW = 40
	m.categoryCursor = min(max(0, m.categoryCursor), len(filters)-1)

	// Keep a stable scrolling viewport around the curated category cursor.
	const maxCategoryRows = 24
	visibleRows := min(maxCategoryRows, max(1, height-7))
	visibleRows = min(visibleRows, len(filters))

	start := 0

	if m.categoryCursor >= visibleRows {
		start = m.categoryCursor - visibleRows + 1
	}

	if start+visibleRows > len(filters) {
		start = max(
			0,
			len(filters)-visibleRows,
		)
	}

	end := min(
		len(filters),
		start+visibleRows,
	)

	var b strings.Builder

	b.WriteString(
		accent.Render("ARCADE CATEGORIES"),
	)

	b.WriteByte('\n')

	// Retain header spacing without redundant metadata.
	b.WriteByte('\n')

	b.WriteString(
		border.Render(
			strings.Repeat("─", innerW),
		),
	)

	b.WriteByte('\n')

	for i := start; i < end; i++ {
		category := filters[i]
		marker := "  "

		if i == m.categoryCursor {
			marker = "> "
		}

		count := fmt.Sprintf(
			"%d",
			counts[category],
		)

		nameW := innerW - len(count) - 3

		row := marker +
			pad(
				trim(category, nameW-2),
				nameW-2,
			) +
			" " +
			count

		row = pad(row, innerW)

		if i == m.categoryCursor {
			b.WriteString(
				selected.Render(row),
			)
		} else if category == m.activeFilter() {
			b.WriteString(
				accent.Render(row),
			)
		} else {
			b.WriteString(
				text.Render(row),
			)
		}

		if i < end-1 {
			b.WriteByte('\n')
		}
	}

	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border).
		Padding(1, 2).
		Width(innerW + 6).
		Render(b.String())
}

func (m Model) renderCategoriesFooter(width int) string {
	return m.renderShortcutHintsFit(width,
		[]shortcutHint{{"↑↓", "SELECT"}, {"ENTER", "APPLY"}, {"ESC", "RETURN"}, {"S", "SETUP"}},
		[]shortcutHint{{"ENTER", "APPLY"}, {"ESC", "RETURN"}},
	)
}

func (m Model) renderSearch(width int) string {
	t := m.theme

	border := lipgloss.NewStyle().
		Foreground(t.Border)

	promptStyle := lipgloss.NewStyle().
		Foreground(t.Accent2)

	textStyle := lipgloss.NewStyle().
		Foreground(t.Text)

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	accent := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	cursorStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	var inside string

	if m.letterJump != "" {
		inside = promptStyle.Render("INDEX · ") +
			accent.Render(m.letterJump)
	} else {
		q := m.search

		if q == "" {
			q = "search…"
			textStyle = muted
		}

		cursor := ""

		if m.searchMode {
			cursor = cursorStyle.Render("▌")
		}

		inside = promptStyle.Render("/ ") +
			textStyle.Render(tailFit(q, width-6-lipgloss.Width(cursor))) +
			cursor
	}

	insideW := max(8, width-2)

	spaces := max(
		0,
		insideW-1-lipgloss.Width(inside),
	)

	return border.Render(
		"┌"+strings.Repeat("─", insideW)+"┐",
	) + "\n" +
		border.Render("│") +
		" " +
		inside +
		strings.Repeat(" ", spaces) +
		border.Render("│") +
		"\n" +
		border.Render(
			"└"+strings.Repeat("─", insideW)+"┘",
		)
}

// Keep the existing two-column composition, with a name-first list. The
// detail width scales with available cells and is capped on ultrawide screens.
func mainPanelWidths(width int) (left, right int) {
	right = min(96, max(32, width*45/100), width-44-2)
	return width-right-2, right
}

func (m Model) renderMainItems(width, height int, items []library.Game) string {
	leftW, rightW := mainPanelWidths(width)
	left := m.renderListItems(leftW, height, items)
	var g library.Game
	ok := m.cursor >= 0 && m.cursor < len(items)
	if ok {
		g = items[m.cursor]
	}
	right := m.renderDetailGame(rightW, height, g, ok)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", right)
}

func (m Model) renderListItems(width, height int, items []library.Game) string {
	t := m.theme

	borderStyle := lipgloss.NewStyle().
		Foreground(t.Border)

	textStyle := lipgloss.NewStyle().
		Foreground(t.Text)

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	selected := lipgloss.NewStyle().
		Foreground(t.SelectText).
		Background(t.Selection).
		Bold(true)

	panel := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border).
		Width(max(20, width)).
		Height(max(7, height))

	rows := max(4, height-4)

	// Let the selector move naturally near the top of the library, then keep it
	// around three-fifths down the viewport so upcoming games stay visible.
	anchor := max(1, rows*3/5)

	start := max(0, m.cursor-anchor)

	maxStart := max(0, len(items)-rows)
	start = min(start, maxStart)

	end := min(
		len(items),
		start+rows,
	)

	innerW := max(18, width-2)

	var b strings.Builder

	if m.source == library.SourceArcade {
		columns := arcadeListColumns(innerW)
		b.WriteString(muted.Render(arcadeListRow(columns, library.Game{}, "", true)))

		b.WriteByte('\n')

		b.WriteString(
			borderStyle.Render(
				strings.Repeat("─", innerW),
			),
		)

		b.WriteByte('\n')

		for i := start; i < end; i++ {
			g := items[i]
			marker := "  "

			if i == m.cursor {
				marker = "> "
			}

			row := arcadeListRow(columns, g, marker, false)

			if i == m.cursor {
				b.WriteString(
					selected.Render(row),
				)
			} else {
				b.WriteString(
					textStyle.Render(row),
				)
			}

			if i < end-1 {
				b.WriteByte('\n')
			}
		}
	} else {
		// Counts live in the source bar for both libraries. Keep this
		// column header focused on the game names.
		b.WriteString(muted.Render("NAME"))

		b.WriteByte('\n')

		b.WriteString(
			borderStyle.Render(
				strings.Repeat("─", innerW),
			),
		)

		b.WriteByte('\n')

		for i := start; i < end; i++ {
			g := items[i]
			marker := "  "

			if i == m.cursor {
				marker = "> "
			}

			row := pad(marker+trim(g.Name, innerW-2), innerW)

			if i == m.cursor {
				b.WriteString(
					selected.Render(row),
				)
			} else {
				b.WriteString(
					textStyle.Render(row),
				)
			}

			if i < end-1 {
				b.WriteByte('\n')
			}
		}
	}

	if len(items) == 0 {
		if m.loading &&
			m.source == library.SourceArcade {
			b.WriteString(
				"\n" +
					muted.Render(
						trim("INDEXING LOCAL MAME LIBRARY…", innerW),
					),
			)
		} else {
			empty := "NO GAMES IN THIS VIEW"
			if m.source == library.SourcePlaylists {
				empty = "PLAYLIST EMPTY · USE P IN ARCADE OR GAMES"
			}
			b.WriteString(
				"\n" +
					muted.Render(
						trim(empty, innerW),
					),
			)
		}
	}

	return panel.Render(b.String())
}

func (m Model) renderDetailGame(width, height int, g library.Game, ok bool) string {
	t := m.theme
	panel := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).
		Width(width).Height(height)
	accent := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	text := lipgloss.NewStyle().Foreground(t.Text)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	warn := lipgloss.NewStyle().Foreground(t.Warning)
	innerW := width-2
	var detail []string
	if ok {
		detail = append(detail, accent.Render(trim(g.Name, innerW)),
			muted.Render(strings.Repeat("─", min(innerW, max(12, lipgloss.Width(g.Name))))), "")
		if m.source == library.SourcePlaylists {
			switch g.Source {
			case library.SourceArcade, library.SourceGames:
				detail = append(detail, muted.Render("SOURCE: "+strings.ToUpper(string(g.Source))))
			}
		}
		if g.Source == library.SourceArcade {
			for _, line := range arcadeDetailLines(g, innerW) {
				detail = append(detail, text.Render(line))
			}
		}
	} else {
		detail = append(detail, muted.Render("NO SELECTION"))
	}
	status := strings.TrimSpace(m.status)
	if detailStatusVisible(status) {
		style := muted
		for _, word := range []string{"FAILED", "ERROR", "NOT FOUND", "UNAVAILABLE", "INVALID", "NO ROMS", "CREATE A PLAYLIST"} {
			if strings.Contains(status, word) {
				style = warn
				break
			}
		}
		statusLines := strings.Split(ansi.Wrap(status, innerW, ""), "\n")
		if len(statusLines) > 2 {
			statusLines[1] = trim(strings.Join(statusLines[1:], " "), innerW)
			statusLines = statusLines[:2]
		}
		detail = append(detail, "")
		for _, line := range statusLines {
			detail = append(detail, style.Render(line))
		}
	}

	// Reserve the entire useful detail block first. Artwork may shrink or
	// disappear; it can never crop the selected title, metadata or status.
	available := height-2-len(detail)-3
	art := FightstickSculpture(innerW-2, available, t)
	if art != "" {
		var artLines []string
		for _, line := range strings.Split(art, "\n") {
			artLines = append(artLines, " "+line+" ")
		}
		detail = append(append(artLines, muted.Render(strings.Repeat("─", innerW)), ""), detail...)
	}
	return panel.Render(strings.Join(detail, "\n"))
}

func (m Model) renderFooter(width int) string {
	if m.source == library.SourcePlaylists && m.playlistRemovePending {
		return m.renderShortcutHints(shortcutHint{"Y", "REMOVE"}, shortcutHint{"N/ESC", "CANCEL"})
	}

	// Screen-specific actions first, then source navigation, then global
	// INFO/QUIT. Keep this order across all three library sources.
	full := []shortcutHint{{"ENTER", "PLAY"}, {"/", "SEARCH"}}
	if m.source == library.SourcePlaylists {
		full = append(full, shortcutHint{"D", "REMOVE"}, shortcutHint{"ESC", "BACK"})
	} else {
		full = append(full, shortcutHint{"P", "SAVE TO PLAYLIST"})
	}
	if m.source == library.SourceArcade {
		full = append(full, shortcutHint{"C", "CATEGORIES"})
	}
	full = append(full, shortcutHint{"TAB", "SOURCE"}, shortcutHint{"I", "INFO"}, shortcutHint{"Q", "QUIT"})
	return m.renderShortcutHintsFit(width,
		full,
		[]shortcutHint{{"ENTER", "PLAY"}, {"/", "SEARCH"}, {"TAB", "SOURCE"}, {"I", "INFO"}, {"Q", "QUIT"}},
		[]shortcutHint{{"ENTER", "PLAY"}, {"I", "INFO"}, {"Q", "QUIT"}},
		[]shortcutHint{{"I", "INFO"}, {"Q", "QUIT"}},
	)
}

func (m Model) renderSetup(width, height int) string {
	t := m.theme

	panel := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border)

	accent := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	accent2 := lipgloss.NewStyle().
		Foreground(t.Accent2)

	text := lipgloss.NewStyle().
		Foreground(t.Text)

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	warn := lipgloss.NewStyle().
		Foreground(t.Warning)

	selected := lipgloss.NewStyle().
		Foreground(t.SelectText).
		Background(t.Selection).
		Bold(true)

	innerW := max(46, width-8)

	var b strings.Builder

	b.WriteString(
		accent.Render("ARCADE SETUP"),
	)

	b.WriteString(
		muted.Render(
			"  // MAME DRIVER · LOCAL PATHS",
		),
	)

	b.WriteString("\n\n")

	b.WriteString(
		muted.Render(
			"EMULATOR EXECUTABLE",
		),
	)

	b.WriteByte('\n')

	b.WriteString(
		m.renderSetupField(
			setupFieldMAME,
			innerW,
			selected,
			text,
			muted,
		),
	)

	b.WriteString("\n\n")

	b.WriteString(
		muted.Render("PRIMARY ROM PATH"),
	)

	b.WriteByte('\n')

	b.WriteString(
		m.renderSetupField(
			setupFieldROM,
			innerW,
			selected,
			text,
			muted,
		),
	)

	b.WriteString("\n\n")

	emulatorState := "NOT FOUND"
	emulatorStyle := warn

	mameCandidate := config.ExpandPath(
		strings.TrimSpace(m.setupMAME),
	)

	if mameCandidate == "" {
		mameCandidate = "mame"
	}

	if p, err := exec.LookPath(mameCandidate); err == nil {
		emulatorState = "OK  " + p
		emulatorStyle = accent2
	}

	romState := "AUTO-DETECT FROM MAME"
	romStyle := muted

	if strings.TrimSpace(m.setupROM) != "" {
		romCandidate := config.ExpandPath(
			strings.TrimSpace(m.setupROM),
		)

		if st, err := os.Stat(romCandidate); err == nil &&
			st.IsDir() {
			romState = "OK  " + romCandidate
			romStyle = accent2
		} else {
			romState = "NOT FOUND  " + romCandidate
			romStyle = warn
		}
	}

	b.WriteString(
		muted.Render("EMU   "),
	)

	b.WriteString(
		emulatorStyle.Render(
			trim(
				emulatorState,
				innerW-6,
			),
		),
	)

	b.WriteByte('\n')

	b.WriteString(
		muted.Render("ROMS  "),
	)

	b.WriteString(
		romStyle.Render(
			trim(
				romState,
				innerW-6,
			),
		),
	)

	b.WriteByte('\n')

	if m.arcadeMeta.MAMEVersion != "" {
		b.WriteString(
			muted.Render("LIBRARY "),
		)

		b.WriteString(
			text.Render(
				fmt.Sprintf(
					"%d games  ·  %s",
					len(m.arcade),
					trim(
						m.arcadeMeta.MAMEVersion,
						36,
					),
				),
			),
		)

		b.WriteByte('\n')
	}

	b.WriteString(
		muted.Render("CONFIG "),
	)

	b.WriteString(
		text.Render(
			trim(
				m.configPath,
				innerW-7,
			),
		),
	)

	b.WriteString("\n\n")
	b.WriteString(m.renderShortcutHints(shortcutHint{"Ctrl+S", "saves Arcade settings"}, shortcutHint{"R", "refreshes Arcade."}))
	b.WriteByte('\n')
	b.WriteString(muted.Render("Empty primary ROM path uses MAME auto-detect; extra paths remain intact."))
	b.WriteString("\n\n")
	if height >= 34 {
		b.WriteString(muted.Render(strings.Repeat("─", innerW)))
		b.WriteString("\n\n")
	}

	// ARCADE stays first, matching Marchine's source order.
	b.WriteString(accent.Render("GAMES SETUP"))
	b.WriteString(muted.Render(fmt.Sprintf("  // %d CONFIGURED", len(m.cfg.Games))))
	b.WriteString("\n\n")
	for _, action := range []struct {
		field int
		label string
	}{
		{setupFieldAddGame, "ADD GAMES"},
		{setupFieldEditGame, "EDIT GAME"},
		{setupFieldRemoveGame, "REMOVE GAME"},
	} {
		row := "  " + pad(action.label, innerW-2)
		if m.setupField == action.field {
			row = "> " + pad(action.label, innerW-2)
			b.WriteString(selected.Render(row))
		} else {
			b.WriteString(text.Render(row))
		}
		b.WriteByte('\n')
		if height >= 34 {
			b.WriteByte('\n')
		}
	}
	b.WriteByte('\n')
	b.WriteString(m.renderShortcutHints(shortcutHint{"Ctrl+S", "saves a game in Add/Edit."}))
	if strings.HasPrefix(m.status, "GAME ") || strings.HasPrefix(m.status, "NO GAMES") || strings.HasPrefix(m.status, "IMPORT ") {
		b.WriteByte('\n')
		b.WriteString(muted.Render(trim(m.status, innerW)))
	}

	// Spend spare rows on separation, never on displacing the footer or status.
	body := b.String()
	room := height - 4 - lipgloss.Height(body)
	if room > 0 {
		body = strings.Replace(body, "\n"+muted.Render("LIBRARY "), "\n\n"+muted.Render("LIBRARY "), 1)
		room--
	}
	if room > 0 {
		body = strings.Replace(body, "\n"+muted.Render("CONFIG "), "\n\n"+muted.Render("CONFIG "), 1)
		room--
	}
	if room > 0 {
		hint := m.renderShortcutHints(shortcutHint{"Ctrl+S", "saves Arcade settings"}, shortcutHint{"R", "refreshes Arcade."})
		body = strings.Replace(body, "\n\n"+hint, "\n\n\n"+hint, 1)
	}

	return panel.
		Width(max(50, width)).
		Height(max(16, height)).
		Padding(1, 2).
		Render(compactBody(body, innerW, height-4))
}

func (m Model) renderSetupField(
	field,
	width int,
	selected,
	text,
	muted lipgloss.Style,
) string {
	value := m.setupMAME
	hint := mamePathHint()

	if field == setupFieldROM {
		value = m.setupROM
		hint = romPathHint()
	}

	isHint := value == ""

	if isHint {
		value = hint
	}

	if m.setupEditing &&
		m.setupField == field {
		value = tailFit(m.setupBuffer + "▌", width-2)
		isHint = false
	}

	row := "> " +
		pad(
			trim(
				value,
				width-2,
			),
			width-2,
		)

	if m.setupField == field {
		return selected.Render(row)
	}

	if isHint {
		return muted.Render(
			"  " +
				pad(
					trim(
						value,
						width-2,
					),
					width-2,
				),
		)
	}

	return text.Render(
		"  " +
			pad(
				trim(
					value,
					width-2,
				),
				width-2,
			),
	)
}

func (m Model) renderSetupFooter(width int) string {
	if m.setupEditing {
		return m.renderShortcutHintsFit(width,
			[]shortcutHint{{"ENTER", "APPLY"}, {"CTRL+S", "SAVE"}, {"CTRL+SHIFT+V", "PASTE"}, {"ESC", "CANCEL"}},
			[]shortcutHint{{"ENTER", "APPLY"}, {"ESC", "CANCEL"}},
		)
	}
	if m.setupField >= setupFieldAddGame {
		return m.renderShortcutHints(
			shortcutHint{"↑↓/TAB", "SELECT"}, shortcutHint{"ENTER", "OPEN"}, shortcutHint{"ESC", "RETURN"},
		)
	}
	return m.renderShortcutHintsFit(width,
		[]shortcutHint{{"↑↓/TAB", "FIELD"}, {"ENTER", "EDIT"}, {"CTRL+S", "SAVE"}, {"R", "REFRESH"}, {"T", "THEME"}, {"I", "INFO"}, {"ESC", "RETURN"}},
		[]shortcutHint{{"ENTER", "EDIT"}, {"CTRL+S", "SAVE"}, {"R", "REFRESH"}, {"T", "THEME"}, {"I", "INFO"}, {"ESC", "RETURN"}},
		[]shortcutHint{{"CTRL+S", "SAVE"}, {"I", "INFO"}, {"ESC", "RETURN"}},
	)
}

func (m Model) renderInfo(width, height int) string {
	t := m.theme

	panel := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border).
		Width(max(50, width)).
		Height(max(18, height)).
		Padding(1, 2)

	accent := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	text := lipgloss.NewStyle().
		Foreground(t.Text)

	section := func(title, body string) string {
		return accent.Render(title) +
			"\n\n" +
			text.Render(body)
	}

	about := "Marchine is a terminal-native game launcher."

	sources := sourcesHelp()

	rotation := rotationHelp()

	keyboardLine := m.renderShortcutReference
	shortcuts := strings.Join([]string{
		keyboardLine("↑ / ↓, J / K", "Navigate"),
		keyboardLine("Enter", "Launch / Apply"),
		keyboardLine("Esc", "Back / Cancel"),
		keyboardLine("/", "Search"),
		keyboardLine("[ / ]", "Prev / Next Letter"),
		keyboardLine("Tab", "Arcade / Games / Playlists"),
		keyboardLine("P", "Save to Playlist"),
		keyboardLine("C", "Categories"),
		keyboardLine("R", "Refresh Arcade Library"),
		keyboardLine("S", "Setup"),
		keyboardLine("H", "Hide Non-Arcade"),
		keyboardLine("T", "Theme"),
		keyboardLine("I / O", "Info / Credits"),
		keyboardLine("Ctrl+ + / - / 0", "Font + / - / Reset"),
		keyboardLine("Q", "Quit"),
	}, "\n")

	controllerLine := m.renderShortcutReference
	controller := strings.Join([]string{
		controllerLine("D-Pad / LS ↑↓", "Navigate"),
		controllerLine("D-Pad / LS ←→", "Prev / Next Letter"),
		controllerLine("A", "Launch / Apply"),
		controllerLine("B", "Back / Cancel"),
		controllerLine("X", "Info"),
		controllerLine("Y", "Categories"),
		controllerLine("View", "Arcade / Games / Playlists"),
		controllerLine("View + Y", "Save to Playlist"),
		controllerLine("Menu", "Credits"),
		controllerLine("LB / RB", "Hide Non-Arcade / Theme"),
		controllerFontHint(controllerLine),
		controllerLine("LT / RT", "Prev / Next Letter"),
		controllerLine("View + Menu", "Quit"),
	}, "\n")

	stateLabel := func(on bool) string {
		if on {
			return "ON"
		}
		return "OFF"
	}

	quickSettingLine := func(setting int, label, value string) string {
		marker := "  "
		style := text
		if m.infoSetting == setting {
			marker = "> "
			style = accent
		}
		return style.Render(fmt.Sprintf("%s%-20s [ %s ]", marker, label, value))
	}

	themeLabel := ThemeDisplayName(m.theme.Name)
	if m.theme.Background != "" {
		themeLabel = "SIGNAL · " + themeLabel
	}
	quickSettingsBlock := accent.Render("QUICK SETTINGS") + "\n\n" +
		quickSettingLine(infoSettingHideNonArcade, "HIDE NON-ARCADE", stateLabel(m.cfg.Arcade.HideJunk)) + "\n" +
		quickSettingLine(infoSettingTheme, "THEME", themeLabel)
	if m.hasBackgroundSetting() {
		quickSettingsBlock += "\n" + quickSettingLine(infoSettingBackground, "BACKGROUND", backgroundLabel(m.cfg.WindowsBackground))
	}

	if width >= 96 {
		innerW := max(50, width-6)
		gapW := 6

		if width >= 128 {
			gapW = 10
		}

		leftW := max(
			40,
			(innerW-gapW)*47/100,
		)

		rightW := max(
			36,
			innerW-leftW-gapW,
		)

		leftBody := section("ABOUT MARCHINE", about) + "\n\n" +
			section("SOURCES", sources) + "\n\n" +
			section("OPTIONAL DISPLAY ROTATION", rotation) + "\n\n\n" + quickSettingsBlock
		roomierLeft := section("ABOUT MARCHINE", about) + "\n\n\n" +
			section("SOURCES", sources) + "\n\n\n" +
			section("OPTIONAL DISPLAY ROTATION", rotation) + "\n\n\n" + quickSettingsBlock
		if lipgloss.Height(lipgloss.NewStyle().Width(leftW).Render(roomierLeft)) <= height-4 {
			leftBody = roomierLeft
		}
		left := lipgloss.NewStyle().
			Width(leftW).
			Render(
				leftBody,
			)

		// Keep both complete reference lists visible when enough space exists.
		// Using a single line after each heading avoids clipping Quit.
		right := lipgloss.NewStyle().
			Width(rightW).
			Render(
				accent.Render("KEYBOARD SHORTCUTS") + "\n" +
					shortcuts + "\n\n" +
					accent.Render("CONTROLLER") + "\n" +
					controller,
			)

		body := lipgloss.JoinHorizontal(
			lipgloss.Top,
			left,
			strings.Repeat(" ", gapW),
			right,
		)

		if lipgloss.Height(body) <= height-4 {
			return panel.Render(body)
		}
	}

	body := section("ABOUT MARCHINE", about) + "\n\n" +
		section("SOURCES", sources) + "\n\n" +
		section("OPTIONAL DISPLAY ROTATION", rotation) + "\n\n" +
		accent.Render("KEYBOARD SHORTCUTS") + "\n\n" + shortcuts + "\n\n" +
		accent.Render("CONTROLLER") + "\n\n" + controller

	// Quick settings stay reachable; paginate read-only reference text in the
	// remaining room. Left/right (also controller) do not change settings.
	innerW := width-6
	settings := ansi.Wrap(quickSettingsBlock, innerW, "")
	reference := strings.Split(ansi.Wrap(body, innerW, ""), "\n")
	rows := max(1, height-4-lipgloss.Height(settings)-3)
	pages := max(1, (len(reference)+rows-1)/rows)
	page := (m.infoHelpPage%pages+pages)%pages
	first := page*rows
	last := min(len(reference), first+rows)
	label := mutedInfoLabel(t, page+1, pages)
	return panel.Render(settings+"\n\n"+label+"\n"+strings.Join(reference[first:last], "\n"))
}

func mutedInfoLabel(t Theme, page, pages int) string {
	return lipgloss.NewStyle().Foreground(t.Muted).Render(fmt.Sprintf("←/→ HELP  %d/%d", page, pages))
}

func (m Model) renderInfoFooter(width int) string {
	return m.renderShortcutHints(
		shortcutHint{"↑ / ↓", "SELECT"}, shortcutHint{"ENTER", "APPLY"}, shortcutHint{"ESC", "RETURN"},
		shortcutHint{"S", "SETUP"}, shortcutHint{"O", "CREDITS"},
	)
}

func (m Model) renderCredits(width, height int) string {
	t := m.theme

	panel := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border).
		Width(max(50, width)).
		Height(max(18, height)).
		Padding(1, 2)

	accent := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	accent2 := lipgloss.NewStyle().
		Foreground(t.Accent2)

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	creditsText := "MARCHINE — Game Machinery.\n\nCreated and developed by Pierre Dionne.\nAn Albenoir Studio project.\n\nCopyright © 2026 Pierre Dionne (Albenoir Studio).\n\nReleased under GNU GPLv3.\n\nArcade metadata: CatVer 0.289\nAntoPISA / progetto-SNAPS\nwww.progettosnaps.net"

	studioLink := lipgloss.NewStyle().
		Foreground(t.Accent2).
		Underline(true).
		Hyperlink("https://albenoir.com").
		Render("Albenoir Studio")

	creditsText = strings.Replace(
		creditsText,
		"An Albenoir Studio project.",
		"An "+studioLink+" project.",
		1,
	)

	artRaw := creditsBBSArt()
	artW := lipgloss.Width(artRaw)
	innerW := max(44, width-6)

	body := accent.Render("CREDITS") +
		"\n\n"

	// Credits is its own screen now. On wide terminals, copy and BBS artwork
	// share one row so the page stays compact and the art lives on the right.
	const minCopyW = 42
	const creditGap = 7

	if innerW >= minCopyW+creditGap+artW && lipgloss.Height(artRaw)+2 <= height-4 {
		copyW := innerW -
			creditGap -
			artW

		copyBlock := lipgloss.NewStyle().
			Width(copyW).
			Render(
				muted.Render(creditsText),
			)

		artBlock := lipgloss.NewStyle().
			Width(artW).
			Align(lipgloss.Left).
			Render(
				accent2.Render(artRaw),
			)

		body += lipgloss.JoinHorizontal(
			lipgloss.Top,
			copyBlock,
			strings.Repeat(
				" ",
				creditGap,
			),
			artBlock,
		)
	} else {
		copyText := muted.Render(creditsText)
		gap := "\n\n"
		roomierCopy := muted.Render(strings.ReplaceAll(creditsText, "\n\n", "\n\n\n"))
		if lipgloss.Height(body+roomierCopy+"\n\n\n"+artRaw) <= height-4 {
			copyText = roomierCopy
			gap = "\n\n\n"
		}
		body += copyText

		if artW <= innerW && lipgloss.Height(body+gap+artRaw) <= height-4 {
			body += gap
			body += lipgloss.NewStyle().
				Width(innerW).
				Align(lipgloss.Center).
				Render(
					accent2.Render(
						artRaw,
					),
				)
		}
	}

	return panel.Render(compactBody(body, innerW, height-4))
}

func (m Model) renderCreditsFooter(width int) string {
	return m.renderShortcutHints(
		shortcutHint{"ESC", "RETURN"}, shortcutHint{"S", "SETUP"}, shortcutHint{"I", "INFO"},
	)
}

func terminalTooSmall(width, height int) bool {
	return width < minTerminalWidth ||
		height < minTerminalHeight
}

func (m Model) renderTerminalTooSmall(
	width,
	height int,
	privateHost bool,
) string {
	t := m.theme

	accent := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	text := lipgloss.NewStyle().
		Foreground(t.Text)

	if width <= 0 || height <= 0 {
		return ""
	}

	// Keep even the fallback stable at absurdly tiny dimensions.
	if width < 28 || height < 7 || (privateHost && height < 11) {
		message := trim("Terminal too small.", width)
		if privateHost && height >= 2 {
			message += "\n" + trim("F11 FULL/WINDOW", width)
		}
		return lipgloss.Place(
			width,
			height,
			lipgloss.Center,
			lipgloss.Center,
			message,
		)
	}

	message := accent.Render(
		fmt.Sprintf("Terminal too small. (%d x %d)", m.width, m.height),
	) + "\n\n" +
		text.Render(fmt.Sprintf(
			fontRecoveryHint(),
			minTerminalWidth, minTerminalHeight,
		))

	if privateHost {
		message += "\n" + m.renderShortcutHint(shortcutHint{"F11", "FULL/WINDOW"})
	}

	boxW := min(
		48,
		max(
			34,
			width-6,
		),
	)

	box := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(t.Border).
		Width(boxW).
		Padding(1, 2).
		Align(lipgloss.Center).
		Render(message)

	// A single centered container replaces the launcher until there is enough
	// room for the normal two-column layout again.
	return lipgloss.Place(
		width,
		height,
		lipgloss.Center,
		lipgloss.Center,
		box,
	)
}

func wordmark() string {
	letters := map[rune][]string{
		'M': {
			"█   █",
			"██ ██",
			"█ █ █",
			"█   █",
			"█   █",
		},
		'A': {
			" ███ ",
			"█   █",
			"█████",
			"█   █",
			"█   █",
		},
		'R': {
			"████ ",
			"█   █",
			"████ ",
			"█  █ ",
			"█   █",
		},
		'C': {
			" ████",
			"█    ",
			"█    ",
			"█    ",
			" ████",
		},
		'H': {
			"█   █",
			"█   █",
			"█████",
			"█   █",
			"█   █",
		},
		'I': {
			"█████",
			"  █  ",
			"  █  ",
			"  █  ",
			"█████",
		},
		'N': {
			"█   █",
			"██  █",
			"█ █ █",
			"█  ██",
			"█   █",
		},
		'E': {
			"█████",
			"█    ",
			"████ ",
			"█    ",
			"█████",
		},
	}

	word := "MARCHINE"
	rows := make([]string, 5)

	for _, ch := range word {
		for i := 0; i < 5; i++ {
			if rows[i] != "" {
				rows[i] += " "
			}

			rows[i] += letters[ch][i]
		}
	}

	return strings.Join(
		rows,
		"\n",
	)
}

// Compact forms retain all meaningful rows; only decorative vertical space
// is removed when the wrapped content would otherwise exceed its panel.
func compactBody(body string, width, height int) string {
	wrapped := strings.TrimRight(body, "\n")
	if lipgloss.Width(wrapped) > width {
		wrapped = ansi.Wrap(wrapped, max(1, width), "")
	}
	if lipgloss.Height(wrapped) <= height {
		return wrapped
	}
	rows := strings.Split(wrapped, "\n")
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		if strings.TrimSpace(ansi.Strip(row)) != "" {
			out = append(out, row)
		}
	}
	return strings.Join(out, "\n")
}

func tailFit(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if n := ansi.StringWidth(value); n > width {
		return ansi.TruncateLeft(value, n-width+1, "…")
	}
	return value
}

func trim(s string, width int) string {
	if width <= 0 {
		return ""
	}

	if ansi.StringWidth(s) <= width {
		return s
	}

	return ansi.Truncate(s, width, "…")
}

func pad(s string, width int) string {
	if width <= 0 {
		return ""
	}

	n := ansi.StringWidth(s)
	if n >= width {
		return trim(s, width)
	}

	return s + strings.Repeat(" ", width-n)
}
