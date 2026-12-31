//go:build windows

package winhost

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

type rotationMonitorInfo struct {
	Size          uint32
	Monitor, Work [4]int32
	Flags         uint32
	Device        [32]uint16
}

// RotateDisplay changes the current desktop mode only, never the registry.
func RotateDisplay() error {
	mu.Lock()
	defer mu.Unlock()
	focused := func() bool { hwnd, _, _ := foreground.Call(); return active.valid() && hwnd == active.hwnd }
	if !focused() {
		return fmt.Errorf("focus the private Marchine window first")
	}
	monitorFromWindow := user32.NewProc("MonitorFromWindow")
	monitor, _, _ := monitorFromWindow.Call(active.hwnd, 0)
	if monitor == 0 {
		return fmt.Errorf("no monitor for Marchine")
	}
	info := rotationMonitorInfo{}
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 || info.Device[0] == 0 {
		return fmt.Errorf("cannot identify display")
	}
	device := &info.Device[0]
	// Refuse cloned/ambiguous sources rather than rotating multiple physical displays.
	type displayDevice struct {
		Size        uint32
		Name        [32]uint16
		Description [128]uint16
		Flags       uint32
		ID, Key     [128]uint16
	}
	enumDevices := user32.NewProc("EnumDisplayDevicesW")
	count := 0
	for i := uintptr(0); ; i++ {
		d := displayDevice{Size: uint32(unsafe.Sizeof(displayDevice{}))}
		ok, _, _ := enumDevices.Call(uintptr(unsafe.Pointer(device)), i, uintptr(unsafe.Pointer(&d)), 0)
		if ok == 0 {
			break
		}
		if d.Flags&1 != 0 {
			count++
		}
	}
	if count != 1 {
		return fmt.Errorf("display is cloned or cannot be uniquely identified; use Windows Display settings")
	}
	mode := rotationMode{Size: uint16(unsafe.Sizeof(rotationMode{}))}
	ok, _, _ = user32.NewProc("EnumDisplaySettingsW").Call(uintptr(unsafe.Pointer(device)), uintptr(0xffffffff), uintptr(unsafe.Pointer(&mode)))
	if ok == 0 || mode.Fields&0x80 == 0 {
		return fmt.Errorf("display orientation unavailable")
	}
	next, err := nextRotation(mode)
	if err != nil {
		return err
	}
	change := user32.NewProc("ChangeDisplaySettingsExW")
	apply := func(flags uintptr) int32 {
		result, _, _ := change.Call(uintptr(unsafe.Pointer(device)), uintptr(unsafe.Pointer(&next)), 0, flags, 0)
		return int32(result)
	}
	if result := apply(2); result != 0 {
		return fmt.Errorf("rotation mode rejected (%d)", result)
	} // CDS_TEST
	current, _, _ := monitorFromWindow.Call(active.hwnd, 0)
	if !focused() || current != monitor {
		return fmt.Errorf("Marchine changed focus or monitor")
	}
	// Capture the host state before the display transition changes its geometry.
	windowed := active.rotationWindowed()
	if result := apply(0); result != 0 {
		return fmt.Errorf("rotation failed (%d)", result)
	}
	// Rotation succeeded even if Windows refuses a subsequent position change.
	// Never resize or move a fullscreen/maximized host.
	active.rotationPending = !windowed
	active.rotationDevice = info.Device
	active.rotationWidth, active.rotationHeight = next.Width, next.Height
	active.rotationCenter = rotationCenterSample{}
	if windowed {
		active.centerAfterRotation(info.Device)
	} else {
		active.log("Rotation center pending: %dx%d", next.Width, next.Height)
	}
	return nil
}

// rotationWindowed checks the native host in physical coordinates. The caller
// holds mu. A fullscreen transition can briefly retain the caption style.
func (s *session) rotationWindowed() bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	setContext := user32.NewProc("SetThreadDpiAwarenessContext")
	previous, _, _ := setContext.Call(^uintptr(3))
	if previous == 0 {
		return false
	}
	defer setContext.Call(previous)
	if !s.rotationEligible() {
		return false
	}
	monitor, _, _ := user32.NewProc("MonitorFromWindow").Call(s.hwnd, 0)
	info := rotationMonitorInfo{Size: uint32(unsafe.Sizeof(rotationMonitorInfo{}))}
	ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	var rect [4]int32
	gotRect, _, _ := user32.NewProc("GetWindowRect").Call(s.hwnd, uintptr(unsafe.Pointer(&rect)))
	return monitor != 0 && ok != 0 && gotRect != 0 && !coversMonitor(rect, info.Monitor)
}

func (s *session) rotationEligible() bool {
	if !s.valid() {
		return false
	}
	hwnd, _, _ := foreground.Call()
	if hwnd != s.hwnd {
		return false
	}
	zoomed, _, _ := user32.NewProc("IsZoomed").Call(hwnd)
	iconic, _, _ := user32.NewProc("IsIconic").Call(hwnd)
	style, _, _ := user32.NewProc("GetWindowLongW").Call(hwnd, ^uintptr(15))
	return zoomed == 0 && iconic == 0 && style&0x00c00000 == 0x00c00000
}

