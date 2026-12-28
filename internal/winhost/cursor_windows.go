//go:build windows

// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	cursorWMSetCursor  = 0x0020
	cursorWMNCHitTest  = 0x0084
	cursorHTClient     = 1
	cursorWMMouseMove  = 0x0200
	cursorRefreshParam = cursorHTClient | cursorWMMouseMove<<16
	cursorGARoot       = 2

	cursorShowing    = 1
	cursorSuppressed = 2
	cursorIDCWait    = 32514
	cursorIDCStart   = 32650

	// GUI_INMOVESIZE | GUI_INMENUMODE | GUI_SYSTEMMENUMODE | GUI_POPUPMENUMODE.
	cursorInteractiveGUI = 0x1e
)

var (
	getCursorInfo           = user32.NewProc("GetCursorInfo")
	loadCursor              = user32.NewProc("LoadCursorW")
	getPhysicalCursorPos    = user32.NewProc("GetPhysicalCursorPos")
	windowFromPhysicalPoint = user32.NewProc("WindowFromPhysicalPoint")
	getAncestor             = user32.NewProc("GetAncestor")
	physicalToLogicalPoint  = user32.NewProc("PhysicalToLogicalPointForPerMonitorDPI")
	postCursorMessage       = user32.NewProc("PostMessageW")
	postCursorThreadMessage = user32.NewProc("PostThreadMessageW")
	cursorSystemParameters  = user32.NewProc("SystemParametersInfoW")
	cursorKeyState          = user32.NewProc("GetAsyncKeyState")
	cursorMapVirtualKey     = user32.NewProc("MapVirtualKeyW")
)

type cursorPoint struct {
	x, y int32
}

type cursorInfo struct {
	size, flags uint32
	cursor      uintptr
	point       cursorPoint
}

// WindowFromPhysicalPoint takes POINT by value. The supported x64 host ABI
// passes its two signed LONGs as one 64-bit argument, not a pointer.
func (p cursorPoint) packed() uint64 {
	return uint64(uint32(p.x)) | uint64(uint32(p.y))<<32
}

// WM_NCHITTEST instead packs two signed 16-bit screen coordinates in LPARAM.
// If the desktop extends beyond that representable range, do nothing.
func (p cursorPoint) hitTestParam() (uintptr, bool) {
	if p.x < -32768 || p.x > 32767 || p.y < -32768 || p.y > 32767 {
		return 0, false
	}
	return uintptr(uint32(uint16(p.x)) | uint32(uint16(p.y))<<16), true
}

func cursorIsBusy(flags uint32, current, wait, starting uintptr) bool {
	return flags&cursorShowing != 0 && flags&cursorSuppressed == 0 &&
		current != 0 && (current == wait || current == starting)
}

func cursorGUIAllowsRefresh(info windows.GUIThreadInfo) bool {
	return info.Flags&cursorInteractiveGUI == 0 && info.Capture == 0 &&
		info.MenuOwner == 0 && info.MoveSize == 0
}

type startupCursorTarget struct {
	hwnd   uintptr
	thread uint32
	cursor uintptr
	point  cursorPoint
}

// Never target an owned popup, another Terminal instance, or a foreign child.
// GA_ROOT walks parents, not owner relationships.
func (s *session) cursorWindowThread(hwnd uintptr) uint32 {
	if hwnd == 0 || !s.valid() {
		return 0
	}
	visible, _, _ := isVisible.Call(hwnd)
	if visible == 0 {
		return 0
	}
	root, _, _ := getAncestor.Call(hwnd, cursorGARoot)
	if root != s.hwnd {
		return 0
	}
	var pid uint32
	thread, _, _ := getPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if thread == 0 || pid != s.pid {
		return 0
	}
	return uint32(thread)
}

// Snapshot the visible busy cursor and its actual target. A failed
// query is a refusal, never a reason to guess the HWND or client hit.
func (s *session) startupCursorSnapshot(wait, starting uintptr) (startupCursorTarget, string) {
	return s.startupCursorSnapshotMode(wait, starting, false)
}

