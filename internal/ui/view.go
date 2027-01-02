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
		v.KeyboardEnhancements.ReportEventTypes = true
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
	case screenAppearance:
		footer := finishFooter(m.pickHints([]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.backLabel(), "BACK"}, {m.kLabel("open_help"), "HELP"}}, []shortcutHint{{m.pLabel("confirm"), "APPLY"}, {m.pLabel("back"), "BACK"}, {m.helpPadLabel(), "HELP"}}))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderAppearance(contentWidth, bodyH), footer}
	case screenGuide:
		footer := finishFooter(m.renderGuideFooter())
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderGuide(contentWidth, bodyH), footer}
	case screenInfo:
		footer := finishFooter(m.renderInfoFooter(footerWidth))
		if m.infoSearching {
			base := m
			base.infoSearching = false
			footer = finishFooter(base.renderInfoFooter(footerWidth))
		}
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderInfo(contentWidth, bodyH), footer}
	case screenCredits:
		footer := finishFooter(m.renderCreditsFooter(footerWidth))
		bodyH := availableBodyHeight(contentHeight, top, 12, header, tabs, footer)
		parts = []string{header, tabs, m.renderCredits(contentWidth, bodyH), footer}
	default:
		footer := finishFooter(m.renderFooter(footerWidth))
		if m.searchMode {
			base := m.librarySearchOrigin()
			footer = finishFooter(base.renderFooter(footerWidth))
		}
		if categories {
			footer = finishFooter(m.renderCategoriesFooter(footerWidth))
		}

		blocks := []string{header, tabs, m.renderSearch(contentWidth)}
		mainH := availableBodyHeight(contentHeight, top, 9, append(blocks, footer)...)
		parts = append(blocks, m.renderMainItemsWithArtwork(contentWidth, mainH, items, lipgloss.Height(header) > 1), footer)
	}

	// Every screen owns the same fixed-height inner viewport. The final footer
	// is anchored to the last row of that viewport so moving between Library,
	// Info, Credits, Categories and Setup can never make the bottom menu jump.
	if m.searchMode || m.infoSearching {
		if m.virtualSearch {
			parts[len(parts)-1] = finishFooter(m.renderVirtualSearchFooter())
		} else {
			parts[len(parts)-1] = finishFooter(m.renderPhysicalSearchFooter())
		}
	}
	content := composePage(parts, contentHeight, top == 0)
	content = frameViewportWithTop(content, w, h, top)
	if categories {
		box := m.renderCategoryBox(max(8, contentHeight-lipgloss.Height(header)-lipgloss.Height(tabs)-lipgloss.Height(parts[len(parts)-1])-3))
		content = centerOverlay(content, box, w, h)
	}

	if m.virtualSearch && m.activeText() != nil {
		content = m.overlayTextKeyboard(content, w, h, top, lipgloss.Height(parts[len(parts)-1]))
	}
	if m.exitPending {
		content = m.renderExit(content, w, h)
	} else if m.screen == screenLibrary && m.playlistRemovePending {
		content = m.renderPlaylistRemoval(content, w, h)
	} else if m.gameDeletePending {
		rows := m.configuredGames()
		if m.gameDeleteAllPending {
			content = m.renderConfirmation(content, w, h, fmt.Sprintf("REMOVE ALL %d GAMES?", len(rows)), "Marchine entries only; no files deleted.", m.confirmYes)
		} else if len(rows) > 0 {
			content = m.renderConfirmation(content, w, h, "REMOVE GAME?", displayText(rows[min(max(0, m.gamePickerCursor), len(rows)-1)].name), m.confirmYes)
		}
	} else if m.playlistDeletePending && len(m.cfg.Playlists) > 0 {
		content = m.renderConfirmation(content, w, h, "DELETE PLAYLIST?", displayText(m.cfg.Playlists[min(max(0, m.playlistCursor), len(m.cfg.Playlists)-1)].Name), m.confirmYes)
	} else if m.importConfirm {
		content = m.renderConfirmation(content, w, h, fmt.Sprintf("IMPORT %d SELECTED GAMES?", m.importSelectedCount()), "", m.confirmYes)
	} else if !m.confirmationPending() && !m.searchMode && !m.infoSearching && !m.virtualSearch {
		content = m.renderThemeNotice(content, w, lipgloss.Height(parts[len(parts)-1]))
	}
	v := tea.NewView(content)
	v.AltScreen = true
	v.KeyboardEnhancements.ReportEventTypes = true
	return configurePlatformView(v, m.theme, m.cfg.WindowsBackground)
}

