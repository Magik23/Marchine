//go:build windows

package config

import (
	"fmt"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

// DEV01 always uses an isolated directory, including its cache. A test may
// explicitly override the root with an absolute disposable directory.
func devRoot() (string, error) {
	if root := os.Getenv("MARCHINE_DEV_ROOT"); root != "" {
		if !filepath.IsAbs(root) {
			return "", fmt.Errorf("MARCHINE_DEV_ROOT must be absolute")
		}
		return root, nil
	}
	d := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(d) {
		return "", fmt.Errorf("LOCALAPPDATA is missing or not absolute")
	}
	return filepath.Join(d, "Marchine-dev"), nil
}
func platformConfigDir() (string, error) { d, e := devRoot(); return filepath.Join(d, "config"), e }
func platformCacheDir() (string, error)  { d, e := devRoot(); return filepath.Join(d, "cache"), e }
func windowsPaths() bool                 { return true }
func ReplaceFile(from, to string) error {
	a, e := windows.UTF16PtrFromString(from)
	if e != nil {
		return e
	}
	b, e := windows.UTF16PtrFromString(to)
	if e != nil {
		return e
	}
	return windows.MoveFileEx(a, b, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH)
}
