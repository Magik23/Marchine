package ui

import (
	"strings"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"

	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
)

var gamepadSuspended atomic.Bool

func SetGamepadSuspended(suspended bool) {
	gamepadSuspended.Store(suspended)
}

func GamepadSuspended() bool {
	return gamepadSuspended.Load()
}

type fullscreenFinishedMsg struct{ Err error }

type GamepadMsg struct {
	Action gamepad.Action
	Native bool
}

func (m Model) updateGamepad(action gamepad.Action) (tea.Model, tea.Cmd) {
	if action == gamepad.ActionToggleFullscreen {
		if !privateAppearance() || m.launching || GamepadSuspended() {
			return m, nil
		}
		return m, func() tea.Msg {
			if GamepadSuspended() {
				return fullscreenFinishedMsg{}
			}
			return fullscreenFinishedMsg{Err: nativeToggleFullscreen()}
		}
	}
	if m.exitPending {
		switch action {
		case gamepad.ActionUp, gamepad.ActionLeft:
			return m.updateExit(specialKey(tea.KeyLeft))
		case gamepad.ActionDown, gamepad.ActionRight:
			return m.updateExit(specialKey(tea.KeyRight))
		case gamepad.ActionConfirm:
			return m.updateExit(specialKey(tea.KeyEnter))
		case gamepad.ActionBack:
			return m.updateExit(specialKey(tea.KeyEscape))
		case gamepad.ActionFontIncrease, gamepad.ActionFontDecrease:
			return m, footFontZoomCmd(action == gamepad.ActionFontIncrease)
		default:
			return m, nil
		}
	}
	if action == gamepad.ActionQuit {
		return m.requestExit()
	}

	// Do not allow controller navigation to change the item behind a
	// pending keyboard-confirmed removal. B may cancel; only keyboard Y
	// may commit it, as in the other destructive confirmation screens.
	if m.screen == screenLibrary && m.source == library.SourcePlaylists && m.playlistRemovePending &&
		action != gamepad.ActionFontIncrease && action != gamepad.ActionFontDecrease {
		if action == gamepad.ActionBack {
			return m.Update(specialKey(tea.KeyEscape))
		}
		return m, nil
	}

	if action == gamepad.ActionRotateDisplay {
		return m.requestRotation()
	}

	// Zoom must remain available even when the terminal is too small to
	// render the launcher. Foot processes the injected key combination.
	if action == gamepad.ActionFontIncrease || action == gamepad.ActionFontDecrease {
		return m, footFontZoomCmd(action == gamepad.ActionFontIncrease)
	}

	if m.width > 0 && m.height > 0 && terminalTooSmall(m.width, m.height) {
		return m, nil
	}

	// Search and theme-selection own local input before generic actions
	// (including save-to-playlist and letter navigation).
	if m.virtualSearch {
		return m.updateVirtualSearch(action)
	}
	if action == gamepad.ActionSearch {
		m.openVirtualSearch()
		return m, nil
	}
	if m.searchMode || m.infoSearching {
		return m.updateControllerPhysicalSearch(action)
	}
	if action == gamepad.ActionInfo && (m.canOpenContextualHelp() || m.contextualHelpActive()) {
		return m.Update(specialKey(tea.KeyF1))
	}
	// Use the same section routing as keyboard shortcuts, before local
	// Appearance navigation. Contextual form actions remain below.
	if m.canThemeShortcut() {
		switch action {
		case gamepad.ActionInfo:
			return m.Update(specialKey(tea.KeyF1))
		case gamepad.ActionMenu:
			return m.Update(specialKey(tea.KeyF9))
		case gamepad.ActionThemeSelector:
			return m.Update(specialKey(tea.KeyF3))
		}
	}
	if m.screen == screenAppearance {
		switch action {
		case gamepad.ActionUp:
			return m.updateAppearance(specialKey(tea.KeyUp))
		case gamepad.ActionDown:
			return m.updateAppearance(specialKey(tea.KeyDown))
		case gamepad.ActionLeft:
			return m.updateAppearance(specialKey(tea.KeyLeft))
		case gamepad.ActionRight:
			return m.updateAppearance(specialKey(tea.KeyRight))
		case gamepad.ActionView:
			return m.updateAppearance(specialKey(tea.KeyTab))
		case gamepad.ActionConfirm:
			return m.updateAppearance(specialKey(tea.KeyEnter))
		case gamepad.ActionBack:
			m.closeOverlay()
		}
		return m, nil
	}
	if action == gamepad.ActionThemeSelector {
		return m, nil
	}

	if action == gamepad.ActionSaveToPlaylist {
		m.openPlaylistSave()
		return m, nil
	}

	if m.screen == screenInfo {
		switch action {
		case gamepad.ActionLeft, gamepad.ActionPreviousLetter:
			return m.updateInfo(specialKey(tea.KeyLeft))
		case gamepad.ActionRight, gamepad.ActionNextLetter:
			return m.updateInfo(specialKey(tea.KeyRight))
		}
	}
	// The joystick's horizontal axis and LT/RT share the letter index.
	if action == gamepad.ActionLeft {
		action = gamepad.ActionPreviousLetter
	} else if action == gamepad.ActionRight {
		action = gamepad.ActionNextLetter
	}

	if action == gamepad.ActionPreviousLetter {
		if m.screen == screenLibrary && !m.searchMode {
			m.cycleJumpLetter(-1)
		}
		return m, nil
	}

	if action == gamepad.ActionNextLetter {
		if m.screen == screenLibrary && !m.searchMode {
			m.cycleJumpLetter(1)
		}
		return m, nil
	}

	if m.letterJump != "" {
		switch action {
		case gamepad.ActionConfirm:
			m.confirmJumpLetter()
			return m, nil

		case gamepad.ActionBack:
			m.cancelJumpLetter()
			return m, nil

		default:
			m.letterJump = ""
		}
	}

	// Controller library navigation wraps at the ends.
	if m.screen == screenPlaylists || m.screen == screenPlaylistSave {
		switch action {
		case gamepad.ActionUp:
			return m.Update(specialKey(tea.KeyUp))
		case gamepad.ActionDown:
			return m.Update(specialKey(tea.KeyDown))
		}
	}
	if m.screen == screenLibrary && !m.searchMode {
		switch action {
		case gamepad.ActionUp:
			m.moveGamepadCursor(-1)
			return m, nil
		case gamepad.ActionDown:
			m.moveGamepadCursor(1)
			return m, nil
		}
	}

	key, ok := m.gamepadKey(action)
	if !ok {
		return m, nil
	}

	return m.Update(key)
}

