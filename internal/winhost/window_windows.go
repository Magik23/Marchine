//go:build windows

// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32      = windows.NewLazySystemDLL("user32.dll")
	dwm         = windows.NewLazySystemDLL("dwmapi.dll")
	enumWindows = user32.NewProc("EnumWindows")
	isVisible   = user32.NewProc("IsWindowVisible")
	isWindow    = user32.NewProc("IsWindow")
	getTitle    = user32.NewProc("GetWindowTextW")
	getClass    = user32.NewProc("GetClassNameW")
	getPID      = user32.NewProc("GetWindowThreadProcessId")
	foreground  = user32.NewProc("GetForegroundWindow")
	sendTimeout = user32.NewProc("SendMessageTimeoutW")
	loadImage   = user32.NewProc("LoadImageW")
	createIcon  = user32.NewProc("CreateIcon")
	getModule   = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW")
	destroyIcon = user32.NewProc("DestroyIcon")
	getDPI      = user32.NewProc("GetDpiForWindow")
	setDWM      = dwm.NewProc("DwmSetWindowAttribute")
	getDWM      = dwm.NewProc("DwmGetWindowAttribute")
	mu          sync.Mutex
	active      *session
	private     bool
)

type session struct {
	hwnd                          uintptr
	pid                           uint32
	process                       windows.Handle
	marker                        string
	oldIcons                      [2]uintptr
	icons                         [2]uintptr
	originalColors                [2]uint32
	appliedColors                 [2]uint32
	colorSet                      [2]bool
	lastTheme                     string
	identity                      *taskbarIdentity
	logPath                       string
	rotationPending               bool
	rotationDevice                [32]uint16
	rotationWidth, rotationHeight uint32
	rotationCenter                rotationCenterSample
}

func winText(proc *windows.LazyProc, hwnd uintptr) string {
	var buf [512]uint16
	proc.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf[:])
}

func pidOf(hwnd uintptr) uint32 {
	var pid uint32
	getPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return pid
}

func (s *session) valid() bool {
	if s == nil || s.process == 0 {
		return false
	}
	state, err := windows.WaitForSingleObject(s.process, 0)
	if err != nil || state != uint32(windows.WAIT_TIMEOUT) {
		return false
	}
	exists, _, _ := isWindow.Call(s.hwnd)
	if exists == 0 || pidOf(s.hwnd) != s.pid || winText(getClass, s.hwnd) != "CASCADIA_HOSTING_WINDOW_CLASS" {
		return false
	}
	title := winText(getTitle, s.hwnd)
	return title == s.marker || title == " " || title == ""
}

// The unpredictable title marker is necessary but not sufficient: a matching
// HWND must belong to Marchine's installed host, never the ordinary Terminal.
func samePortableHost(actual, expected string) bool {
	return actual != "" && expected != "" && strings.EqualFold(filepath.Clean(actual), filepath.Clean(expected))
}

