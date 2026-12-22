//go:build windows

package winhost

import (
	"fmt"
	"unsafe"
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
	if result := apply(0); result != 0 {
		return fmt.Errorf("rotation failed (%d)", result)
	}
	return nil
}
