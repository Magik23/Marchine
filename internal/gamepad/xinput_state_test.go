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
