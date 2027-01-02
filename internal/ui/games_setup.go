package ui

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
)

const (
	gameFieldName = iota
	gameFieldCommand
	gameFieldArgs
	gameFieldWorkingDir
	gameFieldCategories
	gameFieldCount
)

type configuredGame struct {
	index int
	name  string
}

// The editor uses TOML indexes to select entries; persistent game identity is GameConfig.ID.
func (m Model) configuredGames() []configuredGame {
	rows := make([]configuredGame, 0, len(m.cfg.Games))
	for i, game := range m.cfg.Games {
		name := strings.TrimSpace(game.Name)
		if name == "" {
			name = fmt.Sprintf("UNNAMED GAME #%d", i+1)
		}
		rows = append(rows, configuredGame{index: i, name: name})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		return strings.ToLower(rows[i].name) < strings.ToLower(rows[j].name)
	})
	return rows
}

// Reuse this both at startup and after editing config.toml. Invalid manual
// entries remain editable in Setup, but never become broken launch targets.
func (m *Model) reloadGames() {
	m.gameMetadataGeneration++
	m.resetGamesRefresh()
	m.games = nil
	for _, game := range m.cfg.Games {
		if strings.TrimSpace(game.Name) == "" || strings.TrimSpace(game.Command) == "" {
			continue
		}
		category, _ := storedPCCategory(game.Categories)
		m.games = append(m.games, library.Game{
			Category:   category,
			ID:         "game:" + game.ID,
			Name:       game.Name,
			Source:     library.SourceGames,
			Command:    game.Command,
			Args:       append([]string(nil), game.Args...),
			WorkingDir: game.WorkingDir,
		})
	}
	sort.SliceStable(m.games, func(i, j int) bool {
		return strings.ToLower(m.games[i].Name) < strings.ToLower(m.games[j].Name)
	})
	m.gameMetadataLoading = !m.demo && len(m.games) > 0
	m.normalizeCursor()
}

func (m *Model) openGamePicker(action int) {
	if len(m.cfg.Games) == 0 {
		m.setStatus("NO GAMES CONFIGURED · ADD A GAME FIRST")
		return
	}
	m.gamePickerAction = action
	m.gamePickerCursor = 0
	m.gameDeletePending = false
	m.gameDeleteAllPending = false
	m.screen = screenGamePicker
	m.setStatus("")
}

func (m *Model) openGameEditor(index int) {
	m.gameAddFromImport = index < 0 && m.screen == screenGameImportPath
	if m.gameAddFromImport {
		m.importEditCursor = m.editCursor
	}
	m.gameImportOrigin = nil
	m.gameIndex = index
	m.gameDraft = config.GameConfig{}
	if index >= 0 {
		if index >= len(m.cfg.Games) {
			m.setStatus("GAME NO LONGER AVAILABLE")
			return
		}
		m.gameDraft = m.cfg.Games[index]
		if category, valid := storedPCCategory(m.gameDraft.Categories); valid {
			m.gameDraft.Categories = category
		}
		m.gameDraft.Args = append([]string(nil), m.gameDraft.Args...)
	}
	m.gameField = gameFieldName
	m.gameEditing = false
	m.virtualSearch = false
	m.gameBuffer = ""
	m.screen = screenGameEditor
	m.setStatus("READY")
}

