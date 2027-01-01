//go:build !windows

package ui

import "path/filepath"

func metadataLocalPath(path string) bool { return filepath.IsAbs(path) }

func metadataShortcutTarget(string) (string, string, bool) { return "", "", false }
