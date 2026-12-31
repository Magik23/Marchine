package ui

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/magik23/marchine/internal/config"
)

// An import candidate is only a reference to a user's existing launcher.
// Scanning and previewing never execute, copy, rename or modify game files.
type importCandidate struct {
	game      config.GameConfig
	path      string
	kind      string
	selected  bool
	duplicate bool
	direct    bool // discovered from an explicitly supplied regular file, not a scan
}

func (m *Model) openGameImport() {
	m.screen = screenGameImportPath
	m.importPattern = ""
	m.importBuffer = ""
	m.importEditing = false
	m.importCustomSelected = false
	m.editCursor = 0
	m.virtualSearch = false
	m.importCandidates = nil
	m.importCursor = 0
	m.importConfirm = false
	m.importSkipped = 0
	m.status = "ADD GAMES · ENTER PATH OR PATTERN"
}

func (m Model) updateGameImportPath(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, m.bindingScope())
	if m.importEditing {
		switch msg.id {
		case "text_cancel":
			m.importEditing, m.virtualSearch = false, false
			m.importBuffer = ""
			m.status = "PATH EDIT CANCELLED"
		case "text_accept":
			m.importPattern = m.importBuffer
			m.importBuffer = ""
			m.importEditing, m.virtualSearch = false, false
			m.importCustomSelected = false
			if strings.TrimSpace(m.importPattern) == "" {
				m.status = "PATH CLEARED"
				return m, nil
			}
			m.discoverGameImport()
		default:
			m.editText(&m.importBuffer, msg, 0)
		}
		return m, nil
	}
	switch msg.id {
	case "quit":
		return m.requestExit()
	case "back":
		m.screen = screenSetup
		m.setupField = setupFieldAddGame
	case "navigate_up", "navigate_down", "previous_field", "next_field":
		m.importCustomSelected = !m.importCustomSelected
	case "confirm":
		if m.importCustomSelected {
			// Custom intent is explicit. Never turn an unsuccessful search
			// (or a path still in the input) into an unverified launch entry.
			m.openGameEditor(-1)
		} else {
			m.importEditing = true
			m.importBuffer = m.importPattern
			m.editCursor = 0
		}
	}
	return m, nil
}

// Applying a nonempty path is the discovery action, not a save. Only literal
// regular-file input opens the singleton editor; one result from a scan is
// still a batch preview, including recursive and Steam discoveries.
func (m *Model) discoverGameImport() {
	m.importCandidates = nil
	m.importCursor, m.importSkipped = 0, 0
	m.importConfirm = false
	candidates, skipped, err := discoverImportCandidates(m.importPattern, m.cfg.Games)
	if err != nil {
		m.status = "IMPORT ERROR: " + err.Error()
		return
	}
	if len(candidates) == 0 {
		m.status = fmt.Sprintf("IMPORT: NO SUPPORTED FILES · %d SKIPPED", skipped)
		return
	}
	if len(candidates) == 1 && candidates[0].direct {
		c := candidates[0]
		m.openGameEditor(-1)
		m.gameDraft = c.game
		m.gameImportOrigin = &c
		if c.duplicate {
			m.status = "GAME ALREADY ADDED · CHANGE LAUNCH DETAILS OR CANCEL"
		}
		return
	}
	m.importCandidates = candidates
	m.importSkipped = skipped
	m.screen = screenGameImportPreview
	m.status = fmt.Sprintf("IMPORT PREVIEW · %d MATCHES", len(candidates))
}