func (m Model) updateGamePicker(input keyInput) (tea.Model, tea.Cmd) {
	var msg routedKey
	if m.gameDeletePending {
		msg = m.routeKey(input, bindConfirm)
	} else {
		msg = m.routeKey(input, bindGamePicker)
	}
	rows := m.configuredGames()
	if len(rows) == 0 {
		m.screen = screenSetup
		m.setStatus("NO GAMES CONFIGURED")
		return m, nil
	}
	if m.gamePickerCursor >= len(rows) {
		m.gamePickerCursor = len(rows) - 1
	}
	key := msg.id
	if m.gameDeletePending {
		switch key {
		case "confirm_yes":
			if m.gameDeleteAllPending {
				cmd := m.removeAllConfiguredGames()
				return m, cmd
			} else {
				cmd := m.removeConfiguredGame(rows[m.gamePickerCursor].index)
				return m, cmd
			}
		case "confirm_no":
			m.gameDeletePending = false
			m.gameDeleteAllPending = false
		}
		return m, nil
	}

	switch key {
	case "quit":
		return m.requestExit()
	case "back":
		m.screen = screenSetup
		m.setStatus("READY")
	case "navigate_up", "previous_field":
		m.gamePickerCursor = (m.gamePickerCursor - 1 + len(rows)) % len(rows)
	case "navigate_down", "next_field":
		m.gamePickerCursor = (m.gamePickerCursor + 1) % len(rows)
	case "first":
		m.gamePickerCursor = 0
	case "last":
		m.gamePickerCursor = len(rows) - 1
	case "confirm":
		if m.gamePickerAction == setupFieldEditGame {
			m.openGameEditor(rows[m.gamePickerCursor].index)
		} else {
			m.gameDeletePending = true
			m.confirmYes = false
			m.gameDeleteAllPending = false
			m.setStatus("")
		}
	case "remove_all_games":
		if m.gamePickerAction == setupFieldRemoveGame {
			m.gameDeletePending = true
			m.confirmYes = false
			m.gameDeleteAllPending = true
			m.setStatus("")
		}
	}
	return m, nil
}

func (m Model) gameFieldValue(field int) string {
	switch field {
	case gameFieldName:
		return m.gameDraft.Name
	case gameFieldCommand:
		return m.gameDraft.Command
	case gameFieldArgs:
		return formatGameArguments(m.gameDraft.Args)
	case gameFieldWorkingDir:
		return m.gameDraft.WorkingDir
	case gameFieldCategories:
		return m.gameDraft.Categories
	}
	return ""
}

func (m Model) updateGameEditor(input keyInput) (tea.Model, tea.Cmd) {
	var msg routedKey
	if m.gameEditing {
		msg = m.routeKey(input, bindGameText)
	} else {
		msg = m.routeKey(input, bindGameEditor)
	}
	key := msg.id
	if m.gameEditing {
		switch key {
		case "text_cancel":
			m.gameEditing = false
			m.virtualSearch = false
			m.gameBuffer = ""
		case "text_accept", "save_configuration":
			value := strings.TrimSpace(m.gameBuffer)
			switch m.gameField {
			case gameFieldName:
				m.gameDraft.Name = value
			case gameFieldCommand:
				if value != m.gameDraft.Command {
					m.gameDraft.Command = config.InputPath(value)
				}
			case gameFieldArgs:
				args, err := parseGameArguments(value)
				if err != nil {
					m.setStatus("GAME ARGUMENTS: " + err.Error())
					return m, nil
				}
				m.gameDraft.Args = args
			case gameFieldCategories:
				category, valid := parsePCCategory(value)
				if !valid {
					m.setStatus("GAME CATEGORY: ENTER ONE VALID CATEGORY")
					return m, nil
				}
				m.gameDraft.Categories = category
			case gameFieldWorkingDir:
				if value != m.gameDraft.WorkingDir {
					m.gameDraft.WorkingDir = config.InputPath(value)
				}
			}
			m.gameEditing = false
			m.virtualSearch = false
			m.gameBuffer = ""
			if key == "save_configuration" {
				// Save the just-edited value too, without requiring Enter first.
				cmd := m.saveConfiguredGame()
				return m, cmd
			} else {
				m.gameField = (m.gameField + 1) % gameFieldCount
				m.setStatus("FIELD UPDATED · " + m.kLabel("save_configuration") + " TO SAVE GAME")
				if m.controllerHints {
					m.setStatus("FIELD UPDATED · " + m.pLabel("save_configuration") + " TO SAVE GAME")
				}
			}
		default:
			m.editText(&m.gameBuffer, msg, 0)
		}
		return m, nil
	}

	switch key {
	case "quit":
		return m.requestExit()
	case "back":
		if m.gameIndex >= 0 {
			m.screen = screenGamePicker
		} else if m.gameAddFromImport {
			m.screen = screenGameImportPath
			m.editCursor = m.importEditCursor
			m.gameAddFromImport = false
			m.gameImportOrigin = nil
			m.setStatus("ADD GAMES")
			return m, nil
		} else {
			m.screen = screenSetup
		}
		m.setStatus("GAME EDIT CANCELLED")
	case "navigate_up", "previous_field":
		m.gameField = (m.gameField - 1 + gameFieldCount) % gameFieldCount
	case "navigate_down", "next_field":
		m.gameField = (m.gameField + 1) % gameFieldCount
	case "confirm":
		m.gameEditing = true
		m.editCursor = 0
		m.gameBuffer = m.gameFieldValue(m.gameField)
	case "save_configuration":
		cmd := m.saveConfiguredGame()
		return m, cmd
	}
	return m, nil
}