func (m Model) footerGeometry(width, top int) (int, string) {
	if top != 0 {
		return width, ""
	}
	key := "F11"
	if m.controllerHints {
		key = "VIEW+LT"
	}
	hint := shortcutSeparator + m.renderShortcutHint(shortcutHint{key, "FULL"})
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
	sep := shortcutSeparator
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

	if loadingLabel := m.libraryLoadingLabel(); loadingLabel != "" {
		line += muted.Render("     " + loadingLabel)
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
		if strings.TrimSpace(m.search) != "" || (m.source == library.SourceGames && m.activeFilter() != filterAll) || (m.source == library.SourceArcade && m.filter != "" && m.filter != filterAll && (m.filter != filterArcade || !m.cfg.Arcade.HideJunk)) {
			label = "MATCHES"
			if count == 1 {
				label = "MATCH"
			}
		}
		counter = groupedCount(count) + " " + label
	}
	// Reserve the counter first; the open playlist name uses only spare cells.
	if counter != "" && m.screen == screenLibrary && m.source == library.SourcePlaylists && m.playlistIndex >= 0 && m.playlistIndex < len(m.cfg.Playlists) {
		const separator = " · "
		name := strings.TrimSpace(displayText(m.cfg.Playlists[m.playlistIndex].Name))
		available := width - lipgloss.Width(line) - lipgloss.Width(counter) - counterRightInset - 2 - ansi.StringWidth(separator)
		if available >= 2 && name != "" {
			if name = trim(name, available); name != "" {
				counter = name + separator + counter
			}
		}
	}
	if counter != "" {
		if gap := width - lipgloss.Width(line) - lipgloss.Width(counter) - counterRightInset; gap >= 2 {
			line += strings.Repeat(" ", gap) + muted.Render(counter) + strings.Repeat(" ", counterRightInset)
		}
	}

	// Keep the Info version inside the frame with a two-cell right inset.
	// Never overlap source tabs or other status information.
	if m.screen == screenCredits && strings.TrimSpace(m.Version) != "" {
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

	filters := m.filters()

	if len(filters) == 0 {
		return muted.Render("NO CATEGORIES")
	}

	counts := make(map[string]int, len(filters))
	if m.source == library.SourceGames {
		counts = m.pcCategoryCounts()
	} else {
		for _, g := range m.arcade {
			counts[filterAll]++
			if !g.NonArcade {
				counts[filterArcade]++
			}
			if m.cfg.Arcade.HideJunk && g.NonArcade {
				continue
			}
			if g.Vertical {
				counts[filterVertical]++
			}
			switch g.Category {
			case filterAll, filterArcade, filterVertical, filterNonArcade:
				// Synthetic filters are counted by their own predicates.
			default:
				counts[primaryCategory(g)]++
			}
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
		accent.Render(strings.ToUpper(string(m.source)) + " CATEGORIES"),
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
				pad(compactSelection(t, marker+trim(category, nameW-2)), nameW) + text.Render(" "+count),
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
	if m.controllerHints {
		hints := []shortcutHint{{m.pLabel("confirm"), "APPLY"}, {m.pLabel("back"), "BACK"}}
		if key := m.pLabel("open_setup"); key != "" {
			hints = append(hints, shortcutHint{key, "SETUP"})
		}
		return m.renderShortcutHints(append(hints, shortcutHint{m.helpPadLabel(), "HELP"})...)
	}
	return m.renderShortcutHintsFit(width,
		[]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.backLabel(), "BACK"}, {m.kLabel("open_setup"), "SETUP"}, {m.kLabel("open_help"), "HELP"}},
		[]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.backLabel(), "BACK"}, {m.kLabel("open_help"), "HELP"}},
	)
}

// Metadata-only panels return space to the name-first list.
func mainPanelWidths(width int, artwork bool) (left, right int) {
	right = min(48, max(32, width*40/100), width-46)
	if artwork && width >= sculpturePanelWidth()+46 {
		right = sculpturePanelWidth()
	}
	return width - right - 2, right
}