func (m Model) updateGameImportPreview(input keyInput) (tea.Model, tea.Cmd) {
	var msg routedKey
	if m.importConfirm {
		msg = m.routeKey(input, bindConfirm)
	} else {
		msg = m.routeKey(input, bindImportPreview)
	}
	if m.importConfirm {
		switch msg.id {
		case "confirm_yes":
			cmd := m.commitGameImport()
			return m, cmd
		case "confirm_no":
			m.importConfirm = false
		}
		return m, nil
	}

	n := len(m.importCandidates)
	if n == 0 {
		m.screen = screenGameImportPath
		return m, nil
	}
	switch msg.id {
	case "quit":
		return m.requestExit()
	case "back":
		m.screen = screenGameImportPath
		m.status = "IMPORT PATH"
	case "navigate_up", "previous_field":
		m.importCursor = (m.importCursor - 1 + n) % n
	case "navigate_down", "next_field":
		m.importCursor = (m.importCursor + 1) % n
	case "first":
		m.importCursor = 0
	case "last":
		m.importCursor = n - 1
	case "page_up":
		m.importCursor = max(0, m.importCursor-max(1, m.importRowsVisible()))
	case "page_down":
		m.importCursor = min(n-1, m.importCursor+max(1, m.importRowsVisible()))
	case "toggle_candidate", "confirm":
		if !m.importCandidates[m.importCursor].duplicate {
			m.importCandidates[m.importCursor].selected = !m.importCandidates[m.importCursor].selected
		}
	case "select_all_candidates":
		for i := range m.importCandidates {
			if !m.importCandidates[i].duplicate {
				m.importCandidates[i].selected = true
			}
		}
	case "select_no_candidates":
		for i := range m.importCandidates {
			m.importCandidates[i].selected = false
		}
	case "import_candidates":
		if m.importSelectedCount() == 0 {
			m.status = "IMPORT: NO GAMES SELECTED"
		} else if m.demo {
			m.status = "IMPORT DISABLED IN DEMO MODE"
		} else {
			m.importConfirm = true
			m.confirmYes = false
		}
	}
	return m, nil
}

func (m Model) importSelectedCount() int {
	n := 0
	for _, c := range m.importCandidates {
		if c.selected && !c.duplicate {
			n++
		}
	}
	return n
}

func (m *Model) commitGameImport() tea.Cmd {
	if m.demo {
		m.importConfirm = false
		m.status = "IMPORT DISABLED IN DEMO MODE"
		return nil
	}
	next := m.gameConfigForSave()
	seen := make(map[string]bool, len(next.Games)+len(m.importCandidates))
	for _, g := range next.Games {
		seen[gameImportKey(g)] = true
	}
	added, skipped := 0, 0
	for _, c := range m.importCandidates {
		if !c.selected || c.duplicate {
			continue
		}
		// A shortcut can disappear after preview (or be replaced by a directory).
		if !importCandidateAvailable(c) {
			skipped++
			continue
		}
		key := gameImportKey(c.game)
		if seen[key] {
			skipped++
			continue
		}
		game := c.game
		game.Args = append([]string(nil), game.Args...)
		next.Games = append(next.Games, game)
		seen[key] = true
		added++
	}
	if added == 0 {
		m.importConfirm = false
		m.status = "IMPORT: NO NEW GAMES TO SAVE"
		return nil
	}
	if err := next.EnsureGameIDs(); err != nil {
		m.importConfirm = false
		m.status = "IMPORT ID FAILED: " + err.Error()
		return nil
	}
	if err := config.SaveChecked(m.configPath, &next); err != nil {
		m.importConfirm = false
		m.status = "IMPORT SAVE FAILED: " + err.Error()
		return nil
	}
	m.cfg = next
	m.reloadGames()
	m.importConfirm = false
	m.screen = screenSetup
	m.setupField = setupFieldAddGame
	m.status = fmt.Sprintf("IMPORT COMPLETE · %d ADDED · %d SKIPPED", added, skipped+m.importSkipped)
	if added == 1 {
		return tea.Batch(m.showTemporaryNotice("GAME ADDED"), m.gameMetadataCmd())
	}
	return tea.Batch(m.showTemporaryNotice(fmt.Sprintf("%d GAMES ADDED", added)), m.gameMetadataCmd())
}

// Both direct-file and batch saves use the same on-disk revalidation.
func importCandidateAvailable(c importCandidate) bool {
	st, err := os.Stat(c.path)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	switch c.kind {
	case "EXECUTABLE":
		return importableExecutable(c.path, st.Mode())
	case "STEAM":
		current, ok := steamManifestCandidate(c.path)
		return ok && gameImportKey(current.game) == gameImportKey(c.game)
	case "DESKTOP":
		_, ok := desktopImportName(c.path)
		return ok
	case "SHORTCUT", "STEAM URL":
		if current, ok := platformImportCandidate(c.path); ok {
			return gameImportKey(current.game) == gameImportKey(c.game)
		}
		return false
	default:
		return true
	}
}

