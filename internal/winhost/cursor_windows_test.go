//go:build windows

// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestStartupCursorNativeABI(t *testing.T) {
	if unsafe.Sizeof(cursorPoint{}) != 8 {
		t.Fatal("POINT must contain two signed 32-bit LONGs")
	}
	if runtime.GOARCH == "amd64" {
		if unsafe.Sizeof(cursorInfo{}) != 24 || unsafe.Offsetof(cursorInfo{}.point) != 16 {
			t.Fatal("incorrect x64 CURSORINFO layout")
		}
		if unsafe.Sizeof(windows.GUIThreadInfo{}) != 72 {
			t.Fatal("incorrect x64 GUITHREADINFO layout")
		}
	}
	if got := (cursorPoint{x: -1, y: -2}).packed(); got != 0xfffffffeffffffff {
		t.Fatalf("POINT encoding: %#x", got)
	}
	if got, ok := (cursorPoint{x: -32768, y: 32767}).hitTestParam(); !ok || got != 0x7fff8000 {
		t.Fatalf("hit-test parameter: %#x, %t", got, ok)
	}
	for _, point := range []cursorPoint{{x: -32769}, {x: 32768}, {y: -32769}, {y: 32768}} {
		if _, ok := point.hitTestParam(); ok {
			t.Fatalf("unrepresentable hit-test coordinate accepted: %+v", point)
		}
	}
	if cursorRefreshParam != 0x02000001 {
		t.Fatal("incorrect WM_SETCURSOR hit/message encoding")
	}
}

func TestStartupCursorEligibility(t *testing.T) {
	for _, tc := range []struct {
		name           string
		flags          uint32
		current        uintptr
		wait, starting uintptr
		want           bool
	}{
		{"wait", cursorShowing, 1, 1, 2, true},
		{"starting", cursorShowing, 2, 1, 2, true},
		{"normal", cursorShowing, 3, 1, 2, false},
		{"hidden", 0, 1, 1, 2, false},
		{"suppressed", cursorShowing | cursorSuppressed, 1, 1, 2, false},
		{"null", cursorShowing, 0, 0, 0, false},
		{"one resource unavailable", cursorShowing, 2, 0, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cursorIsBusy(tc.flags, tc.current, tc.wait, tc.starting); got != tc.want {
				t.Fatalf("busy eligibility = %t, want %t", got, tc.want)
			}
		})
	}
	if !cursorGUIAllowsRefresh(windows.GUIThreadInfo{Flags: 1}) {
		t.Fatal("normal blinking caret must not block cursor refresh")
	}
	for _, info := range []windows.GUIThreadInfo{
		{Flags: 2}, {Flags: 4}, {Flags: 8}, {Flags: 16},
		{Capture: 1}, {MenuOwner: 1}, {MoveSize: 1},
	} {
		if cursorGUIAllowsRefresh(info) {
			t.Fatalf("interactive GUI state accepted: %+v", info)
		}
	}
	var noSession *session
	if target, reason := noSession.startupCursorSnapshotMode(1, 2, true); target.hwnd != 0 || reason == "" {
		t.Fatal("unverified native session must refuse refresh")
	}
}

func TestStartupCursorAttempt(t *testing.T) {
	first := startupCursorTarget{hwnd: 10, thread: 20, cursor: 30, point: cursorPoint{x: -40, y: 50}}
	moved := first
	moved.point.x++
	otherWindow := first
	otherWindow.hwnd++
	otherThread := first
	otherThread.thread++
	otherCursor := first
	otherCursor.cursor++
	for _, tc := range []struct {
		name, initialReason, finalReason string
		final                            startupCursorTarget
		client, queued                   bool
		want                             string
		probes, hits, posts              int
	}{
		{"success", "", "", first, true, true, "message queued", 2, 1, 1},
		{"post refused", "", "", first, true, false, "message not queued", 2, 1, 1},
		{"invalid session", "private window unavailable", "", first, true, true, "private window unavailable", 1, 0, 0},
		{"outside", "cursor outside verified window", "", first, true, true, "cursor outside verified window", 1, 0, 0},
		{"not busy", "no visible system busy cursor", "", first, true, true, "no visible system busy cursor", 1, 0, 0},
		{"nonclient or timeout", "", "", first, false, true, "client hit not confirmed", 1, 1, 0},
		{"focus lost", "", "private window not foreground", first, true, true, "private window not foreground", 2, 1, 0},
		{"captured", "", "target interaction unavailable", first, true, true, "target interaction unavailable", 2, 1, 0},
		{"moved", "", "", moved, true, true, "cursor target changed", 2, 1, 0},
		{"other HWND", "", "", otherWindow, true, true, "cursor target changed", 2, 1, 0},
		{"other thread", "", "", otherThread, true, true, "cursor target changed", 2, 1, 0},
		{"other cursor", "", "", otherCursor, true, true, "cursor target changed", 2, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probes, hits, posts := 0, 0, 0
			got := attemptStartupCursorRefresh(
				func() (startupCursorTarget, string) {
					probes++
					if probes == 1 {
						return first, tc.initialReason
					}
					return tc.final, tc.finalReason
				},
				func(target startupCursorTarget) bool {
					hits++
					if target != first {
						t.Fatal("hit test used unexpected target")
					}
					return tc.client
				},
				func(target startupCursorTarget) bool {
					posts++
					if target != first {
						t.Fatal("posted to changed target")
					}
					return tc.queued
				},
			)
			if got != tc.want || probes != tc.probes || hits != tc.hits || posts != tc.posts {
				t.Fatalf("got %q, %d probes/%d hits/%d posts; want %q, %d/%d/%d",
					got, probes, hits, posts, tc.want, tc.probes, tc.hits, tc.posts)
			}
		})
	}
}

func TestStartupCursorIndependentActions(t *testing.T) {
	for _, hideResult := range []string{"message queued", "message not queued", "Mouse Vanish disabled", "preference unavailable", "modifier or F24 held", "different or unavailable GUI thread"} {
		for _, busy := range []bool{false, true} {
			calls := ""
			got := queueStartupCursorActions(busy, func() string { calls += "H"; return hideResult }, func() string { calls += "R"; return "message queued" })
			wantCalls, wantRefresh := "H", "not busy"
			if busy {
				wantCalls, wantRefresh = "HR", "message queued"
			}
			if calls != wantCalls || got != "hide: "+hideResult+"; refresh: "+wantRefresh {
				t.Fatalf("busy=%t hide=%q: calls=%q result=%q", busy, hideResult, calls, got)
			}
		}
	}
}