func (m Model) renderSearchField(width int, query, placeholder string, active bool) string {
	style := lipgloss.NewStyle().Foreground(m.theme.Text)
	border := lipgloss.NewStyle().Foreground(m.theme.Border)
	if active {
		query = m.renderEditValue(query, max(1, width-4))
	} else if query == "" {
		query = placeholder
		style = style.Foreground(m.theme.Muted)
	} else {
		query = tailFit(displayText(query), max(1, width-4))
	}
	inside := style.Render(query)
	if active {
		// The caret is a terminal cell; style it without adding another field.
		inside = strings.Replace(inside, "▌", lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true).Render("▌"), 1)
	}
	return border.Render("┌"+strings.Repeat("─", width-2)+"┐") + "\n" +
		border.Render("│") + pad(" "+inside, width-2) + border.Render("│") + "\n" +
		border.Render("└"+strings.Repeat("─", width-2)+"┘")
}

func (m Model) renderSearch(width int) string {
	if m.letterJump != "" {
		return m.renderSearchField(width, "INDEX · "+m.letterJump, "", false)
	}
	placeholder := "Search games"
	if m.source == library.SourceGames && m.activeFilter() != filterAll {
		placeholder = m.activeFilter() + " · Search games"
	}
	return m.renderSearchField(width, m.search, placeholder, m.searchMode)
}

func (m Model) renderMainItemsWithArtwork(width, height int, items []library.Game, allowArtwork bool) string {
	var g library.Game
	ok := m.cursor >= 0 && m.cursor < len(items)
	if ok {
		g = items[m.cursor]
	}
	// Keep the original detail panel and its artwork stable during either search mode.
	if m.searchMode {
		g, ok = m.librarySearchOrigin().selected()
	}
	// Reserve a selection-independent detail area before deciding artwork visibility.
	_, artH := sculptureDimensions()
	artW := sculpturePanelWidth()
	artwork := allowArtwork && width >= artW+46 && height >= artH+3+m.artworkDetailReserve(artW)
	leftW, rightW := mainPanelWidths(width, artwork)
	left := m.renderListItems(leftW, height, items)
	right := m.renderDetailGameWithArtwork(rightW, height, g, ok, artwork)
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

	columns := libraryListColumns(innerW, m.source)
	b.WriteString(muted.Render(libraryListRow(columns, library.Game{}, m.source, "", true)))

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

		row := libraryListRow(columns, g, m.source, marker, false)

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
				if m.controllerHints {
					empty = "PLAYLIST EMPTY · USE " + m.pLabel("save_to_playlist") + " IN ARCADE OR GAMES"
				}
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

// artworkDetailReserve protects only essential rows, never optional metadata.
func (m Model) artworkDetailReserve(width int) int {
	rows := 2 // title, breathing room
	if m.source == library.SourcePlaylists {
		rows++
	}
	// Status rows are shared by the view, not by the selected game.
	return rows + len(m.detailGameLines(width, library.Game{}, false)) - 1
}

func (m Model) renderDetailGameWithArtwork(width, height int, g library.Game, ok, artwork bool) string {
	t := m.theme
	panel := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).Width(width).Height(height)
	innerW := width - 2
	detail := m.detailGameLines(width, g, ok)
	// Compose the fixed artwork prefix first. Its spacing must not depend on
	// optional metadata, including descriptions arriving asynchronously.
	var prefix []string
	artW, artH := sculptureDimensions()
	reserve := m.artworkDetailReserve(width)
	if artwork && innerW-2 >= artW && height-2 >= artH+1+reserve {
		art := FightstickSculpture(innerW-2, artH, t)
		if art != "" {
			for _, line := range strings.Split(art, "\n") {
				prefix = append(prefix, " "+line+" ")
			}
			prefix = append(prefix, lipgloss.NewStyle().Foreground(t.Accent2).Render(strings.Repeat("─", innerW)))
		}
	}
	// Keep the artwork layout unchanged. Without artwork, spend spare rows
	// on the full title before optional metadata.
	titleRows := 1
	if ok && len(prefix) == 0 {
		optional := 0
		if g.Source == library.SourceArcade {
			optional = len(arcadeDetailLines(g, innerW))
		}
		budget := max(1, height-2-len(detail)+optional+1)
		wrapped := strings.Split(ansi.Wrap(displayText(g.Name), innerW, ""), "\n")
		if len(wrapped) <= budget {
			style := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
			for i := range wrapped {
				wrapped[i] = style.Render(wrapped[i])
			}
			detail = append(wrapped, detail[1:]...)
			titleRows = len(wrapped)
		}
	}
	if ok && g.Source == library.SourceArcade {
		// Trim only optional arcade rows, preserving the title and status.
		pos := titleRows + 1
		if m.source == library.SourcePlaylists {
			pos++
		}
		count := len(arcadeDetailLines(g, innerW))
		keep := min(count, max(0, height-2-len(prefix)-len(detail)+count))
		if keep < count {
			detail = append(detail[:pos+keep], detail[pos+count:]...)
		}
	}
	if ok && g.Source == library.SourceGames {
		budget := height - 2 - len(prefix) - len(detail)
		lines := pcMetadataDetailLines(g, innerW, budget)
		if len(lines) > 0 {
			pos := titleRows + 1
			if m.source == library.SourcePlaylists {
				pos++
			}
			metaStyle := lipgloss.NewStyle().Foreground(t.Text)
			for i, line := range lines {
				lines[i] = metaStyle.Render(line)
			}
			merged := make([]string, 0, len(detail)+len(lines))
			merged = append(merged, detail[:pos]...)
			merged = append(merged, lines...)
			detail = append(merged, detail[pos:]...)
		}
	}
	detail = append(prefix, detail...)
	return panel.Render(strings.Join(detail, "\n"))
}