func (m Model) importRowsVisible() int {
	// Calculate the same body height as View() so PgUp/PgDown advance
	// by exactly one visible import list rather than an approximate page.
	w, h := m.width, m.height
	if w <= 0 {
		w = minTerminalWidth
	}
	if h <= 0 {
		h = minTerminalHeight
	}
	top := platformTopGutter()
	cw, ch := w-2, h-1-top
	fw, hint := m.footerGeometry(cw, top)
	footer := m.pageFooter(m.renderGameImportFooter(fw), hint, fw)
	bodyH := availableBodyHeight(ch, top, 12, m.renderHeader(cw, ch),
		m.renderSourceTabsCount(cw, 0), footer)
	return max(1, bodyH-14)
}

func (m Model) renderGameImport(width, height int) string {
	t := m.theme
	accent := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	text := lipgloss.NewStyle().Foreground(t.Text)
	selected := lipgloss.NewStyle().Foreground(t.SelectText).Background(t.Selection).Bold(true)
	warn := lipgloss.NewStyle().Foreground(t.Warning)
	innerW := max(46, width-8)
	var b strings.Builder
	b.WriteString(accent.Render("ADD GAMES"))
	if m.screen == screenGameImportPreview {
		b.WriteString(muted.Render("  // IMPORT PREVIEW"))
	}
	b.WriteString("\n\n")
	if m.screen == screenGameImportPath {
		if m.virtualSearch && (strings.HasPrefix(m.status, "IMPORT ERROR") || strings.HasPrefix(m.status, "IMPORT: ")) {
			b.WriteString(warn.Render(trim(displayText(m.status), innerW)) + "\n")
		}
		b.WriteString(muted.Render("PATH OR PATTERN"))
		b.WriteByte('\n')
		line := tailFit(displayText(m.importPattern), innerW-2)
		if m.importEditing {
			line = m.renderEditValue(m.importBuffer, innerW-2)
		}
		pathLine := "> " + pad(trim(line, innerW-2), innerW-2)
		if m.importCustomSelected && !m.importEditing {
			b.WriteString(text.Render(pathLine))
		} else {
			b.WriteString(selected.Render(pathLine))
		}
		b.WriteString("\n\n")
		if m.importCustomSelected && !m.importEditing {
			b.WriteString(selected.Render(" CUSTOM GAME "))
		} else {
			b.WriteString(text.Render(" CUSTOM GAME "))
		}
		b.WriteString(muted.Render("  Command, arguments, working directory"))
		b.WriteString("\n\n")
		b.WriteString(text.Render(importExample()))
		b.WriteByte('\n')
		b.WriteString(muted.Render(importExampleSecondary()))
		b.WriteString("\n\n")
		b.WriteString(muted.Render("File: configure one game. Directory or pattern: preview matches."))
		b.WriteByte('\n')
		b.WriteString(muted.Render("Append /** for recursive scan; results start unselected."))
		if !m.virtualSearch && (strings.HasPrefix(m.status, "IMPORT ERROR") || strings.HasPrefix(m.status, "IMPORT: ")) {
			b.WriteString("\n\n\n")
			b.WriteString(warn.Render(trim(displayText(m.status), innerW)))
		}
	} else {
		total := len(m.importCandidates)
		b.WriteString(muted.Render("MATCHED  " + trim(m.importPattern, innerW-28)))
		b.WriteString("\n")
		b.WriteString(accent.Render(fmt.Sprintf("%d SELECTED  ·  %d/%d  ·  %d SKIPPED", m.importSelectedCount(), m.importCursor+1, total, m.importSkipped)))
		b.WriteString("\n\n")
		rows := max(1, height-14)
		// Track the highlighted row around 3/5 of the visible playlist,
		// matching the main ARCADE browsing experience.
		anchor := max(1, rows*3/5)
		start := min(max(0, m.importCursor-anchor), max(0, total-rows))
		end := min(total, start+rows)
		for i := start; i < end; i++ {
			c := m.importCandidates[i]
			mark := "[ ]"
			if c.duplicate {
				mark = "[-]"
			} else if c.selected {
				mark = "[x]"
			}
			kind := c.kind
			if c.duplicate {
				kind = "ALREADY ADDED"
			}
			nameW := max(12, innerW-20)
			line := mark + " " + pad(trim(displayText(c.game.Name), nameW-4), nameW-4) + " " + kind
			line = pad(trim(line, innerW-2), innerW-2)
			if i == m.importCursor {
				label := "> " + mark + " " + trim(displayText(c.game.Name), nameW-4)
				b.WriteString(pad(compactSelection(t, label), nameW+2) + text.Render(" "+trim(kind, max(0, innerW-nameW-3))))
			} else {
				b.WriteString(text.Render("  " + line))
			}
			b.WriteByte('\n')
		}
		b.WriteString("\n")
		if total > 0 {
			b.WriteString(muted.Render("PATH  " + trim(m.importCandidates[min(max(0, m.importCursor), total-1)].path, innerW-7)))
			b.WriteByte('\n')
		}
		if m.importConfirm {
			b.WriteString(warn.Render(fmt.Sprintf("IMPORT %d SELECTED GAMES INTO MARCHINE?", m.importSelectedCount())))
			b.WriteString("\n")
			b.WriteString(m.confirmationChoices() + "    " + m.confirmationHints())
		} else if m.controllerHints {
			b.WriteString(m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "TOGGLE"}, shortcutHint{m.pLabel("select_all_candidates"), "ALL"}, shortcutHint{m.pLabel("select_no_candidates"), "NONE"}, shortcutHint{m.pLabel("import_candidates"), "IMPORT"}))
		} else {
			b.WriteString(m.renderShortcutHints(shortcutHint{m.kLabel("toggle_candidate") + "/" + m.kLabel("confirm"), "TOGGLE"}, shortcutHint{m.kLabel("select_all_candidates"), "ALL"}, shortcutHint{m.kLabel("select_no_candidates"), "NONE"}, shortcutHint{m.kLabel("import_candidates"), "IMPORT"}))
		}
		if strings.HasPrefix(m.status, "IMPORT SAVE FAILED") || strings.HasPrefix(m.status, "IMPORT ID FAILED") || m.status == "IMPORT: NO GAMES SELECTED" || m.status == "IMPORT DISABLED IN DEMO MODE" || m.status == "IMPORT: NO NEW GAMES TO SAVE" {
			b.WriteByte('\n')
			b.WriteString(warn.Render(trim(displayText(m.status), innerW)))
		}
	}
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).
		Width(max(50, width)).Height(max(16, height)).Padding(1, 2).Render(compactBody(b.String(), innerW, height-4))
}

