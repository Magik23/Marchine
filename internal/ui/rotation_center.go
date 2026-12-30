package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

type rotationCenterTickMsg struct{ id uint64 }

// Terminal owns F11 and window size. Observe its window notifications, coalesce
// rapid events and only ask the native host to reconcile a pending rotation.
func (m *Model) queueRotationCenter() tea.Cmd {
	m.rotationCenterID++
	id := m.rotationCenterID
	return tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg {
		return rotationCenterTickMsg{id}
	})
}