func (m Model) detailGameLines(width int, g library.Game, ok bool) []string {
	t := m.theme
	accent := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	text := lipgloss.NewStyle().Foreground(t.Text)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	warn := lipgloss.NewStyle().Foreground(t.Warning)
	innerW := width - 2
	var detail []string
	if ok {
		detail = append(detail, accent.Render(trim(displayText(g.Name), innerW)), "")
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
	status := strings.TrimSpace(displayText(m.status))
	if (m.source == library.SourceArcade || (ok && g.Source == library.SourceArcade)) && !detailStatusVisible(status) {
		status = displayText(m.arcadeDiagnostic())
	}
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

	return detail
}

func (m Model) libraryBackLabel() string {
	if m.search != "" {
		return "CLEAR"
	}
	return "BACK"
}

func (m Model) renderFooter(width int) string {
	if m.searchMode {
		return m.renderPhysicalSearchFooter()
	}
	if m.source == library.SourcePlaylists && m.playlistRemovePending {
		return m.confirmationHints()
	}

	if m.controllerHints {
		full := []shortcutHint{{m.pLabel("confirm"), "PLAY"}}
		if m.source != library.SourcePlaylists {
			full = append(full, shortcutHint{m.pLabel("categories"), "CATEGORIES"})
		}
		full = append(full, shortcutHint{m.pLabel("search"), "SEARCH"})
		if m.source == library.SourcePlaylists {
			full = append(full, shortcutHint{m.pLabel("remove_playlist_item"), "REMOVE"}, shortcutHint{m.pLabel("back"), m.libraryBackLabel()})
		}
		full = append(full, shortcutHint{m.pLabel("cycle_source"), "SOURCE"})
		if key := m.pLabel("open_setup"); m.source != library.SourcePlaylists && key != "" {
			full = append(full, shortcutHint{key, "SETUP"})
		}
		full = append(full, shortcutHint{m.helpPadLabel(), "HELP"}, shortcutHint{m.pLabel("quit"), "QUIT"})
		return m.renderShortcutHints(full...)
	}

	// Screen-specific actions first, then source navigation, then global
	// INFO/QUIT. Keep this order across all three library sources.
	full := []shortcutHint{{m.acceptLabel(), "PLAY"}}
	if m.source != library.SourcePlaylists {
		full = append(full, shortcutHint{m.kLabel("categories"), "CATEGORIES"})
	}
	full = append(full, shortcutHint{m.kLabel("search"), "SEARCH"})
	if m.source == library.SourcePlaylists {
		full = append(full, shortcutHint{m.kLabel("remove_playlist_item"), "REMOVE"}, shortcutHint{m.backLabel(), m.libraryBackLabel()})
	}
	full = append(full, shortcutHint{m.kLabel("cycle_source"), "SOURCE"})
	if m.source != library.SourcePlaylists {
		full = append(full, shortcutHint{m.kLabel("open_setup"), "SETUP"})
	}
	full = append(full, shortcutHint{m.kLabel("open_help"), "HELP"}, shortcutHint{m.kLabel("quit"), "QUIT"})
	// Keep existing compact footer density. Refresh is a secondary keyboard
	// action and is always documented in HELP and the User Guide.
	refreshHint := shortcutHint{m.kLabel("refresh_arcade"), "REFRESH"}
	withRefresh := append([]shortcutHint{}, full[:len(full)-2]...)
	withRefresh = append(withRefresh, refreshHint)
	withRefresh = append(withRefresh, full[len(full)-2:]...)
	if rendered := m.renderShortcutHints(withRefresh...); lipgloss.Width(rendered) <= width {
		return rendered
	}
	return m.renderShortcutHints(full...)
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

	b.WriteString("\n\n")

	libraryCount := fmt.Sprintf("%d games", len(m.arcade))
	if m.arcadeMeta.MAMEVersion != "" {
		libraryCount += "  ·  " + trim(displayText(m.arcadeMeta.MAMEVersion), 36)
	}
	b.WriteString(muted.Render("LIBRARY "))
	b.WriteString(text.Render(trim(libraryCount, innerW-8)))
	b.WriteString("\n\n")

	// Validate the displayed draft paths, not a separate copy of the paths.
	mameCandidate := config.InputPath(strings.TrimSpace(m.setupMAME))
	if mameCandidate == "" {
		mameCandidate = "mame"
	}
	emulatorState, emulatorStyle := "NOT FOUND", warn
	if _, err := exec.LookPath(mameCandidate); err == nil {
		emulatorState, emulatorStyle = "OK", accent2
	}
	romCandidate := config.InputPath(strings.TrimSpace(m.setupROM))
	romState, romStyle := "AUTO-DETECT", muted
	if romCandidate != "" {
		romState, romStyle = "NOT FOUND", warn
		if st, err := os.Stat(romCandidate); err == nil && st.IsDir() {
			romState, romStyle = "OK", accent2
		}
	}
	savedMAME := strings.TrimSpace(m.cfg.Arcade.MAMECommand)
	if savedMAME == "" {
		savedMAME = "mame"
	}
	if p, err := exec.LookPath(savedMAME); err == nil {
		savedMAME = p
	}
	resolvedMAME := mameCandidate
	if p, err := exec.LookPath(mameCandidate); err == nil {
		resolvedMAME = p
	}
	savedROM := ""
	if len(m.cfg.Arcade.ROMPaths) > 0 {
		savedROM = strings.TrimSpace(m.cfg.Arcade.ROMPaths[0])
	}
	for _, field := range []struct {
		id           int
		label, state string
		style        lipgloss.Style
		unsaved      bool
	}{
		{setupFieldMAME, "EMULATOR EXECUTABLE", emulatorState, emulatorStyle, resolvedMAME != savedMAME},
		{setupFieldROM, "PRIMARY ROM PATH", romState, romStyle, romCandidate != savedROM},
	} {
		b.WriteString(muted.Render(field.label + " · "))
		if m.setupEditing && m.setupField == field.id {
			b.WriteString(muted.Render("EDITING"))
		} else {
			b.WriteString(field.style.Render(field.state))
			if field.unsaved {
				b.WriteString(muted.Render(" · UNSAVED"))
			}
		}
		b.WriteByte('\n')
		b.WriteString(m.renderSetupField(field.id, innerW, selected, text, muted))
		b.WriteString("\n\n")
	}

	b.WriteString(
		muted.Render("CONFIG "),
	)

	b.WriteString(
		text.Render(
			trim(
				displayText(m.configPath),
				innerW-7,
			),
		),
	)

	b.WriteString("\n\n")
	if height >= 34 {
		b.WriteByte('\n')
		b.WriteString(muted.Render(strings.Repeat("─", innerW)))
		b.WriteString("\n\n")
	}

	// ARCADE stays first, matching Marchine's source order.
	b.WriteString(accent.Render("GAMES SETUP"))
	b.WriteString("\n\n")
	b.WriteString(muted.Render("LIBRARY "))
	b.WriteString(text.Render(fmt.Sprintf("%d games", len(m.games))))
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
			b.WriteString(compactSelection(t, row))
		} else {
			b.WriteString(text.Render(row))
		}
		if action.field != setupFieldRemoveGame {
			b.WriteByte('\n')
			if height >= 34 {
				b.WriteByte('\n')
			}
		}
	}
	if status := m.setupFeedback(); status != "" {
		b.WriteString("\n\n")
		if strings.HasPrefix(status, "IMPORT COMPLETE ·") {
			b.WriteString(muted.Render(trim(displayText(status), innerW)))
		} else {
			b.WriteString(warn.Render(trim(displayText(status), innerW)))
		}
	}

	// Spend spare rows on separation, never on displacing the footer or status.
	body := b.String()
	room := height - 4 - lipgloss.Height(body)
	if room > 0 {
		body = strings.Replace(body, "\n"+muted.Render("CONFIG "), "\n\n"+muted.Render("CONFIG "), 1)
	}
	if room > 1 {
		body = strings.Replace(body, "\n"+muted.Render("PRIMARY ROM PATH · "), "\n\n"+muted.Render("PRIMARY ROM PATH · "), 1)
	}

	return panel.
		Width(max(50, width)).
		Height(max(16, height)).
		Padding(1, 2).
		Render(compactBody(body, innerW, height-4))
}