func (m Model) renderGameImportFooter(width int) string {
	if m.screen == screenGameImportPath {
		if m.virtualSearch {
			return m.renderVirtualSearchFooter()
		}
		if m.importEditing {
			return m.pickHints(
				[]shortcutHint{{m.kLabel("text_accept"), "CONTINUE"}, {m.kLabel("text_clear"), "CLEAR"}, {m.kLabel("text_toggle_hints"), "HINTS"}, {m.kLabel("text_cancel"), "CANCEL"}, {m.kLabel("contextual_help"), "HELP"}},
				[]shortcutHint{{m.directionLabel(true), "CURSOR"}, {m.pLabel("text_apply"), "CONTINUE"}, {m.pLabel("confirm"), "KEYBOARD"}, {m.pLabel("text_toggle_hints"), "HINTS"}, {m.pLabel("back"), "CANCEL"}, {m.helpPadLabel(), "HELP"}},
			)
		}
		action := "EDIT"
		if m.importCustomSelected {
			action = "CONFIGURE"
		}
		return m.pickHints(
			[]shortcutHint{{m.directionLabel(false), "SELECT"}, {m.kLabel("confirm"), action}, {m.kLabel("toggle_hints"), "HINTS"}, {m.kLabel("back"), "BACK"}, {m.kLabel("open_help"), "HELP"}},
			[]shortcutHint{{m.directionLabel(false), "SELECT"}, {m.pLabel("confirm"), action}, {m.pLabel("toggle_hints"), "HINTS"}, {m.pLabel("back"), "BACK"}, {m.helpPadLabel(), "HELP"}},
		)
	}
	if m.importConfirm {
		return m.confirmationHints()
	}
	if m.controllerHints {
		return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "TOGGLE"}, shortcutHint{m.pLabel("select_all_candidates"), "ALL"}, shortcutHint{m.pLabel("select_no_candidates"), "NONE"}, shortcutHint{m.pLabel("import_candidates"), "IMPORT"}, shortcutHint{m.pLabel("back"), "BACK"}, shortcutHint{m.helpPadLabel(), "HELP"})
	}
	return m.renderShortcutHintsFit(width,
		[]shortcutHint{{m.kLabel("toggle_candidate") + "/" + m.kLabel("confirm"), "TOGGLE"}, {m.kLabel("select_all_candidates"), "ALL"}, {m.kLabel("select_no_candidates"), "NONE"}, {strings.ToUpper(m.kRef("import_candidates")), "IMPORT"}, {m.backLabel(), "BACK"}, {m.kLabel("contextual_help"), "HELP"}},
		[]shortcutHint{{m.kLabel("toggle_candidate") + "/" + m.kLabel("confirm"), "TOGGLE"}, {strings.ToUpper(m.kRef("import_candidates")), "IMPORT"}, {m.backLabel(), "BACK"}, {m.kLabel("contextual_help"), "HELP"}},
	)
}

