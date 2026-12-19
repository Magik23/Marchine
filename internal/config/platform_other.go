//go:build !windows

package config

import (
	"os"
	"path/filepath"
)

func platformConfigDir() (string, error) {
	d, e := os.UserConfigDir()
	return filepath.Join(d, "marchine"), e
}
func platformCacheDir() (string, error) {
	d, e := os.UserCacheDir()
	return filepath.Join(d, "marchine"), e
}
func windowsPaths() bool                { return false }
func ReplaceFile(from, to string) error { return os.Rename(from, to) }
