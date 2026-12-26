package gamepad

import (
	"reflect"
	"testing"
	"time"
)

func TestXInputNeutralFocusAndRepeat(t *testing.T) {
	var pad xinputPad
	var got []Action
	now := time.Unix(100, 0)
	emit := func(a Action) { got = append(got, a) }
	up := xinputState{LY: 20000}
	pad.sample(up, now, true, emit) // held while attaching: no input
	pad.sample(xinputState{}, now, true, emit)
	pad.sample(up, now, true, emit)
	pad.sample(up, now.Add(100*time.Millisecond), true, emit)
	pad.sample(up, now.Add(350*time.Millisecond), true, emit)
	pad.sample(up, now.Add(time.Second), false, emit)
	pad.sample(up, now.Add(2*time.Second), true, emit) // held on re-focus
	pad.sample(xinputState{}, now.Add(3*time.Second), true, emit)
	pad.sample(up, now.Add(4*time.Second), true, emit)
	if !reflect.DeepEqual(got, []Action{ActionUp, ActionUp, ActionUp}) {
		t.Fatalf("%v", got)
	}
}
func TestXInputChordAndRelease(t *testing.T) {
	var pad xinputPad
	var got []Action
	emit := func(a Action) { got = append(got, a) }
	now := time.Unix(0, 0)
	for _, buttons := range []uint16{0, 0x0020, 0x8020, 0x0020, 0, 0x0200, 0, 0x0020, 0x0030, 0, 0x1000, 0} {
		pad.sample(xinputState{Buttons: buttons}, now, true, emit)
		now = now.Add(20 * time.Millisecond)
	}
	want := []Action{ActionSaveToPlaylist, ActionTheme, ActionQuit, ActionConfirm}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
func TestXInputDeadZoneAndTriggers(t *testing.T) {
	if a := xinputActions(xinputState{LX: 5000, LY: 5000, LT: 10}); len(a) != 0 {
		t.Fatal(a)
	}
	a := xinputActions(xinputState{LX: -25000, RT: 200})
	if !a[ActionLeft] || !a[ActionNextLetter] || len(a) != 2 {
		t.Fatal(a)
	}
}

func TestXInputDefaultButtonsAndFontChords(t *testing.T) {
	for _, tc := range []struct {
		mask   uint16
		action Action
	}{
		{1, ActionUp}, {2, ActionDown}, {4, ActionLeft}, {8, ActionRight}, {0x10, ActionMenu}, {0x20, ActionView}, {0x100, ActionHideNonArcade}, {0x200, ActionTheme}, {0x1000, ActionConfirm}, {0x2000, ActionBack}, {0x4000, ActionInfo}, {0x8000, ActionCategories},
	} {
		if got := xinputActions(xinputState{Buttons: tc.mask}); len(got) != 1 || !got[tc.action] {
			t.Fatalf("mask %x: %v", tc.mask, got)
		}
	}
	var pad xinputPad
	var got []Action
	for _, buttons := range []uint16{0, 0x20, 0x4020, 0x20, 0x1020, 0x20, 0x220, 0x20, 0} {
		pad.sample(xinputState{Buttons: buttons}, time.Unix(0, 0), true, func(a Action) { got = append(got, a) })
	}
	if want := []Action{ActionFontIncrease, ActionFontDecrease, ActionRotateDisplay}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestXInputFullscreenChord(t *testing.T) {
	var pad xinputPad
	var got []Action
	now := time.Unix(0, 0)
	sample := func(buttons uint16, rt uint8, accept bool) {
		pad.sample(xinputState{Buttons: buttons, RT: rt}, now, accept, func(a Action) { got = append(got, a) })
		now = now.Add(time.Second)
	}
	sample(0, 0, true)
	sample(0x20, 0, true)
	sample(0x20, 255, true)
	sample(0x20, 255, true) // no repeat
	sample(0x20, 0, true)
	sample(0x20, 255, true) // fresh tap
	sample(0, 255, true)    // View released first
	sample(0, 255, true)
	sample(0, 0, true)
	sample(0, 255, true) // standalone RT
	sample(0, 255, true) // repeat retained
	sample(0, 0, true)
	sample(0x20, 0, true)
	sample(0x20, 255, false)
	sample(0x20, 255, true) // focus rearm requires neutral
	sample(0, 0, true)
	sample(0x20, 255, true) // same sample
	sample(0, 0, true)
	want := []Action{ActionToggleFullscreen, ActionToggleFullscreen, ActionNextLetter, ActionNextLetter, ActionToggleFullscreen}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
