package gamepad

import (
	"reflect"
	"testing"
	"time"
)

func TestSearchAndThemeSelectorChords(t *testing.T) {
	for _, tc := range []struct{ button, want Action }{
		{ActionBack, ActionSearch},
		{ActionHideNonArcade, ActionThemeSelector},
	} {
		var state shortcutChordState
		if _, _, handled := state.handleFontButton(tc.button, true); handled {
			t.Fatal("standalone action suppressed")
		}
		state.handle(ActionView, true)
		out, emit, handled := state.handleFontButton(tc.button, true)
		if !handled || !emit || out != tc.want {
			t.Fatalf("got %v %v %v", out, emit, handled)
		}
		if _, emit, _ := state.handleFontButton(tc.button, false); emit {
			t.Fatal("release leaked")
		}
		if _, emit := state.handle(ActionView, false); emit {
			t.Fatal("source changed after chord")
		}
	}
	var pad xinputPad
	var got []Action
	for _, b := range []uint16{0, 0x20, 0x2020, 0x20, 0, 0x20, 0x120, 0x20, 0, 0x2000, 0, 0x100, 0} {
		pad.sample(xinputState{Buttons: b}, time.Unix(0, 0), true, func(a Action) { got = append(got, a) })
	}
	want := []Action{ActionSearch, ActionThemeSelector, ActionBack, ActionHideNonArcade}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
