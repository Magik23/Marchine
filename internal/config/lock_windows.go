//go:build windows

package config

import (
	"golang.org/x/sys/windows"
	"os"
)

// The persistent empty lock file is never removed: deleting a lock path while
// another process opens it would create two independent locks. Closing the
// handle releases the OS lock even after a crash.
func lockConfig(f *os.File) (func(), error) {
	var ov windows.Overlapped
	h := windows.Handle(f.Fd())
	err := windows.LockFileEx(h, windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &ov)
	return func() { _ = windows.UnlockFileEx(h, 0, 1, 0, &ov) }, err
}
