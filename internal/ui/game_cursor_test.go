package ui

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/magik23/marchine/internal/gamepad"
)

func TestGameCursorLaunchAndReturn(t *testing.T) {
	// Exercise the event ordering without touching a real window or launching
	// anything. Use update directly to keep unrelated notification timers out.
	for _, handoff := range []bool{false, true} {
		for _, focusFirst := range []bool{false, true} {
			calls := 0
			m := Model{launching: true, gameReturnCursor: func() tea.Msg { calls++; return nil }}
			step := func(msg tea.Msg) {
				next, cmd := m.update(msg)
				m = next.(Model)
				if cmd != nil {
					cmd()
				}
			}
			step(tea.BlurMsg{})
			if focusFirst {
				step(tea.FocusMsg{})
			}
			step(launchFinishedMsg{DesktopHandoff: handoff})
			step(tea.FocusMsg{})
			step(tea.BlurMsg{})
			step(tea.FocusMsg{})
			want := 3 // completion, Alt+Tab, game exit
			if focusFirst {
				want++ // intermediate focus before handoff completion
			}
			if calls != want || m.gameReturnCursor == nil || m.launching {
				t.Fatalf("handoff=%t focusFirst=%t calls=%d want=%d", handoff, focusFirst, calls, want)
			}
		}
	}
}

func TestGameCursorCancellationAndRotation(t *testing.T) {
	refresh := func() tea.Msg { return nil }
	for _, msg := range []tea.Msg{
		launchFinishedMsg{Err: errors.New("unavailable")},
		specialKey(tea.KeyDown),
		GamepadMsg{Action: gamepad.ActionDown},
	} {
		m := playlistTestModel(t)
		m.gameReturnCursor = refresh
		next, _ := m.update(msg)
		if next.(Model).gameReturnCursor != nil {
			t.Fatalf("%T left a pending cursor check", msg)
		}
	}
	m := Model{gameReturnCursor: refresh, rotationCenterPending: true}
	next, cmd := m.update(tea.FocusMsg{})
	if cmd == nil || next.(Model).rotationCenterID != 1 || next.(Model).gameReturnCursor == nil {
		t.Fatal("cursor check displaced pending rotation or disarmed too soon")
	}
	if batch, ok := cmd().(tea.BatchMsg); !ok || len(batch) != 2 {
		t.Fatal("expected both focus commands")
	}
}