// gameImportKey compares actual launch identities rather than names. Different
// games may legitimately share the same display title.
func gameImportKey(g config.GameConfig) string {
	if uri, ok := steamURI(g.Command); ok && len(g.Args) == 0 && g.WorkingDir == "" {
		return uri
	}
	command, dir := g.Command, g.WorkingDir
	if dir == "" && len(g.Args) == 2 && g.Args[0] == "-applaunch" && steamAppID(g.Args[1]) {
		base := filepath.Base(command)
		if importPathKey(base) == importPathKey("steam") || importPathKey(base) == importPathKey("steam.exe") {
			return steamURIPrefix + g.Args[1]
		}
	}
	if filepath.IsAbs(command) {
		command = importPathKey(command)
	}
	if filepath.IsAbs(dir) {
		dir = importPathKey(dir)
	}
	var key strings.Builder
	appendPart := func(value string) {
		key.WriteString(strconv.Itoa(len(value)))
		key.WriteByte(':')
		key.WriteString(value)
	}
	appendPart(command)
	appendPart(dir)
	for _, arg := range g.Args {
		appendPart(arg)
	}
	return key.String()
}

const maxImportMatches = 10000

func discoverImportCandidates(pattern string, existing []config.GameConfig) ([]importCandidate, int, error) {
	pattern = strings.TrimSpace(pattern)
	if len(pattern) >= 2 && ((pattern[0] == '"' && pattern[len(pattern)-1] == '"') || (pattern[0] == '\'' && pattern[len(pattern)-1] == '\'')) {
		pattern = pattern[1 : len(pattern)-1]
	}
	pattern = config.InputPath(pattern)
	if pattern == "" {
		return nil, 0, fmt.Errorf("enter a path or pattern")
	}
	if rows, skipped, handled, err := platformSteamImport(pattern); handled {
		if err != nil {
			return nil, skipped, err
		}
		return finalizeImportCandidates(rows, existing, false), skipped, nil
	}
	var paths []string
	direct := false
	recursive := strings.HasSuffix(pattern, string(filepath.Separator)+"**") || strings.HasSuffix(pattern, "/**")
	if recursive {
		root := filepath.Clean(strings.TrimSuffix(pattern, "**"))
		if st, err := os.Stat(root); err != nil || !st.IsDir() {
			return nil, 0, fmt.Errorf("recursive import requires a readable directory")
		}
		const maxVisited = 100000
		visited := 0
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			visited++
			if visited > maxVisited {
				return fmt.Errorf("too many files; choose a smaller directory")
			}
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				return nil
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() {
				return nil
			}
			if !importableExecutable(path, info.Mode()) && !recursiveShortcutExtension(path) {
				return nil
			}
			paths = append(paths, path)
			if len(paths) > maxImportMatches {
				return fmt.Errorf("too many matches; choose a smaller directory")
			}
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
	} else if _, statErr := os.Stat(pattern); statErr != nil && strings.ContainsAny(pattern, "*?[") {
		var err error
		paths, err = filepath.Glob(pattern)
		if err != nil {
			return nil, 0, fmt.Errorf("invalid path pattern: %w", err)
		}
	} else {
		st, err := os.Stat(pattern)
		if err != nil {
			return nil, 0, err
		}
		if st.IsDir() {
			entries, err := os.ReadDir(pattern)
			if err != nil {
				return nil, 0, err
			}
			for _, ent := range entries {
				paths = append(paths, filepath.Join(pattern, ent.Name()))
			}
		} else {
			paths = []string{pattern}
			direct = st.Mode().IsRegular()
		}
	}
	if len(paths) > maxImportMatches {
		return nil, 0, fmt.Errorf("too many matches (%d); refine the pattern", len(paths))
	}
	_, gioErr := exec.LookPath("gio")
	missingGio := false
	var candidates []importCandidate
	skipped := 0
	for _, path := range paths {
		abs, err := filepath.Abs(path)
		if err != nil {
			skipped++
			continue
		}
		st, err := os.Stat(abs)
		if err != nil || !st.Mode().IsRegular() {
			skipped++
			continue
		}
		var c importCandidate
		c.path = abs
		if allowDesktopImport() && strings.EqualFold(filepath.Ext(abs), ".desktop") {
			if gioErr != nil {
				missingGio = true
				skipped++
				continue
			}
			name, ok := desktopImportName(abs)
			if !ok {
				skipped++
				continue
			}
			c.kind = "DESKTOP"
			c.game = config.GameConfig{Name: name, Command: "gio", Args: []string{"launch", abs}}
		} else if special, ok := platformImportCandidate(abs); ok {
			c = special
		} else {
			if !importableExecutable(abs, st.Mode()) {
				skipped++
				continue
			}
			c.kind = "EXECUTABLE"
			c.game = config.GameConfig{Name: nativeImportName(abs), Command: abs, WorkingDir: filepath.Dir(abs)}
		}
		c.direct = direct
		candidates = append(candidates, c)
	}
	if missingGio && len(candidates) == 0 {
		return nil, skipped, fmt.Errorf("gio is required to import .desktop shortcuts")
	}
	return finalizeImportCandidates(candidates, existing, recursive), skipped, nil
}

