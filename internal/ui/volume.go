package ui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"runtime"
)

// Execute serially on the update loop: no queued audio workers or stale reads.
func (m Model) adjustVolume(delta int) (tea.Model, tea.Cmd) {
	if runtime.GOOS != "windows" || m.launching || m.rotating || GamepadSuspended() {
		return m, nil
	}
	level, err := platformAdjustVolume(delta)
	if err != nil {
		cmd := m.showTemporaryNotice("VOLUME UNAVAILABLE")
		return m, cmd
	}
	cmd := m.showTemporaryNotice(fmt.Sprintf("VOLUME %d%%", level))
	return m, cmd
}
