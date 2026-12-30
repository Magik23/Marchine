package gamepad

// Action is a controller-independent Marchine action.
type Action uint8

const (
	ActionNone Action = iota

	ActionUp
	ActionDown
	ActionLeft
	ActionRight

	ActionConfirm
	ActionBack
	ActionQuit
	ActionRotateDisplay
	ActionFontIncrease
	ActionFontDecrease

	ActionSearch

	ActionCategories
	ActionInfo

	// Standalone View/Menu/RB actions fire on release; View + Menu quits.
	// View + RB requests platform-specific display rotation.
	// This is not a normal Marchine navigation binding; see the chord logic
	// in chords.go before removing or changing this shortcut.
	ActionView
	ActionMenu

	ActionPreviousLetter
	ActionNextLetter

	ActionTheme
	ActionHideNonArcade
	ActionSaveToPlaylist
	ActionThemeSelector
	ActionToggleFullscreen
	ActionToggleHints
	ActionOpenSetup
	ActionRepeatLeft
	ActionRepeatRight
	ActionFaceY        // XInput Y: contextual face button
	ActionRightTrigger // XInput RT: categories or text caret
	ActionAbout        // XInput View+B
	ActionGuide        // XInput View+Y
	ActionRepeatUp     // Held direction, not a fresh press
	ActionRepeatDown
	ActionVolumeUp
	ActionVolumeDown
	ActionVolumeFastUp
	ActionVolumeFastDown
)

// Preserve direction identity during held repeats so confirmation dialogs
// can require a new physical press, without changing ordinary navigation.
func repeatDirection(action Action) Action {
	switch action {
	case ActionUp:
		return ActionRepeatUp
	case ActionDown:
		return ActionRepeatDown
	case ActionLeft:
		return ActionRepeatLeft
	case ActionRight:
		return ActionRepeatRight
	default:
		return action
	}
}
