package ui

import (
	"runtime"
	"strings"
	"sync/atomic"
	"time"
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
	repeat := action == gamepad.ActionRepeatUp || action == gamepad.ActionRepeatDown
	if m.screen != screenLibrary || m.searchMode || m.confirmationPending() || m.launching || m.rotating || (action != gamepad.ActionUp && action != gamepad.ActionDown && !repeat) {
		m.libraryScroll = scrollHold{}
	}
	// A direction held while a confirmation opens must not select YES.
	// Translate native directional repeats only outside confirmations.
	// Physical XInput controls retain their contextual meaning in editors.
	switch action {
	case gamepad.ActionFaceY:
		if (m.screen == screenLibrary || m.screen == screenInfo) && !m.virtualSearch {
			action = gamepad.ActionSearch
		} else {
			action = gamepad.ActionCategories
		}
	case gamepad.ActionRightTrigger:
		if m.activeText() != nil || m.virtualSearch {
			action = gamepad.ActionNextLetter
		} else if m.screen == screenLibrary || m.screen == screenCategories {
			action = gamepad.ActionCategories
		} else {
			return m, nil
		}
	}
	switch action {
	case gamepad.ActionRepeatLeft, gamepad.ActionRepeatRight, gamepad.ActionRepeatUp, gamepad.ActionRepeatDown:
		if m.confirmationPending() {
			return m, nil
		}
		switch action {
		case gamepad.ActionRepeatLeft:
			action = gamepad.ActionLeft
		case gamepad.ActionRepeatRight:
			action = gamepad.ActionRight
		case gamepad.ActionRepeatUp:
			action = gamepad.ActionUp
		case gamepad.ActionRepeatDown:
			action = gamepad.ActionDown
		}
	}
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
			return m.updateExit(actionKey("exit_no"))
		case gamepad.ActionDown, gamepad.ActionRight:
			return m.updateExit(actionKey("exit_yes"))
		case gamepad.ActionConfirm:
			return m.updateExit(actionKey("exit_accept"))
		case gamepad.ActionBack:
			return m.updateExit(actionKey("confirm_no"))
		case gamepad.ActionFontIncrease, gamepad.ActionFontDecrease:
			return m, footFontZoomCmd(action == gamepad.ActionFontIncrease)
		default:
			return m, nil
		}
	}
	if m.launching || m.rotating {
		return m, nil
	}
	if action == gamepad.ActionQuit && !m.confirmationPending() {
		return m.requestExit()
	}

	// All destructive prompts share a deliberate selection gate. A held or
	// repeated Confirm never commits a freshly opened NO-default prompt.
	if m.confirmationPending() && action != gamepad.ActionFontIncrease && action != gamepad.ActionFontDecrease {
		if m.width > 0 && m.height > 0 && terminalTooSmall(m.width, m.height) {
			return m, nil
		}
		switch action {
		case gamepad.ActionLeft:
			m.confirmYes = false
		case gamepad.ActionRight:
			m.confirmYes = true
		case gamepad.ActionConfirm:
			if m.confirmYes {
				return m.Update(actionKey("confirm_yes"))
			}
		case gamepad.ActionBack:
			return m.Update(actionKey("confirm_no"))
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

	if action == gamepad.ActionToggleHints && m.activeText() == nil && !m.launching && !m.rotating {
		return m.toggleFooterHints()
	}
	if m.width > 0 && m.height > 0 && terminalTooSmall(m.width, m.height) {
		return m, nil
	}

	// Search and theme-selection own local input before generic actions
	// (including save-to-playlist and letter navigation).
	if m.virtualSearch {
		return m.updateVirtualSearch(action)
	}
	if action == gamepad.ActionGuide || (runtime.GOOS != "windows" && m.screen == screenInfo && !m.infoSearching && action == gamepad.ActionConfirm) {
		if m.screen == screenGuide {
			return m.updateGuideController(action)
		}
		if m.canOpenGuide() {
			m.openGuide()
		}
		return m, nil
	}
	if action == gamepad.ActionSearch {
		m.openVirtualSearch()
		return m, nil
	}
	if action == gamepad.ActionView && m.activeText() != nil {
		return m.toggleFooterHints()
	}
	if m.searchMode || m.infoSearching {
		return m.updateControllerPhysicalSearch(action)
	}
	if action == gamepad.ActionInfo && (m.screen == screenGuide || m.canOpenContextualHelp() || m.contextualHelpActive()) {
		return m.Update(actionKey("open_help"))
	}
	if m.activeText() != nil {
		switch action {
		case gamepad.ActionConfirm:
			m.openVirtualText()
			return m, nil
		case gamepad.ActionMenu:
			return m.Update(actionKey("text_accept"))
		case gamepad.ActionBack:
			return m.Update(actionKey("text_cancel"))
		case gamepad.ActionLeft, gamepad.ActionToggleHints, gamepad.ActionPreviousLetter:
			return m.Update(actionKey("text_left"))
		case gamepad.ActionRight, gamepad.ActionNextLetter:
			return m.Update(actionKey("text_right"))
		}
		return m, nil
	}

	// Contextual actions precede section routing. In particular, Menu saves
	// Arcade paths only here, and RB renames only in the playlist manager.
	switch m.screen {
	case screenGameImportPath:
		if action == gamepad.ActionMenu {
			return m.Update(actionKey("manual_game"))
		}
		if action == gamepad.ActionConfirm {
			return m.controllerOpenField("confirm")
		}
	case screenSetup:
		if m.setupField < setupFieldAddGame {
			switch action {
			case gamepad.ActionMenu:
				return m.Update(actionKey("save_configuration"))
			case gamepad.ActionCategories:
				return m.Update(actionKey("refresh_arcade"))
			}
		}
		if action == gamepad.ActionConfirm {
			return m.controllerOpenField("confirm")
		}
	case screenGameEditor:
		if action == gamepad.ActionMenu {
			return m.Update(actionKey("save_configuration"))
		}
		if action == gamepad.ActionConfirm {
			return m.controllerOpenField("confirm")
		}
	case screenPlaylists:
		switch action {
		case gamepad.ActionCategories:
			return m.controllerOpenField("new_playlist")
		case gamepad.ActionTheme:
			return m.controllerOpenField("rename_playlist")
		case gamepad.ActionHideNonArcade:
			return m.Update(actionKey("delete_playlist"))
		case gamepad.ActionConfirm:
			return m.controllerOpenField("confirm")
		}
	case screenLibrary:
		if action == gamepad.ActionHideNonArcade {
			if m.source == library.SourcePlaylists {
				return m.Update(actionKey("remove_playlist_item"))
			}
			if runtime.GOOS == "windows" {
				m.openPlaylistSave()
				return m, nil
			}
		}
	case screenGameImportPreview:
		switch action {
		case gamepad.ActionHideNonArcade:
			return m.Update(actionKey("select_all_candidates"))
		case gamepad.ActionTheme:
			return m.Update(actionKey("select_no_candidates"))
		}
	}

	// Use the same section routing as keyboard shortcuts, before local
	// Appearance navigation. Contextual form actions remain below.
	if m.canThemeShortcut() {
		switch action {
		case gamepad.ActionInfo:
			return m.Update(actionKey("open_help"))
		case gamepad.ActionAbout:
			return m.Update(actionKey("open_about"))
		case gamepad.ActionMenu:
			if runtime.GOOS != "windows" {
				return m.Update(actionKey("open_about"))
			}
		case gamepad.ActionThemeSelector:
			return m.Update(actionKey("open_appearance"))
		case gamepad.ActionOpenSetup:
			return m.Update(actionKey("open_setup"))
		}
	}
	if action == gamepad.ActionTheme && m.canCycleTheme() {
		return m.Update(actionKey("next_theme"))
	}
	if m.screen == screenGuide {
		return m.updateGuideController(action)
	}
	if m.screen == screenAppearance {
		switch action {
		case gamepad.ActionUp:
			return m.updateAppearance(actionKey("navigate_up"))
		case gamepad.ActionDown:
			return m.updateAppearance(actionKey("navigate_down"))
		case gamepad.ActionLeft:
			return m.updateAppearance(actionKey("navigate_left"))
		case gamepad.ActionRight:
			return m.updateAppearance(actionKey("navigate_right"))
		case gamepad.ActionView:
			return m.updateAppearance(actionKey("next_field"))
		case gamepad.ActionConfirm:
			return m.updateAppearance(actionKey("confirm"))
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
			return m.updateInfo(actionKey("navigate_left"))
		case gamepad.ActionRight, gamepad.ActionNextLetter:
			return m.updateInfo(actionKey("navigate_right"))
		}
	}
	// Horizontal D-pad/left stick keeps letter navigation. Legacy Linux
	// letter actions remain supported until the separate Linux integration.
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
			cmd := m.confirmJumpLetter()
			return m, cmd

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
			return m.Update(actionKey("navigate_up"))
		case gamepad.ActionDown:
			return m.Update(actionKey("navigate_down"))
		}
	}
	if m.screen == screenLibrary && !m.searchMode {
		switch action {
		case gamepad.ActionUp:
			m.moveLibraryScroll(-1, repeat, true, time.Now())
			return m, nil
		case gamepad.ActionDown:
			m.moveLibraryScroll(1, repeat, true, time.Now())
			return m, nil
		}
	}

	id, ok := m.gamepadAction(action)
	if !ok {
		return m, nil
	}

	return m.Update(actionKey(id))
}

