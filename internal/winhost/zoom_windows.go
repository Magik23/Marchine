//go:build windows

package winhost

import (
	"fmt"
	"unsafe"
)

// INPUT contains a union sized by MOUSEINPUT. Using uintptr fields preserves
// native alignment and size on both Windows architectures.
type zoomInput struct {
	kind uint32
	data zoomMouseUnion
}
type zoomMouseUnion struct {
	dx, dy                 int32
	mouseData, flags, time uint32
	extra                  uintptr
}
type zoomKeyboardInput struct {
	vk, scan    uint16
	flags, time uint32
	extra       uintptr
}

func ZoomFont(increase bool) error {
	mu.Lock()
	defer mu.Unlock()
	if !active.valid() {
		return fmt.Errorf("private terminal unavailable")
	}
	hwnd, _, _ := foreground.Call()
	if hwnd != active.hwnd {
		return fmt.Errorf("Marchine is not focused")
	}
	keyState := user32.NewProc("GetAsyncKeyState")
	for _, key := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, 0xbb, 0xbd} {
		state, _, _ := keyState.Call(key)
		if state&0x8000 != 0 {
			return fmt.Errorf("release keyboard modifiers or zoom keys")
		}
	}
	key := uint16(0xbd) // VK_OEM_MINUS
	if increase {
		key = 0xbb
	} // VK_OEM_PLUS (unshifted equals)
	var inputs [4]zoomInput
	for i, k := range []uint16{0x11, key, key, 0x11} {
		inputs[i].kind = 1 // INPUT_KEYBOARD
		data := (*zoomKeyboardInput)(unsafe.Pointer(&inputs[i].data))
		data.vk = k
		if i >= 2 {
			data.flags = 2
		} // KEYEVENTF_KEYUP
	}
	hwnd, _, _ = foreground.Call()
	if hwnd != active.hwnd {
		return fmt.Errorf("Marchine lost focus")
	}
	send := user32.NewProc("SendInput")
	n, _, err := send.Call(4, uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
	if n != 4 {
		// Release any injected keys if Windows accepted only a prefix.
		if n > 0 {
			send.Call(2, uintptr(unsafe.Pointer(&inputs[2])), unsafe.Sizeof(inputs[0]))
		}
		return fmt.Errorf("terminal shortcut injection incomplete (%d/4): %v", n, err)
	}
	return nil
}

// ToggleFullscreen invokes the private Terminal's existing F11 binding.
func ToggleFullscreen() error {
	mu.Lock()
	defer mu.Unlock()
	if !active.valid() {
		return fmt.Errorf("private terminal unavailable")
	}
	hwnd, _, _ := foreground.Call()
	if hwnd != active.hwnd {
		return fmt.Errorf("Marchine is not focused")
	}
	keyState := user32.NewProc("GetAsyncKeyState")
	for _, key := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, 0x7a} {
		state, _, _ := keyState.Call(key)
		if state&0x8000 != 0 {
			return fmt.Errorf("release keyboard modifiers or F11")
		}
	}
	var inputs [2]zoomInput
	for i := range inputs {
		inputs[i].kind = 1
		data := (*zoomKeyboardInput)(unsafe.Pointer(&inputs[i].data))
		data.vk = 0x7a // VK_F11
		if i == 1 {
			data.flags = 2
		}
	}
	hwnd, _, _ = foreground.Call()
	if hwnd != active.hwnd {
		return fmt.Errorf("Marchine lost focus")
	}
	send := user32.NewProc("SendInput")
	n, _, err := send.Call(2, uintptr(unsafe.Pointer(&inputs[0])), unsafe.Sizeof(inputs[0]))
	if n != 2 {
		if n == 1 {
			send.Call(1, uintptr(unsafe.Pointer(&inputs[1])), unsafe.Sizeof(inputs[0]))
		}
		return fmt.Errorf("fullscreen shortcut injection incomplete (%d/2): %v", n, err)
	}
	return nil
}
