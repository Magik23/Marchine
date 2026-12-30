package winhost

import "fmt"

// DEVMODEW, including the display branch of its first union. No driver extra data.
type rotationMode struct {
	DeviceName                                                                                     [32]uint16
	SpecVersion, DriverVersion, Size, DriverExtra                                                  uint16
	Fields                                                                                         uint32
	X, Y                                                                                           int32
	Orientation, FixedOutput                                                                       uint32
	Color, Duplex, YResolution, TTOption, Collate                                                  int16
	FormName                                                                                       [32]uint16
	LogPixels                                                                                      uint16
	BitsPerPel, Width, Height, DisplayFlags, Frequency                                             uint32
	ICMMethod, ICMIntent, MediaType, DitherType, Reserved1, Reserved2, PanningWidth, PanningHeight uint32
}

func nextRotation(m rotationMode) (rotationMode, error) {
	if m.Orientation > 3 || m.Width == 0 || m.Height == 0 {
		return m, fmt.Errorf("invalid display mode")
	}
	// Advance one quarter-turn through all four Windows orientations.
	m.Orientation = (m.Orientation + 1) % 4
	m.Width, m.Height = m.Height, m.Width
	// Only request orientation, dimensions, and the current refresh/depth if supplied.
	m.Fields = 0x80 | 0x80000 | 0x100000
	if m.Frequency > 1 {
		m.Fields |= 0x400000
	}
	if m.BitsPerPel != 0 {
		m.Fields |= 0x40000
	}
	return m, nil
}

// Center only windows that fit the current work area. Native Terminal owns size.
func centeredWindowPosition(work, rect [4]int32) (x, y int32, fits bool) {
	w, h := rect[2]-rect[0], rect[3]-rect[1]
	aw, ah := work[2]-work[0], work[3]-work[1]
	if w <= 0 || h <= 0 || w > aw || h > ah {
		return 0, 0, false
	}
	return work[0] + (aw-w)/2, work[1] + (ah-h)/2, true
}

// A move is permitted only after two identical restored geometry samples.
type rotationCenterSample struct {
	seen       bool
	work, rect [4]int32
}

func (s *rotationCenterSample) observe(work, rect [4]int32) (x, y int32, settled, move bool) {
	if !s.seen || s.work != work || s.rect != rect {
		*s = rotationCenterSample{true, work, rect}
		return 0, 0, false, false
	}
	x, y, fits := centeredWindowPosition(work, rect)
	return x, y, true, fits && (x != rect[0] || y != rect[1])
}
func coversMonitor(rect, monitor [4]int32) bool {
	return rect[0] <= monitor[0] && rect[1] <= monitor[1] && rect[2] >= monitor[2] && rect[3] >= monitor[3]
}