// Success notices use the reserved footer row; actionable feedback stays in Setup.
func (m Model) setupFeedback() string {
	status := m.status
	if status == "" || status == "READY" || status == "ARCADE SETUP" {
		if diagnostic := m.arcadeDiagnostic(); diagnostic != "" {
			return diagnostic
		}
	}
	switch {
	case status == "", status == "READY", status == "ARCADE SETUP", status == "ARCADE SETTINGS SAVED",
		strings.HasPrefix(status, "ARCADE READY"), strings.HasPrefix(status, "GAME ADDED ·"),
		strings.HasPrefix(status, "GAME UPDATED ·"), strings.HasPrefix(status, "GAME REMOVED ·"),
		strings.HasPrefix(status, "GAME LIBRARY CLEARED ·"):
		return ""
	case strings.HasPrefix(status, "IMPORT COMPLETE ·"):
		if strings.HasSuffix(status, " · 0 SKIPPED") {
			return ""
		}
	}
	return status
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
		value = m.renderEditValue(m.setupBuffer, width-2)
		isHint = false
	}

	row := "> " +
		pad(
			trim(
				displayText(value),
				width-2,
			),
			width-2,
		)

	if m.setupField == field {
		if m.setupEditing {
			return selected.Render(row)
		}
		return compactSelection(m.theme, row)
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
	if m.setupEditing && m.virtualSearch {
		return m.renderVirtualSearchFooter()
	}
	if m.controllerHints {
		if m.setupEditing {
			return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "KEYBOARD"}, shortcutHint{m.pLabel("text_toggle_hints"), "HINTS"}, shortcutHint{m.pLabel("text_apply"), "APPLY"}, shortcutHint{m.pLabel("back"), "CANCEL"}, shortcutHint{m.helpPadLabel(), "HELP"})
		}
		if m.setupField >= setupFieldAddGame {
			return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "SELECT"}, shortcutHint{m.pLabel("back"), "BACK"}, shortcutHint{m.helpPadLabel(), "HELP"})
		}
		return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "EDIT"}, shortcutHint{m.pLabel("save_configuration"), "SAVE"}, shortcutHint{m.pLabel("refresh_arcade"), "REFRESH"}, shortcutHint{m.pLabel("back"), "BACK"}, shortcutHint{m.helpPadLabel(), "HELP"})
	}
	if m.setupEditing {
		return m.renderShortcutHintsFit(width,
			[]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.kLabel("save_configuration"), "SAVE"}, {"CTRL+SHIFT+V", "PASTE"}, {m.backLabel(), "CANCEL"}, {m.kLabel("text_toggle_hints"), "HINTS"}, {m.kLabel("contextual_help"), "HELP"}},
			[]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.kLabel("save_configuration"), "SAVE"}, {m.backLabel(), "CANCEL"}, {m.kLabel("text_toggle_hints"), "HINTS"}, {m.kLabel("contextual_help"), "HELP"}},
		)
	}
	if m.setupField >= setupFieldAddGame {
		return m.renderShortcutHints(
			shortcutHint{m.acceptLabel(), "SELECT"}, shortcutHint{m.backLabel(), "BACK"}, shortcutHint{m.kLabel("open_help"), "HELP"},
		)
	}
	return m.renderShortcutHints(shortcutHint{m.acceptLabel(), "EDIT"}, shortcutHint{m.kLabel("save_configuration"), "SAVE"}, shortcutHint{m.kLabel("refresh_arcade"), "REFRESH"}, shortcutHint{m.backLabel(), "BACK"}, shortcutHint{m.kLabel("open_help"), "HELP"})
}

