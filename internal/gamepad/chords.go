package gamepad

// View modifies Menu (Quit), RB (Rotate), X/A (Font zoom), Y (Save to Playlist), B (Search) and LB (Theme selector).
// View/Menu/RB remain release-triggered for standalone actions.
// X/A are immediate when pressed alone, but are intercepted if View is
// already held. Always press View first for the font shortcuts.
//
// View + RB is an OPTIONAL EXTERNAL-UTILITY shortcut, not a normal Marchine
// controller binding. To change/remove it, review handle() and chordButton()
// together; changing the physical RB mapping alone is not sufficient.
// Preserve the independent View + Menu Quit chord and release suppression.
type shortcutChordState struct {
	viewPressed  bool
	menuPressed  bool
	themePressed bool
	consumed     bool
}

func (s *shortcutChordState) handle(action Action, pressed bool) (Action, bool) {
	var wasPressed bool
	switch action {
	case ActionView:
		wasPressed = s.viewPressed
		s.viewPressed = pressed
	case ActionMenu:
		wasPressed = s.menuPressed
		s.menuPressed = pressed
	case ActionTheme:
		wasPressed = s.themePressed
		s.themePressed = pressed
	default:
		return ActionNone, false
	}

	if pressed {
		if s.viewPressed {
			switch {
			case s.menuPressed && !s.consumed:
				s.consumed = true
				return ActionQuit, true
			case s.themePressed && !s.menuPressed && (!s.consumed || !wasPressed):
				// While View remains held, each fresh RB press can rotate
				// again without firing the standalone Theme action.
				s.consumed = true
				return ActionRotateDisplay, true
			}
		}
		return ActionNone, false
	}

	standalone := wasPressed && !s.consumed
	if !s.viewPressed && !s.menuPressed && !s.themePressed {
		s.consumed = false
	}
	if standalone {
		return action, true
	}
	return ActionNone, false
}

// Return handled=true whenever View is held, even on button release, so
// normal Info (X) / Confirm (A) never run during font zoom.
func (s *shortcutChordState) handleFontButton(action Action, pressed bool) (output Action, emit bool, handled bool) {
	if !s.viewPressed {
		return ActionNone, false, false
	}
	if !pressed {
		return ActionNone, false, true
	}
	s.consumed = true
	switch action {
	case ActionInfo: // Marchine X / BTN_NORTH
		return ActionFontIncrease, true, true
	case ActionConfirm: // Xbox A / BTN_SOUTH
		return ActionFontDecrease, true, true
	case ActionCategories: // Y, contextual Save to Playlist chord
		return ActionSaveToPlaylist, true, true
	case ActionBack:
		return ActionSearch, true, true
	case ActionHideNonArcade:
		return ActionThemeSelector, true, true
	}
	return ActionNone, false, false
}

func (s shortcutChordState) idle() bool {
	return !s.viewPressed && !s.menuPressed && !s.themePressed
}

func chordButton(action Action) bool {
	return action == ActionView || action == ActionMenu || action == ActionTheme
}