func (m *Model) moveGamepadCursor(delta int) {
	n := len(m.filtered())

	if n == 0 {
		m.cursor = 0
		return
	}

	m.cursor = (m.cursor + delta) % n

	if m.cursor < 0 {
		m.cursor += n
	}
}

func (m Model) gamepadKey(action gamepad.Action) (tea.KeyPressMsg, bool) {
	if m.screen == screenGameImportPath && action == gamepad.ActionMenu {
		return tea.KeyPressMsg(tea.Key{Code: 'n', Mod: tea.ModCtrl}), true
	}
	if (m.screen == screenSetup && m.setupEditing) ||
		(m.screen == screenGameEditor && m.gameEditing) ||
		(m.screen == screenGameImportPath) ||
		(m.screen == screenPlaylistName) {
		switch action {
		case gamepad.ActionConfirm:
			return specialKey(tea.KeyEnter), true
		case gamepad.ActionBack:
			return specialKey(tea.KeyEscape), true
		default:
			return tea.KeyPressMsg{}, false
		}
	}

	// In import preview, A toggles a row; Menu opens the final import
	// confirmation. View/other library controls remain unchanged.
	if m.screen == screenGameImportPreview && action == gamepad.ActionMenu {
		return textKey("i"), true
	}
	// Menu requests Remove All. Only keyboard Y accepts the final
	// confirmation; controller Confirm maps to Enter, which is ignored.
	if m.screen == screenGamePicker && m.gamePickerAction == setupFieldRemoveGame && action == gamepad.ActionMenu {
		return textKey("a"), true
	}

	switch action {
	case gamepad.ActionUp:
		return specialKey(tea.KeyUp), true

	case gamepad.ActionDown:
		return specialKey(tea.KeyDown), true

	case gamepad.ActionConfirm:
		return specialKey(tea.KeyEnter), true

	case gamepad.ActionBack:
		return specialKey(tea.KeyEscape), true

	case gamepad.ActionSearch:
		return tea.KeyPressMsg{}, false

	case gamepad.ActionCategories:
		if m.screen == screenLibrary || m.screen == screenCategories {
			return textKey("c"), true
		}

	case gamepad.ActionInfo:
		return textKey("i"), true

	case gamepad.ActionView:
		if m.screen == screenLibrary || m.screen == screenPlaylists {
			return specialKey(tea.KeyTab), true
		}

	case gamepad.ActionMenu:
		return textKey("o"), true

	case gamepad.ActionHideNonArcade:
		return textKey("h"), true

	case gamepad.ActionTheme:
		return textKey("t"), true
	}

	return tea.KeyPressMsg{}, false
}

