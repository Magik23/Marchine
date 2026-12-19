//go:build windows

package gamepad

import (
	"golang.org/x/sys/windows"
	"time"
	"unsafe"
)

func xinputProc() *windows.LazyProc {
	for _, name := range []string{"xinput1_4.dll", "xinput1_3.dll", "xinput9_1_0.dll"} {
		proc := windows.NewLazySystemDLL(name).NewProc("XInputGetState")
		if proc.Find() == nil {
			return proc
		}
	}
	return nil
}

// Poll all four XInput slots; input is optional and never buffered when
// Marchine loses focus or a launched game is active.
func StartXInput(accept func() bool, emit func(Action)) func() {
	proc := xinputProc()
	if proc == nil {
		return func() {}
	}
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()
		var pads [4]xinputPad
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				allowed := accept()
				for i := range pads {
					var state xinputState
					code, _, _ := proc.Call(uintptr(i), uintptr(unsafe.Pointer(&state)))
					if code != 0 {
						pads[i] = xinputPad{}
						continue
					}
					pads[i].sample(state, now, allowed, func(a Action) {
						if accept() {
							emit(a)
						}
					})
				}
			}
		}
	}()
	return func() { close(stop); <-done }
}