// Copy mutable data for a transactional edit.
func (m Model) gameConfigForSave() config.Config {
	return m.cfg.Clone()
}

func (m *Model) saveConfiguredGame() tea.Cmd {
	if m.demo {
		m.setStatus("GAME SAVE DISABLED IN DEMO MODE")
		return nil
	}
	if strings.TrimSpace(m.gameDraft.Name) == "" {
		m.setStatus("GAME NAME IS REQUIRED")
		return nil
	}
	if strings.TrimSpace(m.gameDraft.Command) == "" {
		m.setStatus("GAME EXECUTABLE IS REQUIRED")
		return nil
	}

	if _, valid := parsePCCategory(m.gameDraft.Categories); !valid {
		m.setStatus("GAME CATEGORY: ENTER ONE VALID CATEGORY")
		return nil
	}
	next := m.gameConfigForSave()
	draft := m.gameDraft
	draft.Args = slices.Clone(draft.Args)
	isAdd := m.gameIndex < 0
	if isAdd {
		if m.gameImportOrigin != nil && !importCandidateAvailable(*m.gameImportOrigin) {
			m.setStatus("GAME IMPORT TARGET NO LONGER AVAILABLE")
			return nil
		}
		next.Games = append(next.Games, draft)
	} else {
		if m.gameIndex >= len(next.Games) {
			m.setStatus("GAME NO LONGER AVAILABLE")
			return nil
		}
		old := next.Games[m.gameIndex]
		if old.Command != draft.Command || old.WorkingDir != draft.WorkingDir || !slices.Equal(old.Args, draft.Args) {
			if draft.MetadataRef != "none" {
				draft.MetadataRef = ""
			}
		}
		next.Games[m.gameIndex] = draft
	}
	next.Normalize()
	if isAdd && m.gameImportOrigin != nil {
		// Direct-file discovery uses the same launch-identity policy as
		// batch import, but editing arguments can create a distinct game.
		key := gameImportKey(next.Games[len(next.Games)-1])
		for _, existing := range next.Games[:len(next.Games)-1] {
			if gameImportKey(existing) == key {
				m.setStatus("GAME ALREADY ADDED · CHANGE LAUNCH DETAILS OR CANCEL")
				return nil
			}
		}
	}
	if err := next.EnsureGameIDs(); err != nil {
		m.setStatus("GAME ID FAILED: " + err.Error())
		return nil
	}
	if err := config.SaveChecked(m.configPath, &next); err != nil {
		m.setStatus("GAME SAVE FAILED: " + err.Error())
		return nil
	}
	m.cfg = next
	m.reloadGames()
	m.screen = screenSetup
	if isAdd {
		m.gameAddFromImport = false
		m.gameImportOrigin = nil
		m.setupField = setupFieldAddGame
		m.setStatus("GAME ADDED · " + m.gameDraft.Name)
		return tea.Batch(m.showTemporaryNotice("GAME ADDED"), m.gameMetadataCmd())
	} else {
		m.setupField = setupFieldEditGame
		m.setStatus("GAME UPDATED · " + m.gameDraft.Name)
		return tea.Batch(m.showTemporaryNotice("GAME UPDATED"), m.gameMetadataCmd())
	}
}