func (m *Model) cycleJumpLetter(delta int) {
	letters := m.availableJumpLetters()

	if len(letters) == 0 {
		m.letterJump = ""
		m.status = "NO LETTERS AVAILABLE"
		return
	}

	if m.letterJump == "" {
		m.letterJumpOrigin = m.cursor
	}

	current := m.letterJump

	if current == "" {
		if game, ok := m.selected(); ok {
			current = gameInitial(game.Name)
		}
	}

	index := -1

	for i, letter := range letters {
		if letter == current {
			index = i
			break
		}
	}

	if index < 0 {
		if delta > 0 {
			index = 0
		} else {
			index = len(letters) - 1
		}
	} else {
		index = (index + delta + len(letters)) % len(letters)
	}

	m.letterJump = letters[index]

	for i, game := range m.filtered() {
		if gameInitial(game.Name) == m.letterJump {
			m.cursor = i
			break
		}
	}

	m.status = "JUMP TO · " + m.letterJump
}

func (m *Model) confirmJumpLetter() {
	target := m.letterJump

	if target == "" {
		return
	}

	m.letterJump = ""
	m.status = "JUMPED TO · " + target
}

func (m *Model) cancelJumpLetter() {
	m.cursor = m.letterJumpOrigin
	m.normalizeCursor()
	m.letterJump = ""
	m.status = "READY"
}

func (m Model) availableJumpLetters() []string {
	var present [26]bool
	hasOther := false

	for _, game := range m.filtered() {
		initial := gameInitial(game.Name)

		if initial == "#" {
			hasOther = true
			continue
		}

		if len(initial) != 1 {
			continue
		}

		index := int(initial[0] - 'A')

		if index >= 0 && index < 26 {
			present[index] = true
		}
	}

	letters := make([]string, 0, 27)

	if hasOther {
		letters = append(letters, "#")
	}

	for i, exists := range present {
		if exists {
			letters = append(letters, string(rune('A'+i)))
		}
	}

	return letters
}

func gameInitial(name string) string {
	name = strings.TrimSpace(name)

	if name == "" {
		return ""
	}

	r, _ := utf8.DecodeRuneInString(name)
	upper := unicode.ToUpper(r)

	if upper >= 'A' && upper <= 'Z' {
		return string(upper)
	}

	return "#"
}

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

func (m Model) requestRotation() (tea.Model, tea.Cmd) {
	if m.rotating || m.launching || m.exitPending || GamepadSuspended() {
		return m, nil
	}
	m.rotating = true
	m.status = "ROTATING DISPLAY…"
	return m, rotateDisplayCmd()
}
