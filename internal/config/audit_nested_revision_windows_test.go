//go:build windows

package config

import (
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestAuditNestedConfigRevisionThroughShortPathAlias(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wide, err := windows.UTF16PtrFromString(root)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]uint16, 32768)
	n, err := windows.GetShortPathName(wide, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) >= len(buf) {
		t.Skipf("short path alias unavailable: %v", err)
	}
	short := windows.UTF16ToString(buf[:n])
	brief := filepath.Join(short, "new folder", "config.toml")
	full := filepath.Join(root, "new folder", "config.toml")

	before, err := CanonicalPath(brief)
	if err != nil {
		t.Fatal(err)
	}
	want, err := CanonicalPath(full)
	if err != nil || !sameConfigPath(before, want) {
		t.Fatalf("alias differs before creation: %q != %q (%v)", before, want, err)
	}
	cfg, err := Load(brief)
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveChecked(brief, &cfg); err != nil {
		t.Fatalf("first save: %v", err)
	}
	cfg.Theme = "amber"
	if err := SaveChecked(full, &cfg); err != nil {
		t.Fatalf("second save through the long path: %v", err)
	}
}
