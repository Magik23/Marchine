//go:build windows

// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"flag"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/magik23/marchine/internal/winhost"
	"golang.org/x/sys/windows"
)

// Built with -H=windowsgui: desktop / pinned launch never opens a console.
func main() {
	demo := flag.Bool("demo", false, "launch the demo")
	flag.Parse()
	self, err := os.Executable()
	if err == nil {
		err = winhost.LaunchDesktop(filepath.Join(filepath.Dir(self), "marchine.exe"), "", *demo)
	}
	if err != nil {
		msg, _ := windows.UTF16PtrFromString(err.Error())
		title, _ := windows.UTF16PtrFromString("Marchine")
		windows.NewLazySystemDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
		os.Exit(1)
	}
}