// Restore the original single, immediate position request for windowed rotation.
// No deferred retry: Terminal retains ownership if the window does not fit.
func (s *session) centerAfterRotation(device [32]uint16) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	setContext := user32.NewProc("SetThreadDpiAwarenessContext")
	previous, _, _ := setContext.Call(^uintptr(3))
	if previous == 0 {
		return
	}
	defer setContext.Call(previous)
	if !s.rotationEligible() {
		return
	}
	lookup := rotationMonitorLookup{device: device}
	rotationLookup = &lookup // protected by mu; enumeration is synchronous
	user32.NewProc("EnumDisplayMonitors").Call(0, 0, rotationMonitorCallback, 0)
	rotationLookup = nil
	if !lookup.found || !s.rotationEligible() {
		return
	}
	var rect [4]int32
	ok, _, _ := user32.NewProc("GetWindowRect").Call(s.hwnd, uintptr(unsafe.Pointer(&rect)))
	if ok == 0 || coversMonitor(rect, lookup.monitor) {
		return
	}
	x, y, fits := centeredWindowPosition(lookup.work, rect)
	if !fits || (x == rect[0] && y == rect[1]) || !s.rotationEligible() {
		return
	}
	// NOSIZE | NOZORDER | NOACTIVATE | NOOWNERZORDER | ASYNCWINDOWPOS.
	ok, _, err := user32.NewProc("SetWindowPos").Call(s.hwnd, 0, uintptr(x), uintptr(y), 0, 0, 0x4215)
	if ok == 0 {
		s.log("Rotation centering not queued: %v", err)
	} else {
		s.log("Rotation centering queued immediately: %d,%d", x, y)
	}
}

type rotationMonitorLookup struct {
	device        [32]uint16
	work, monitor [4]int32
	found         bool
}

var rotationLookup *rotationMonitorLookup

var rotationMonitorCallback = windows.NewCallback(func(monitor, dc, rect, data uintptr) uintptr {
	lookup := rotationLookup
	if lookup == nil {
		return 0
	}
	info := rotationMonitorInfo{Size: uint32(unsafe.Sizeof(rotationMonitorInfo{}))}
	ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok != 0 && info.Device == lookup.device {
		lookup.work, lookup.monitor, lookup.found = info.Work, info.Monitor, true
		return 0
	}
	return 1
})

// ReconcileRotationCenter runs only after the UI observes settled resize or
// fullscreen restoration. Never move or resize a maximized/fullscreen host.
// pending indicates that a future window event can retry; retry requests one
// additional bounded sample now, without busy polling while fullscreen.
func ReconcileRotationCenter() (pending, retry bool) {
	mu.Lock()
	defer mu.Unlock()
	s := active
	if !s.valid() || !s.rotationPending {
		return false, false
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	setContext := user32.NewProc("SetThreadDpiAwarenessContext")
	previous, _, _ := setContext.Call(^uintptr(3))
	if previous == 0 {
		s.rotationPending = false
		return false, false
	}
	defer setContext.Call(previous)
	if !s.rotationEligible() {
		s.rotationCenter = rotationCenterSample{}
		return true, false
	}
	monitor, _, _ := user32.NewProc("MonitorFromWindow").Call(s.hwnd, 0)
	info := rotationMonitorInfo{Size: uint32(unsafe.Sizeof(rotationMonitorInfo{}))}
	if monitor == 0 {
		return true, true
	}
	ok, _, _ := user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return true, true
	}
	// Do not pull a window back across monitors if the user moved it.
	if info.Device != s.rotationDevice {
		s.rotationPending = false
		s.log("Rotation centering cancelled: host changed display")
		return false, false
	}
	if uint32(info.Monitor[2]-info.Monitor[0]) != s.rotationWidth || uint32(info.Monitor[3]-info.Monitor[1]) != s.rotationHeight {
		s.rotationCenter = rotationCenterSample{}
		return true, true
	}
	var rect [4]int32
	ok, _, _ = user32.NewProc("GetWindowRect").Call(s.hwnd, uintptr(unsafe.Pointer(&rect)))
	if ok == 0 {
		return true, true
	}
	// Caption style can lag during a native fullscreen transition.
	if coversMonitor(rect, info.Monitor) {
		s.rotationCenter = rotationCenterSample{}
		return true, false
	}
	x, y, settled, move := s.rotationCenter.observe(info.Work, rect)
	if !settled {
		return true, true
	}
	if !s.rotationEligible() {
		s.rotationCenter = rotationCenterSample{}
		return true, false
	}
	// Check state again just before submitting a position-only request.
	var latest [4]int32
	ok, _, _ = user32.NewProc("GetWindowRect").Call(s.hwnd, uintptr(unsafe.Pointer(&latest)))
	current, _, _ := user32.NewProc("MonitorFromWindow").Call(s.hwnd, 0)
	if ok == 0 || latest != rect || current != monitor {
		s.rotationCenter = rotationCenterSample{}
		return true, true
	}
	s.rotationPending = false
	if !move {
		s.log("Rotation centering skipped (already centered or window does not fit): rect=%v work=%v", rect, info.Work)
		return false, false
	}
	// NOSIZE | NOZORDER | NOACTIVATE | NOOWNERZORDER | ASYNCWINDOWPOS.
	ok, _, err := user32.NewProc("SetWindowPos").Call(s.hwnd, 0, uintptr(x), uintptr(y), 0, 0, 0x4215)
	if ok == 0 {
		s.log("Rotation centering not queued: %v", err)
	} else {
		s.log("Rotation centering queued after settling: %d,%d rect=%v work=%v", x, y, rect, info.Work)
	}
	return false, false
}