func (s *session) startupCursorSnapshotMode(wait, starting uintptr, anyVisible bool) (startupCursorTarget, string) {
	var target startupCursorTarget
	if !s.valid() {
		return target, "private window unavailable"
	}
	hwnd, _, _ := foreground.Call()
	if hwnd != s.hwnd {
		return target, "private window not foreground"
	}
	info := cursorInfo{size: uint32(unsafe.Sizeof(cursorInfo{}))}
	ok, _, _ := getCursorInfo.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 || (!anyVisible && !cursorIsBusy(info.flags, info.cursor, wait, starting)) ||
		(anyVisible && (info.flags&cursorShowing == 0 || info.flags&cursorSuppressed != 0 || info.cursor == 0)) {
		if anyVisible {
			return target, "no visible cursor"
		}
		return target, "no visible system busy cursor"
	}
	target.cursor = info.cursor
	ok, _, _ = getPhysicalCursorPos.Call(uintptr(unsafe.Pointer(&target.point)))
	if ok == 0 {
		return target, "cursor position unavailable"
	}
	target.hwnd, _, _ = windowFromPhysicalPoint.Call(uintptr(target.point.packed()))
	target.thread = s.cursorWindowThread(target.hwnd)
	if target.thread == 0 {
		return target, "cursor outside verified window"
	}

	// Check both the foreground queue and the target queue: XAML can host
	// input in a child on another thread. Do not disturb interaction state.
	front := windows.GUIThreadInfo{Size: uint32(unsafe.Sizeof(windows.GUIThreadInfo{}))}
	if windows.GetGUIThreadInfo(0, &front) != nil ||
		uintptr(front.Active) != s.hwnd || !cursorGUIAllowsRefresh(front) {
		return target, "foreground interaction unavailable"
	}
	child := windows.GUIThreadInfo{Size: front.Size}
	if windows.GetGUIThreadInfo(target.thread, &child) != nil || !cursorGUIAllowsRefresh(child) {
		return target, "target interaction unavailable"
	}
	return target, ""
}

// Ask the actual window procedure, including custom nonclient handling.
// Use the receiver's DPI coordinate space, not the TUI's coordinate space.
func (s *session) cursorClientHit(hwnd uintptr, point cursorPoint) bool {
	if s.cursorWindowThread(hwnd) == 0 {
		return false
	}
	front, _, _ := foreground.Call()
	if front != s.hwnd {
		return false
	}
	ok, _, _ := physicalToLogicalPoint.Call(hwnd, uintptr(unsafe.Pointer(&point)))
	if ok == 0 {
		return false
	}
	param, valid := point.hitTestParam()
	if !valid {
		return false
	}
	var hit uintptr
	// SMTO_BLOCK | SMTO_ABORTIFHUNG | SMTO_ERRORONEXIT. No sleep: the
	// 50 ms limit is only a bound on each native hit-test query.
	ok, _, _ = sendTimeout.Call(hwnd, cursorWMNCHitTest, 0, param, 0x23, 50,
		uintptr(unsafe.Pointer(&hit)))
	return ok != 0 && hit == cursorHTClient
}

// One attempt, with no timers or retry. Validate again after synchronous
// hit testing, so a changed HWND, cursor, position or interaction is skipped.
func attemptStartupCursorRefresh(
	snapshot func() (startupCursorTarget, string),
	clientHit func(startupCursorTarget) bool,
	post func(startupCursorTarget) bool,
) string {
	first, reason := snapshot()
	if reason != "" {
		return reason
	}
	if !clientHit(first) {
		return "client hit not confirmed"
	}
	last, reason := snapshot()
	if reason != "" {
		return reason
	}
	if first != last {
		return "cursor target changed"
	}
	if !post(last) {
		return "message not queued"
	}
	return "message queued"
}

// Optional hiding and busy-image correction have independent outcomes. In
// particular, never query cursor visibility again after requesting a hide.
func queueStartupCursorActions(busy bool, hide, refresh func() string) string {
	hidden := hide()
	refreshed := "not busy"
	if busy {
		refreshed = refresh()
	}
	return "hide: " + hidden + "; refresh: " + refreshed
}

