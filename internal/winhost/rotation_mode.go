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
