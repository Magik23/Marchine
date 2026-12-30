package ui

import "time"

// Acceleration belongs to browsing, not controller transport or text editors.
// Never synthesize movement: every step is driven by a real input event.
type scrollHold struct {
	direction   int
	controller  bool
	start, last time.Time
}

func (h *scrollHold) step(direction int, repeat, controller bool, now time.Time, count int) int {
	if !repeat || h.direction != direction || h.controller != controller || now.Sub(h.last) > 800*time.Millisecond {
		*h = scrollHold{direction: direction, controller: controller, start: now}
	}
	h.last = now
	speed := 1
	switch elapsed := now.Sub(h.start); {
	case elapsed >= 3*time.Second:
		speed = 12
	case elapsed >= 1500*time.Millisecond:
		speed = 5
	case elapsed >= 700*time.Millisecond:
		speed = 2
	}
	// Avoid leaping across small collections. Even maximum acceleration has
	// at least 40 steps over the list before reaching the opposite end.
	return direction * min(speed, max(1, count/40))
}

func (m *Model) moveLibraryScroll(direction int, repeat, controller bool, now time.Time) {
	n := len(m.filtered())
	if n == 0 {
		m.cursor = 0
		m.libraryScroll = scrollHold{}
		return
	}
	delta := m.libraryScroll.step(direction, repeat, controller, now, n)
	// Preserve controller single-press wrapping. Held movement stops at the
	// boundary, so a long press never unexpectedly jumps to the opposite end.
	if controller && !repeat {
		m.cursor = (m.cursor + direction + n) % n
	} else {
		m.cursor = min(n-1, max(0, m.cursor+delta))
	}
}