func (m *Model) removeConfiguredGame(index int) tea.Cmd {
	if m.demo {
		m.setStatus("GAME REMOVE DISABLED IN DEMO MODE")
		m.gameDeletePending = false
		m.gameDeleteAllPending = false
		return nil
	}
	if index < 0 || index >= len(m.cfg.Games) {
		m.setStatus("GAME NO LONGER AVAILABLE")
		return nil
	}
	name := m.cfg.Games[index].Name
	next := m.cfg
	next.Games = append([]config.GameConfig(nil), m.cfg.Games[:index]...)
	next.Games = append(next.Games, m.cfg.Games[index+1:]...)
	if err := config.SaveChecked(m.configPath, &next); err != nil {
		m.setStatus("GAME REMOVE FAILED: " + err.Error())
		m.gameDeletePending = false
		m.gameDeleteAllPending = false
		return nil
	}
	m.cfg = next
	m.reloadGames()
	m.screen = screenSetup
	m.setupField = setupFieldRemoveGame
	m.gameDeletePending = false
	m.gameDeleteAllPending = false
	m.setStatus("GAME REMOVED · " + name)
	return tea.Batch(m.showTemporaryNotice("GAME REMOVED"), m.gameMetadataCmd())
}

// Remove all configured GAMES entries in one atomic config save.
// ARCADE metadata, ROMs, executables and desktop shortcut files are untouched.
func (m *Model) removeAllConfiguredGames() tea.Cmd {
	m.gameDeletePending = false
	m.gameDeleteAllPending = false
	if m.demo {
		m.setStatus("GAME REMOVE DISABLED IN DEMO MODE")
		return nil
	}
	count := len(m.cfg.Games)
	if count == 0 {
		m.setStatus("NO GAMES CONFIGURED")
		return nil
	}
	next := m.cfg
	next.Games = nil
	if err := config.SaveChecked(m.configPath, &next); err != nil {
		m.setStatus("GAME REMOVE FAILED: " + err.Error())
		return nil
	}
	m.cfg = next
	m.reloadGames()
	m.screen = screenSetup
	m.setupField = setupFieldRemoveGame
	m.setStatus(fmt.Sprintf("GAME LIBRARY CLEARED · %d ENTRIES REMOVED", count))
	return tea.Batch(m.showTemporaryNotice("GAMES CLEARED"), m.gameMetadataCmd())
}

// Single-command-line arguments with quotes; do not invoke a shell.
// This keeps quoted paths intact (including when they contain spaces).
func parsePortableGameArguments(raw string) ([]string, error) {
	var result []string
	var current strings.Builder
	var quote rune
	escaped := false
	started := false
	flush := func() {
		if started {
			result = append(result, current.String())
			current.Reset()
			started = false
		}
	}
	for _, r := range raw {
		if escaped {
			current.WriteRune(r)
			escaped = false
			started = true
			continue
		}
		if quote == '\'' {
			if r == '\'' {
				quote = 0
			} else {
				current.WriteRune(r)
			}
			continue
		}
		if r == '\\' {
			escaped = true
			started = true
			continue
		}
		if quote == '"' {
			if r == '"' {
				quote = 0
			} else {
				current.WriteRune(r)
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			started = true
			continue
		}
		if unicode.IsSpace(r) {
			flush()
			continue
		}
		started = true
		current.WriteRune(r)
	}
	if quote != 0 || escaped {
		return nil, fmt.Errorf("unclosed quote or trailing backslash")
	}
	flush()
	return result, nil
}

func formatPortableGameArguments(args []string) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "" || strings.ContainsAny(arg, " \t\n\r\"'\\") {
			parts = append(parts, strconv.Quote(arg))
		} else {
			parts = append(parts, arg)
		}
	}
	return strings.Join(parts, " ")
}

