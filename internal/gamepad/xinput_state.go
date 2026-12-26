package gamepad

import "time"

type xinputState struct {
	Packet         uint32
	Buttons        uint16
	LT, RT         uint8
	LX, LY, RX, RY int16
}

type heldAction struct{ next time.Time }
type xinputPad struct {
	ready             bool
	held              map[Action]heldAction
	chord             shortcutChordState
	fullscreenTrigger bool
}

func xinputActions(s xinputState) map[Action]bool {
	a := map[Action]bool{}
	for _, b := range []struct {
		mask   uint16
		action Action
	}{
		{0x0001, ActionUp}, {0x0002, ActionDown}, {0x0004, ActionLeft}, {0x0008, ActionRight},
		{0x0010, ActionMenu}, {0x0020, ActionView}, {0x0100, ActionHideNonArcade}, {0x0200, ActionTheme},
		{0x1000, ActionConfirm}, {0x2000, ActionBack}, {0x4000, ActionInfo}, {0x8000, ActionCategories},
	} {
		if s.Buttons&b.mask != 0 {
			a[b.action] = true
		}
	}
	if s.LY > 16000 {
		a[ActionUp] = true
	}
	if s.LY < -16000 {
		a[ActionDown] = true
	}
	if s.LX > 16000 {
		a[ActionRight] = true
	}
	if s.LX < -16000 {
		a[ActionLeft] = true
	}
	if s.LT > 100 {
		a[ActionPreviousLetter] = true
	}
	if s.RT > 100 {
		a[ActionNextLetter] = true
	}
	return a
}
func repeatAction(a Action) bool {
	switch a {
	case ActionUp, ActionDown, ActionLeft, ActionRight, ActionPreviousLetter, ActionNextLetter:
		return true
	}
	return false
}

// Same release/chord policy as evdev. View processed first; release last;
// reacquiring focus or reconnecting always requires neutral input.
func (p *xinputPad) sample(s xinputState, now time.Time, accept bool, emit func(Action)) {
	actions := xinputActions(s)
	if !accept {
		*p = xinputPad{}
		return
	}
	if !p.ready {
		if len(actions) == 0 {
			p.ready = true
			p.held = map[Action]heldAction{}
		}
		return
	}
	order := []Action{ActionView, ActionMenu, ActionTheme, ActionConfirm, ActionInfo, ActionCategories, ActionBack, ActionHideNonArcade, ActionUp, ActionDown, ActionLeft, ActionRight, ActionPreviousLetter, ActionNextLetter}
	for _, a := range order {
		h, was := p.held[a]
		if !actions[a] {
			continue
		}
		if was {
			if a == ActionNextLetter && p.fullscreenTrigger {
				continue
			}
			if repeatAction(a) && !now.Before(h.next) {
				emit(a)
				p.held[a] = heldAction{now.Add(85 * time.Millisecond)}
			}
			continue
		}
		p.held[a] = heldAction{now.Add(330 * time.Millisecond)}
		if a == ActionNextLetter && p.chord.viewPressed && actions[ActionView] {
			p.fullscreenTrigger = true
			p.chord.consumed = true
			emit(ActionToggleFullscreen)
			continue
		}
		if chordButton(a) {
			if out, ok := p.chord.handle(a, true); ok {
				emit(out)
			}
			continue
		}
		if a == ActionConfirm || a == ActionInfo || a == ActionCategories || a == ActionBack || a == ActionHideNonArcade {
			if out, ok, handled := p.chord.handleFontButton(a, true); handled {
				if ok {
					emit(out)
				}
				continue
			}
		}
		emit(a)
	}
	for i := len(order) - 1; i >= 0; i-- {
		a := order[i]
		if _, was := p.held[a]; !was || actions[a] {
			continue
		}
		delete(p.held, a)
		if a == ActionNextLetter {
			p.fullscreenTrigger = false
		}
		if chordButton(a) {
			if out, ok := p.chord.handle(a, false); ok {
				emit(out)
			}
		}
	}
}
