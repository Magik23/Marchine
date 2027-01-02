//go:build windows

// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// STARTF_FORCEOFFFEEDBACK belongs to STARTUPINFO.dwFlags. Passing 0x80
// in SysProcAttr.CreationFlags would instead select HIGH_PRIORITY_CLASS.
const startfForceOffFeedback = 0x00000080

// Only for fully resolved executables with null stdio. Go 1.26's os/exec
// cannot pass arbitrary STARTUPINFO flags. Keep its explicit application
// path, argument escaping, no-console policy and restricted handle list.
func startExecutable(path string, argv []string, dir string, env *uint16) (windows.Handle, error) {
	if !filepath.IsAbs(path) || len(argv) == 0 {
		return 0, windows.ERROR_INVALID_PARAMETER
	}
	app, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	line, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(argv))
	if err != nil {
		return 0, err
	}
	cwd, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}

	// Inherit only these three NUL handles, even if other goroutines are
	// starting processes. Release the parent's copies before any wait.
	var std [3]windows.Handle
	sa := windows.SecurityAttributes{Length: uint32(unsafe.Sizeof(windows.SecurityAttributes{})), InheritHandle: 1}
	nul, _ := windows.UTF16PtrFromString(os.DevNull)
	for i, access := range [...]uint32{windows.GENERIC_READ, windows.GENERIC_WRITE, windows.GENERIC_WRITE} {
		std[i], err = windows.CreateFile(nul, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, &sa, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			return 0, err
		}
		defer windows.CloseHandle(std[i])
	}
	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return 0, err
	}
	defer attrs.Delete()
	if err := attrs.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(&std[0]), unsafe.Sizeof(std)); err != nil {
		return 0, err
	}
	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags = windows.STARTF_USESTDHANDLES | startfForceOffFeedback
	si.StdInput, si.StdOutput, si.StdErr = std[0], std[1], std[2]
	si.ProcThreadAttributeList = attrs.List()
	var pi windows.ProcessInformation
	const flags = windows.CREATE_NO_WINDOW | windows.CREATE_UNICODE_ENVIRONMENT | windows.EXTENDED_STARTUPINFO_PRESENT
	if err := windows.CreateProcess(app, line, nil, nil, true, flags, env, cwd, &si.StartupInfo, &pi); err != nil {
		return 0, &os.PathError{Op: "fork/exec", Path: path, Err: err}
	}
	windows.CloseHandle(pi.Thread)
	return pi.Process, nil
}

// RunGame waits for the same direct child as cmd.Run. Never retry a launch
// after process creation or wait on a detached storefront's descendants.
func RunGame(path string, argv []string, dir string) error {
	process, err := startExecutable(path, argv, dir, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(process)
	if _, err := windows.WaitForSingleObject(process, windows.INFINITE); err != nil {
		return err
	}
	var code uint32
	if err := windows.GetExitCodeProcess(process, &code); err != nil {
		return err
	}
	if code >= 1<<16 {
		return fmt.Errorf("exit status 0x%x", code)
	}
	if code != 0 {
		return fmt.Errorf("exit status %d", code)
	}
	return nil
}

// TryStartSteam forwards a recognized handler's arguments without waiting
// for Steam to exit. An empty argv selects the Shell fallback. Log only
// the route, never the game ID, paths or arguments.
func TryStartSteam(argv []string) bool {
	started := false
	if len(argv) > 0 {
		process, err := startExecutable(argv[0], argv, filepath.Dir(argv[0]), nil)
		if err == nil {
			windows.CloseHandle(process)
			started = true
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if active != nil {
		route := "ShellExecute"
		if started {
			route = "direct with feedback suppressed"
		}
		active.log("Steam handoff: %s", route)
	}
	return started
}