func (m Model) renderGamePicker(width, height int) string {
	t := m.theme
	accent := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	text := lipgloss.NewStyle().Foreground(t.Text)
	warn := lipgloss.NewStyle().Foreground(t.Warning)
	innerW := max(46, width-8)
	rows := m.configuredGames()
	title := "EDIT GAME"
	if m.gamePickerAction == setupFieldRemoveGame {
		title = "REMOVE GAME"
	}
	var b strings.Builder
	b.WriteString(accent.Render(title))
	b.WriteString(muted.Render(fmt.Sprintf("  // %d CONFIGURED", len(rows))))
	b.WriteString("\n\n")
	rowsVisible := max(1, height-10)
	cursor := min(m.gamePickerCursor, max(0, len(rows)-1))
	start := max(0, cursor-rowsVisible+1)
	if start > 0 && cursor < start+rowsVisible/2 {
		start = max(0, cursor-rowsVisible/2)
	}
	end := min(len(rows), start+rowsVisible)
	for i := start; i < end; i++ {
		line := trim(displayText(rows[i].name), innerW-2)
		if i == cursor {
			b.WriteString(compactSelection(t, "> "+line))
		} else {
			b.WriteString(text.Render("  " + pad(line, innerW-2)))
		}
		b.WriteByte('\n')
	}
	if strings.HasPrefix(m.status, "GAME REMOVE FAILED") {
		b.WriteString(warn.Render(trim(displayText(m.status), innerW)))
	}
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).
		Width(max(50, width)).Height(max(16, height)).Padding(1, 2).Render(b.String())
}

func (m Model) renderGameEditor(width, height int) string {
	t := m.theme
	accent := lipgloss.NewStyle().Foreground(t.Accent).Bold(true)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	text := lipgloss.NewStyle().Foreground(t.Text)
	selected := lipgloss.NewStyle().Foreground(t.SelectText).Background(t.Selection).Bold(true)
	warn := lipgloss.NewStyle().Foreground(t.Warning)
	innerW := max(46, width-8)
	title := "ADD GAME"
	if m.gameIndex >= 0 {
		title = "EDIT GAME"
	}
	var b strings.Builder
	b.WriteString(accent.Render(title))
	if m.virtualSearch && (strings.HasPrefix(m.status, "GAME ARGUMENTS:") || strings.HasPrefix(m.status, "GAME CATEGORY:")) {
		b.WriteString("\n" + warn.Render(trim(displayText(m.status), innerW)) + "\n")
	} else {
		b.WriteString("\n\n")
	}
	fields := []struct{ label, hint string }{
		{"NAME", "Game display name"},
		{"EXECUTABLE", executableHint()},
		{"ARGUMENTS", "Optional; quote paths containing spaces"},
		{"WORKING DIRECTORY", "Optional game directory"},
		{"CATEGORY", "Automatic; one category override"},
	}
	for i, field := range fields {
		b.WriteString(muted.Render(field.label))
		b.WriteByte('\n')
		value := m.gameFieldValue(i)
		isHint := value == ""
		if isHint {
			value = field.hint
		}
		if m.gameEditing && m.gameField == i {
			value = m.renderEditValue(m.gameBuffer, innerW-2)
			isHint = false
		}
		line := trim(displayText(value), innerW-2)
		if i == m.gameField {
			if m.gameEditing {
				b.WriteString(selected.Render("> " + pad(line, innerW-2)))
			} else {
				b.WriteString(compactSelection(t, "> "+line))
			}
		} else if isHint {
			b.WriteString(muted.Render("  " + pad(line, innerW-2)))
		} else {
			b.WriteString(text.Render("  " + pad(line, innerW-2)))
		}
		if m.virtualSearch {
			b.WriteByte('\n')
		} else {
			b.WriteString("\n\n")
		}
	}
	if m.gameEditing && !m.virtualSearch && !m.controllerHints {
		b.WriteString(m.renderShortcutHints(shortcutHint{displayKey(strings.ToLower(m.acceptLabel())), "applies"}, shortcutHint{m.kLabel("save_configuration"), "saves"}, shortcutHint{"Ctrl+Shift+V", "pastes"}, shortcutHint{displayKey(strings.ToLower(m.backLabel())), "cancels"}))
	}
	if !m.virtualSearch && strings.HasPrefix(m.status, "GAME ") {
		b.WriteByte('\n')
		b.WriteString(warn.Render(trim(displayText(m.status), innerW)))
	}
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(t.Border).
		Width(max(50, width)).Height(max(16, height)).Padding(1, 2).Render(compactBody(b.String(), innerW, height-4))
}

