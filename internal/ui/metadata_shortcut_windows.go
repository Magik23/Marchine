//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Metadata discovery must not resolve a missing/moved link through the Shell,
// contact a network share, invoke its target, or rewrite the shortcut.
func metadataLocalPath(path string) bool {
	volume := filepath.VolumeName(path)
	if !filepath.IsAbs(path) || len(volume) != 2 || volume[1] != ':' {
		return false
	}
	root, err := windows.UTF16PtrFromString(volume + `\`)
	if err != nil {
		return false
	}
	switch windows.GetDriveType(root) {
	case 2, 3, 5, 6: // removable, fixed, CD-ROM, RAM disk
		return true
	}
	return false
}

// COM is used only to read the stored path and arguments, not IShellLink.Resolve.
// No COM dependency or PowerShell child process is needed by the launcher.
var metadataCoCreate = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")

type metadataCOMObject struct {
	vtable *[21]uintptr
}

func (p *metadataCOMObject) release() {
	syscall.SyscallN(p.vtable[2], uintptr(unsafe.Pointer(p)))
}

func metadataShortcutTarget(path string) (string, string, bool) {
	if !metadataLocalPath(path) || !strings.EqualFold(filepath.Ext(path), ".lnk") {
		return "", "", false
	}
	if st, err := os.Stat(path); err != nil || !st.Mode().IsRegular() || st.Size() > 1024*1024 {
		return "", "", false
	}
	// Share the existing Shell Link header check. The import behavior is unchanged.
	if _, ok := windowsShortcutCandidate(path); !ok {
		return "", "", false
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED)
	if err == nil || err == syscall.Errno(1) { // S_OK / S_FALSE
		defer windows.CoUninitialize()
	} else {
		return "", "", false
	}
	clsid, err := windows.GUIDFromString("{00021401-0000-0000-C000-000000000046}") // ShellLink
	if err != nil {
		return "", "", false
	}
	iid, err := windows.GUIDFromString("{000214F9-0000-0000-C000-000000000046}") // IShellLinkW
	if err != nil {
		return "", "", false
	}
	var link *metadataCOMObject
	hr, _, _ := metadataCoCreate.Call(uintptr(unsafe.Pointer(&clsid)), 0,
		windows.CLSCTX_INPROC_SERVER, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&link)))
	if hr != 0 || link == nil {
		return "", "", false
	}
	defer link.release()
	persistIID, err := windows.GUIDFromString("{0000010B-0000-0000-C000-000000000046}") // IPersistFile
	if err != nil {
		return "", "", false
	}
	var persist *metadataCOMObject
	hr, _, _ = syscall.SyscallN(link.vtable[0], uintptr(unsafe.Pointer(link)),
		uintptr(unsafe.Pointer(&persistIID)), uintptr(unsafe.Pointer(&persist)))
	if hr != 0 || persist == nil {
		return "", "", false
	}
	defer persist.release()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", "", false
	}
	// IPersistFile.Load(STGM_READ).
	hr, _, _ = syscall.SyscallN(persist.vtable[5], uintptr(unsafe.Pointer(persist)),
		uintptr(unsafe.Pointer(name)), 0)
	if hr != 0 {
		return "", "", false
	}
	var target [260]uint16
	// IShellLinkW.GetPath(SLGP_RAWPATH); no search or link resolution.
	hr, _, _ = syscall.SyscallN(link.vtable[3], uintptr(unsafe.Pointer(link)),
		uintptr(unsafe.Pointer(&target[0])), uintptr(len(target)), 0, 4)
	if hr != 0 || target[0] == 0 || target[len(target)-2] != 0 || target[len(target)-1] != 0 {
		return "", "", false
	}
	var args [32768]uint16
	hr, _, _ = syscall.SyscallN(link.vtable[10], uintptr(unsafe.Pointer(link)),
		uintptr(unsafe.Pointer(&args[0])), uintptr(len(args)))
	if hr != 0 || args[len(args)-2] != 0 || args[len(args)-1] != 0 {
		return "", "", false
	}
	raw := windows.UTF16ToString(target[:])
	if strings.Contains(raw, "%") {
		src, e := windows.UTF16PtrFromString(raw)
		if e != nil {
			return "", "", false
		}
		var expanded [32768]uint16
		n, e := windows.ExpandEnvironmentStrings(src, &expanded[0], uint32(len(expanded)))
		if e != nil || n == 0 || n > uint32(len(expanded)) {
			return "", "", false
		}
		raw = windows.UTF16ToString(expanded[:])
	}
	if !metadataLocalPath(raw) || strings.EqualFold(filepath.Ext(raw), ".lnk") {
		return "", "", false
	}
	return raw, windows.UTF16ToString(args[:]), true
}