func findWindow(marker, hostPath string) *session {
	var matches []uintptr
	callback := windows.NewCallback(func(hwnd, _ uintptr) uintptr {
		visible, _, _ := isVisible.Call(hwnd)
		if visible != 0 && winText(getClass, hwnd) == "CASCADIA_HOSTING_WINDOW_CLASS" && winText(getTitle, hwnd) == marker {
			matches = append(matches, hwnd)
		}
		return 1
	})
	deadline := time.Now().Add(8 * time.Second)
	for {
		matches = nil
		enumWindows.Call(callback, 0)
		if len(matches) == 1 {
			hwnd := matches[0]
			pid := pidOf(hwnd)
			proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
			if err == nil {
				var path [32768]uint16
				size := uint32(len(path))
				err = windows.QueryFullProcessImageName(proc, 0, &path[0], &size)
				var imagePath string
				if err == nil && size <= uint32(len(path)) {
					imagePath = windows.UTF16ToString(path[:size])
				}
				s := &session{hwnd: hwnd, pid: pid, process: proc, marker: marker}
				if err == nil && samePortableHost(imagePath, hostPath) && s.valid() {
					return s
				}
				windows.CloseHandle(proc)
			}
		}
		if len(matches) > 1 || time.Now().After(deadline) {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (s *session) log(format string, args ...any) {
	if s.logPath == "" {
		return
	}
	f, err := os.OpenFile(s.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err == nil {
		fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), fmt.Sprintf(format, args...))
		f.Close()
	}
}

func Private() bool { mu.Lock(); defer mu.Unlock(); return private }

// Foreground is deliberately fail-closed. Never navigate a different Terminal
// window, or deliver controller input to Marchine while a game has focus.
func Foreground() bool {
	mu.Lock()
	defer mu.Unlock()
	if !active.valid() {
		return false
	}
	hwnd, _, _ := foreground.Call()
	return hwnd == active.hwnd
}

func (s *session) title(text string) {
	if !s.valid() {
		return
	}
	wide, _ := windows.UTF16PtrFromString(text)
	s.message(0x000c, 0, uintptr(unsafe.Pointer(wide)))
	runtime.KeepAlive(wide)
}

func (s *session) message(msg, w, l uintptr) (uintptr, bool) {
	if !s.valid() {
		return 0, false
	}
	var result uintptr
	// Abort on hung window; never block the TUI indefinitely.
	ok, _, _ := sendTimeout.Call(s.hwnd, msg, w, l, 2, 250, uintptr(unsafe.Pointer(&result)))
	return result, ok != 0
}

func (s *session) installIcons(path string) {
	if !s.valid() {
		return
	}
	dpi, _, _ := getDPI.Call(s.hwnd)
	if dpi == 0 {
		dpi = 96
	}
	small := max(16, int(16*dpi/96))
	// monochrome icon with all AND bits set and XOR clear: transparent.
	stride := ((small + 15) / 16) * 2
	andMask := make([]byte, stride*small)
	xorMask := make([]byte, len(andMask))
	for i := range andMask {
		andMask[i] = 0xff
	}
	module, _, _ := getModule.Call(0)
	transparent, _, createErr := createIcon.Call(module, uintptr(small), uintptr(small), 1, 1, uintptr(unsafe.Pointer(&andMask[0])), uintptr(unsafe.Pointer(&xorMask[0])))
	runtime.KeepAlive(andMask)
	runtime.KeepAlive(xorMask)
	if transparent == 0 {
		s.log("Transparent small icon creation failed: %v", createErr)
	}
	wide, err := windows.UTF16PtrFromString(path)
	if err != nil {
		if transparent != 0 {
			destroyIcon.Call(transparent)
		}
		return
	}
	large, _, _ := loadImage.Call(0, uintptr(unsafe.Pointer(wide)), 1, 32*dpi/96, 32*dpi/96, 0x10)
	// Install the branded large icon first; apply the blank caption icon last.
	for _, i := range []int{1, 0} {
		icon := [2]uintptr{transparent, large}[i]
		if icon == 0 {
			continue
		}
		if previous, ok := s.message(0x80, uintptr(i), icon); ok {
			s.oldIcons[i], s.icons[i] = previous, icon
			current, readOK := s.message(0x7f, uintptr(i), 0)
			s.log("Window icon kind=%d readback confirmed=%t", i, readOK && current == icon)
		} else {
			s.log("Window icon kind=%d message not applied", i)
			destroyIcon.Call(icon)
		}
	}
}

func colorRef(c color.Color) uint32 {
	r, g, b, _ := c.RGBA()
	return (r >> 8) | ((g >> 8) << 8) | ((b >> 8) << 16)
}

func frameColor(background, border, accent color.Color) uint32 {
	br, bg, bb, _ := background.RGBA()
	rr, rg, rb, _ := border.RGBA()
	ar, ag, ab, _ := accent.RGBA()
	blend := func(a, b, c uint32) uint32 { return ((6*a + 3*b + c) / 10) >> 8 }
	return blend(br, rr, ar) | blend(bg, rg, ag)<<8 | blend(bb, rb, ab)<<16
}

func (s *session) readColor(attr uintptr) (uint32, bool) {
	if !s.valid() {
		return 0, false
	}
	var value uint32
	hr, _, _ := getDWM.Call(s.hwnd, attr, uintptr(unsafe.Pointer(&value)), 4)
	return value, int32(hr) >= 0
}

func (s *session) writeColor(attr uintptr, value uint32) bool {
	if !s.valid() {
		return false
	}
	hr, _, _ := setDWM.Call(s.hwnd, attr, uintptr(unsafe.Pointer(&value)), 4)
	return int32(hr) >= 0
}

func ApplyTheme(name string, background, border, accent color.Color) {
	mu.Lock()
	defer mu.Unlock()
	s := active
	if !s.valid() || s.lastTheme == name {
		return
	}
	s.lastTheme = name
	// Caption fill follows canvas; border is subtly influenced by theme.
	for i, value := range []uint32{frameColor(background, border, accent), colorRef(background)} {
		attr := uintptr(34 + i)
		if !s.colorSet[i] {
			old, ok := s.readColor(attr)
			if !ok {
				s.log("DWM attribute %d read unavailable; using default snapshot for private window", attr)
				old = 0xffffffff
			}
			s.originalColors[i] = old
		}
		if s.writeColor(attr, value) {
			s.colorSet[i] = true
			s.appliedColors[i] = value
		} else {
			s.log("DWM attribute %d not applied", attr)
		}
	}
	s.title(" ")
}

// Open is called before Bubble Tea takes the terminal. COM is apartment-bound;
// keep the calling OS thread locked until the matching Close on that thread.
func Open(marker string) func() {
	if !validMarker(marker) || os.Getenv("WT_SESSION") == "" {
		return func() {}
	}
	mu.Lock()
	defer mu.Unlock()
	exe, err := os.Executable()
	if err != nil {
		return func() {}
	}
	s := findWindow(marker, portableHostPath(exe))
	if s == nil {
		fmt.Fprintln(os.Stderr, "Marchine: dedicated Terminal window not verified; native branding and controller input disabled.")
		return func() { mu.Lock(); private = false; mu.Unlock() }
	}
	private = true
	active = s
	root := filepath.Join(os.Getenv("LOCALAPPDATA"), "Marchine-dev")
	if os.Getenv("LOCALAPPDATA") != "" && os.MkdirAll(root, 0700) == nil {
		s.logPath = filepath.Join(root, "native-window.log")
	}
	s.log("Verified Marchine portable Terminal HWND=%x PID=%d", s.hwnd, s.pid)
	runtime.LockOSThread()
	if err == nil {
		icon := filepath.Join(filepath.Dir(exe), "marchine.ico")
		launcher := filepath.Join(filepath.Dir(exe), "Marchine-dev.exe")
		if _, err := os.Stat(icon); err == nil {
			s.installIcons(icon)
			if _, err := os.Stat(launcher); err == nil {
				s.identity = installIdentity(s, icon, launcher)
			}
		}
	}
	s.title(" ")
	s.log("Startup cursor initialization: %s", s.initializeStartupCursor())
	return func() {
		mu.Lock()
		defer mu.Unlock()
		defer runtime.UnlockOSThread()
		if s.identity != nil {
			s.identity.close()
		}
		for i, attr := range []uintptr{34, 35} {
			if s.colorSet[i] {
				if current, ok := s.readColor(attr); (ok && current == s.appliedColors[i]) || !ok {
					s.writeColor(attr, s.originalColors[i])
				}
			}
		}
		for i, icon := range s.icons {
			if icon == 0 {
				continue
			}
			if current, ok := s.message(0x7f, uintptr(i), 0); ok && current == icon {
				if _, ok := s.message(0x80, uintptr(i), s.oldIcons[i]); !ok {
					continue
				}
			} else if !ok && s.valid() {
				continue
			}
			destroyIcon.Call(icon)
		}
		s.title("Marchine")
		windows.CloseHandle(s.process)
		active = nil
		private = false
	}
}