func (m Model) renderInfoFooter(width int) string {
	back := "BACK"
	if m.infoQuery != "" {
		back = "CLEAR"
	}
	if m.controllerHints {
		if m.infoSearching {
			return m.renderPhysicalSearchFooter()
		}
		hints := []shortcutHint{{m.directionLabel(false), "SCROLL"}, {m.pLabel("search"), "SEARCH"}, {m.pLabel("back"), back}}
		if m.pLabel("open_guide") != "" {
			hints = append(hints, shortcutHint{m.pLabel("open_guide"), "GUIDE"})
		}
		if !m.contextualHelpActive() {
			if key := m.pLabel("open_setup"); key != "" {
				hints = append(hints, shortcutHint{key, "SETUP"})
			}
			hints = append(hints, shortcutHint{m.pLabel("open_about"), "ABOUT"})
		}
		return m.renderShortcutHints(hints...)
	}
	if m.infoSearching {
		return m.renderShortcutHints(shortcutHint{m.acceptLabel(), "DONE"}, shortcutHint{m.backLabel(), "CANCEL"}, shortcutHint{m.kLabel("text_clear"), "CLEAR"})
	}
	if m.contextualHelpActive() {
		return m.renderShortcutHints(shortcutHint{m.directionLabel(false), "SCROLL"}, shortcutHint{m.kLabel("search"), "SEARCH"}, shortcutHint{m.kLabel("open_guide"), "GUIDE"}, shortcutHint{m.backLabel(), back})
	}
	return m.renderShortcutHints(
		shortcutHint{m.directionLabel(false), "SCROLL"}, shortcutHint{m.kLabel("search"), "SEARCH"}, shortcutHint{m.kLabel("open_guide"), "GUIDE"}, shortcutHint{m.backLabel(), back},
		shortcutHint{m.kLabel("open_setup"), "SETUP"}, shortcutHint{m.kLabel("open_about"), "ABOUT"},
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

	muted := lipgloss.NewStyle().
		Foreground(t.Muted)

	creditsText := "MARCHINE — Game Machinery.\nTerminal-native game launcher.\n\nCreated and developed by Pierre Dionne.\nAn Albenoir Studio project.\n\nCopyright © 2026 Pierre Dionne (Albenoir Studio).\n\nLicense: GNU GPLv3.\nDownload: itch.io (project URL pending)\nSource: github.com/Magik23/Marchine\n\nCREDITS\nArcade category metadata: CatVer (when available)\nAntoPISA / progetto-SNAPS\nwww.progettosnaps.net\nPC metadata: Fronkon Games Steam CSV / Wikidata (pilot)"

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

	innerW := max(44, width-6)
	body := accent.Render("ABOUT") + "\n\n" + muted.Render(creditsText)

	return panel.Render(compactBody(body, innerW, height-4))
}

func (m Model) renderCreditsFooter(width int) string {
	if m.controllerHints {
		return m.renderShortcutHints(shortcutHint{m.pLabel("back"), "BACK"}, shortcutHint{m.helpPadLabel(), "HELP"})
	}
	return m.renderShortcutHints(
		shortcutHint{m.backLabel(), "BACK"}, shortcutHint{m.kLabel("open_help"), "HELP"},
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
			key := "F11"
			if m.controllerHints {
				key = "VIEW+LT"
			}
			message += "\n" + trim(key+" FULLSCREEN", width)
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
		key := "F11"
		if m.controllerHints {
			key = "VIEW+LT"
		}
		message += "\n" + m.renderShortcutHint(shortcutHint{key, "FULLSCREEN"})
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