// Revalidate the target without requiring a visible cursor: Terminal may
// already have processed the optional hide message.
func (s *session) cursorTargetStillCurrent(target startupCursorTarget) bool {
	front, _, _ := foreground.Call()
	if front != s.hwnd || s.cursorWindowThread(target.hwnd) != target.thread {
		return false
	}
	var point cursorPoint
	ok, _, _ := getPhysicalCursorPos.Call(uintptr(unsafe.Pointer(&point)))
	if ok == 0 || point != target.point {
		return false
	}
	hwnd, _, _ := windowFromPhysicalPoint.Call(uintptr(point.packed()))
	if hwnd != target.hwnd {
		return false
	}
	info := windows.GUIThreadInfo{Size: uint32(unsafe.Sizeof(windows.GUIThreadInfo{}))}
	return windows.GetGUIThreadInfo(0, &info) == nil && uintptr(info.Active) == s.hwnd && cursorGUIAllowsRefresh(info) &&
		windows.GetGUIThreadInfo(target.thread, &info) == nil && cursorGUIAllowsRefresh(info)
}

// Terminal v1.25.3131.0 examines retrieved WM_KEYDOWN messages before
// dispatch. A thread message has no destination HWND. This is a pinned-host
// integration, not a public Terminal API. Never inject into global input.
func (s *session) hideStartupCursor(target startupCursorTarget) string {
	var enabled int32
	ok, _, _ := cursorSystemParameters.Call(0x1020, 0, uintptr(unsafe.Pointer(&enabled)), 0) // SPI_GETMOUSEVANISH
	if ok == 0 {
		return "preference unavailable"
	}
	if enabled == 0 {
		return "Mouse Vanish disabled"
	}
	const vk = 0x87 // VK_F24
	for _, key := range []uintptr{0x10, 0x11, 0x12, 0x5b, 0x5c, vk} {
		state, _, _ := cursorKeyState.Call(key)
		if state&0x8000 != 0 {
			return "modifier or F24 held"
		}
	}
	thread := s.cursorWindowThread(s.hwnd)
	if thread == 0 || thread != target.thread {
		return "different or unavailable GUI thread"
	}
	scan, _, _ := cursorMapVirtualKey.Call(vk, 0)
	if !s.cursorTargetStillCurrent(target) || s.cursorWindowThread(s.hwnd) != thread {
		return "target changed"
	}
	ok, _, _ = postCursorThreadMessage.Call(uintptr(thread), 0x0100, vk, 1|(scan&0xff)<<16)
	if ok == 0 {
		return "message not queued"
	}
	return "message queued"
}

// One bounded startup operation. The private Terminal owns visibility and
// cursor appearance. No retries, delays, global input or ongoing management.
func (s *session) initializeStartupCursor() string {
	if runtime.GOARCH != "amd64" {
		return "unsupported cursor ABI"
	}
	wait, _, _ := loadCursor.Call(0, cursorIDCWait)
	starting, _, _ := loadCursor.Call(0, cursorIDCStart)
	var outcomes string
	result := attemptStartupCursorRefresh(
		func() (startupCursorTarget, string) { return s.startupCursorSnapshotMode(wait, starting, true) },
		func(target startupCursorTarget) bool {
			return s.cursorClientHit(s.hwnd, target.point) && (target.hwnd == s.hwnd || s.cursorClientHit(target.hwnd, target.point))
		},
		func(target startupCursorTarget) bool {
			outcomes = queueStartupCursorActions(cursorIsBusy(cursorShowing, target.cursor, wait, starting),
				func() string { return s.hideStartupCursor(target) },
				func() string {
					if !s.cursorTargetStillCurrent(target) {
						return "target changed"
					}
					ok, _, _ := postCursorMessage.Call(target.hwnd, cursorWMSetCursor, target.hwnd, cursorRefreshParam)
					if ok == 0 {
						return "message not queued"
					}
					return "message queued"
				})
			return true // individual queue outcomes are reported separately
		},
	)
	if outcomes != "" {
		return outcomes
	}
	return result
}