func (m Model) renderGamePickerFooter(width int) string {
	if m.gameDeletePending {
		return m.confirmationHints()
	}
	if m.controllerHints {
		if m.gamePickerAction == setupFieldRemoveGame {
			return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "REMOVE"}, shortcutHint{m.pLabel("remove_all_games"), "REMOVE ALL"}, shortcutHint{m.pLabel("back"), "BACK"}, shortcutHint{m.helpPadLabel(), "HELP"})
		}
		return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "EDIT"}, shortcutHint{m.pLabel("back"), "BACK"}, shortcutHint{m.helpPadLabel(), "HELP"})
	}
	if m.gamePickerAction == setupFieldRemoveGame {
		return m.renderShortcutHintsFit(width,
			[]shortcutHint{{m.acceptLabel(), "REMOVE"}, {m.kLabel("remove_all_games"), "REMOVE ALL"}, {m.backLabel(), "BACK"}, {m.kLabel("open_help"), "HELP"}},
		)
	}
	return m.renderShortcutHints(shortcutHint{m.acceptLabel(), "EDIT"}, shortcutHint{m.backLabel(), "BACK"}, shortcutHint{m.kLabel("open_help"), "HELP"})
}

func (m Model) renderGameEditorFooter(width int) string {
	if m.gameEditing && m.virtualSearch {
		return m.renderVirtualSearchFooter()
	}
	if m.controllerHints {
		if m.gameEditing {
			return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "KEYBOARD"}, shortcutHint{m.pLabel("text_toggle_hints"), "HINTS"}, shortcutHint{m.pLabel("text_apply"), "APPLY"}, shortcutHint{m.pLabel("back"), "CANCEL"}, shortcutHint{m.helpPadLabel(), "HELP"})
		}
		return m.renderShortcutHints(shortcutHint{m.pLabel("confirm"), "EDIT"}, shortcutHint{m.pLabel("save_configuration"), "SAVE GAME"}, shortcutHint{m.pLabel("back"), "CANCEL"}, shortcutHint{m.helpPadLabel(), "HELP"})
	}
	if m.gameEditing {
		return m.renderShortcutHintsFit(width,
			[]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.kLabel("save_configuration"), "SAVE"}, {"CTRL+SHIFT+V", "PASTE"}, {m.backLabel(), "CANCEL"}, {m.kLabel("text_toggle_hints"), "HINTS"}, {m.kLabel("contextual_help"), "HELP"}},
			[]shortcutHint{{m.acceptLabel(), "APPLY"}, {m.kLabel("save_configuration"), "SAVE"}, {m.backLabel(), "CANCEL"}, {m.kLabel("text_toggle_hints"), "HINTS"}, {m.kLabel("contextual_help"), "HELP"}},
		)
	}
	return m.renderShortcutHintsFit(width,
		[]shortcutHint{{m.acceptLabel(), "EDIT"}, {m.kLabel("save_configuration"), "SAVE GAME"}, {m.backLabel(), "CANCEL"}, {m.kLabel("open_help"), "HELP"}},
	)
}