func recursiveShortcutExtension(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".desktop":
		return allowDesktopImport()
	case ".lnk", ".url":
		return !allowDesktopImport()
	}
	return false
}

func finalizeImportCandidates(candidates []importCandidate, existing []config.GameConfig, recursive bool) []importCandidate {
	seen := make(map[string]bool, len(existing)+len(candidates))
	for _, g := range existing {
		seen[gameImportKey(g)] = true
	}
	for i := range candidates {
		c := &candidates[i]
		c.game.Name = strings.TrimSpace(strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f {
				return ' '
			}
			return r
		}, c.game.Name))
		key := gameImportKey(c.game)
		c.duplicate = seen[key]
		c.selected = !c.duplicate && !recursive
		seen[key] = true
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := strings.ToLower(candidates[i].game.Name), strings.ToLower(candidates[j].game.Name)
		if a == b {
			return candidates[i].path < candidates[j].path
		}
		return a < b
	})
	return candidates
}

// This parser reads only metadata; it deliberately does NOT interpret Exec= or
// execute arbitrary contents while scanning. gio owns desktop launch semantics.
func desktopImportName(path string) (string, bool) {
	st, err := os.Stat(path)
	if err != nil || st.Size() > 1024*1024 {
		return "", false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	inEntry := false
	fields := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "[Desktop Entry]" {
			inEntry = true
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inEntry = false
			continue
		}
		if !inEntry || line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if idx := strings.IndexByte(line, '='); idx > 0 {
			fields[strings.TrimSpace(line[:idx])] = strings.TrimSpace(line[idx+1:])
		}
	}
	if fields["Type"] != "Application" || strings.EqualFold(fields["Hidden"], "true") || strings.EqualFold(fields["NoDisplay"], "true") {
		return "", false
	}
	if fields["Exec"] == "" && !strings.EqualFold(fields["DBusActivatable"], "true") {
		return "", false
	}
	name := fields["Name"]
	if name == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	return name, true
}

// Exclude Windows-specific shortcuts/executables and shared libraries from
// automatic discovery. CUSTOM GAME still permits Wine/Proton wrappers.
func nativeImportFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".lnk", ".url", ".bat", ".cmd", ".msi", ".dll", ".so":
		return false
	default:
		return true
	}
}

// Repeated generic launch script names should become distinguishable titles:
// ~/Games/Celeste/start.sh -> Celeste, not 200 entries named "start".
func nativeImportName(path string) string {
	file := filepath.Base(path)
	name := strings.TrimSuffix(file, filepath.Ext(file))
	switch strings.ToLower(name) {
	case "start", "run", "launch", "play", "game", "start-game", "run-game":
		if folder := filepath.Base(filepath.Dir(path)); folder != "." && folder != string(filepath.Separator) {
			return folder
		}
	}
	return name
}

// gio launch is a desktop activation request, not a reliable game-lifetime
// process. The caller must not steal focus back immediately when it returns.
func isDesktopGameLaunch(command string, args []string) bool {
	return filepath.Base(command) == "gio" && len(args) >= 2 && args[0] == "launch" && strings.EqualFold(filepath.Ext(args[1]), ".desktop")
}