func (m Model) controllerOpenField(id actionID) (tea.Model, tea.Cmd) {
	next, cmd := m.Update(actionKey(id))
	m = next.(Model)
	if (m.screen == screenSetup && m.setupEditing) ||
		(m.screen == screenGameEditor && m.gameEditing) || (m.screen == screenGameImportPath && m.importEditing) || m.screen == screenPlaylistName {
		m.openVirtualText()
	}
	return m, cmd
}

func (m Model) gamepadAction(action gamepad.Action) (actionID, bool) {
	// In import preview, A toggles a row; Menu opens the final import
	// confirmation. View/other library controls remain unchanged.
	if m.screen == screenGameImportPreview && action == gamepad.ActionMenu {
		return "import_candidates", true
	}
	// Menu requests Remove All; the confirmation gate owns subsequent input.
	if m.screen == screenGamePicker && m.gamePickerAction == setupFieldRemoveGame && action == gamepad.ActionMenu {
		return "remove_all_games", true
	}

	switch action {
	case gamepad.ActionUp:
		return "navigate_up", true

	case gamepad.ActionDown:
		return "navigate_down", true

	case gamepad.ActionConfirm:
		return "confirm", true

	case gamepad.ActionBack:
		return "back", true

	case gamepad.ActionSearch:
		return "", false

	case gamepad.ActionCategories:
		if m.screen == screenLibrary || m.screen == screenCategories {
			return "categories", true
		}

	case gamepad.ActionInfo:
		return "open_help", true

	case gamepad.ActionView:
		if m.screen == screenLibrary || m.screen == screenPlaylists {
			return "cycle_source", true
		}

	case gamepad.ActionMenu:
		if runtime.GOOS != "windows" {
			return "open_about", true
		}

	case gamepad.ActionHideNonArcade:
		if runtime.GOOS != "windows" {
			return "hide_non_arcade", true
		}

	case gamepad.ActionTheme:
		return "next_theme", true
	}

	return "", false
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

func (m *Model) confirmJumpLetter() tea.Cmd {
	target := m.letterJump

	if target == "" {
		return nil
	}

	m.letterJump = ""
	m.status = "READY"
	return m.showTemporaryNotice("JUMPED TO · " + target)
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
