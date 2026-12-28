package ui

import (
	"strings"
	"testing"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
)

func TestFontZoomCmdAvailableWhenTooSmall(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 70, 20
	for _, action := range []gamepad.Action{gamepad.ActionFontIncrease, gamepad.ActionFontDecrease} {
		next, cmd := m.updateGamepad(action)
		if cmd == nil {
			t.Fatalf("font zoom blocked by small window: %v", action)
		}
		if next.(Model).screen != m.screen {
			t.Fatal("font zoom changed screen")
		}
	}
}

func TestFontZoomTargetsFocusedMarchine(t *testing.T) {
	for _, tc := range []struct {
		increase bool
		key      string
	}{
		{true, `key = "equal"`},
		{false, `key = "minus"`},
	} {
		lua := fontZoomLua(tc.increase)
		if !strings.Contains(lua, `w.class == "marchine"`) || !strings.Contains(lua, tc.key) || !strings.Contains(lua, `send_shortcut`) {
			t.Fatalf("font zoom Lua is not scoped to Marchine: %s", lua)
		}
	}
}

func TestTooSmallViewIncludesFontRecoveryHint(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = minTerminalWidth-1, minTerminalHeight-1
	view := m.View().Content
	wantHints := []string{"Terminal too small.", "80", "34", "Ctrl+-"}
	wantHints = append(wantHints, "View+A")
	for _, want := range wantHints {
		if !strings.Contains(view, want) {
			t.Fatalf("too-small view missing %q", want)
		}
	}
}

func TestInfoIncludesFontShortcuts(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	info := allInfoPages(m, 140, 52)
	hints := []string{"Ctrl+ + / = / - / 0"}
	hints = append(hints, "View + X / A")
	for _, want := range hints {
		if !strings.Contains(info, want) {
			t.Errorf("Info missing %q", want)
		}
	}
}
