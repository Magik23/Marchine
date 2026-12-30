//go:build windows

package winhost

import (
	"fmt"
	"golang.org/x/sys/windows"
	"math"
	"runtime"
	"syscall"
	"unsafe"
)

var volumeOLE = windows.NewLazySystemDLL("ole32.dll")

// COM interfaces are used only on the locked calling thread and released
// before uninitializing COM. Resolve the default multimedia endpoint anew.
//
//go:uintptrescapes
func volumeCall(obj uintptr, slot int, args ...uintptr) uintptr {
	table := *(*uintptr)(unsafe.Pointer(obj))
	method := *(*uintptr)(unsafe.Pointer(table + uintptr(slot)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(method, append([]uintptr{obj}, args...)...)
	return r
}
func volumeHR(r uintptr) error {
	if int32(r) < 0 {
		return fmt.Errorf("Core Audio HRESULT 0x%08x", uint32(r))
	}
	return nil
}
func AdjustVolume(delta int) (int, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := volumeOLE.NewProc("CoInitializeEx").Call(0, 0)
	if uint32(r) != 0x80010106 { // Existing apartment with different model is usable.
		if err := volumeHR(r); err != nil {
			return 0, err
		}
		defer volumeOLE.NewProc("CoUninitialize").Call()
	}
	cls, _ := windows.GUIDFromString("{BCDE0395-E52F-467C-8E3D-C4579291692E}")
	iid, _ := windows.GUIDFromString("{A95664D2-9614-4F35-A746-DE8DB63617E6}")
	endpointIID, _ := windows.GUIDFromString("{5CDF2C82-841E-4546-9722-0CF74078229A}")
	var enumerator, device, endpoint uintptr
	r, _, _ = volumeOLE.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&enumerator)))
	if err := volumeHR(r); err != nil {
		return 0, err
	}
	defer volumeCall(enumerator, 2)
	if err := volumeHR(volumeCall(enumerator, 4, 0, 1, uintptr(unsafe.Pointer(&device)))); err != nil {
		return 0, err
	}
	defer volumeCall(device, 2)
	if err := volumeHR(volumeCall(device, 3, uintptr(unsafe.Pointer(&endpointIID)), 23, 0, uintptr(unsafe.Pointer(&endpoint)))); err != nil {
		return 0, err
	}
	defer volumeCall(endpoint, 2)
	var scalar float32
	if err := volumeHR(volumeCall(endpoint, 9, uintptr(unsafe.Pointer(&scalar)))); err != nil {
		return 0, err
	}
	target := max(0, min(100, int(math.Round(float64(scalar)*100))+delta))
	if err := volumeHR(volumeCall(endpoint, 7, uintptr(math.Float32bits(float32(target)/100)), 0)); err != nil {
		return 0, err
	}
	if err := volumeHR(volumeCall(endpoint, 9, uintptr(unsafe.Pointer(&scalar)))); err != nil {
		return 0, err
	}
	return int(math.Round(float64(scalar) * 100)), nil
}
