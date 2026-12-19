//go:build windows

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsDevStorageAndReplace(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MARCHINE_DEV_ROOT", root)
	p, e := ConfigPath()
	if e != nil || p != filepath.Join(root, "config", "config.toml") {
		t.Fatalf("%q %v", p, e)
	}
	d, e := CacheDir()
	if e != nil || d != filepath.Join(root, "cache") {
		t.Fatalf("%q %v", d, e)
	}
	cfg := Default()
	if e = Save(p, cfg); e != nil {
		t.Fatal(e)
	}
	cfg.Theme = "amber"
	if e = Save(p, cfg); e != nil {
		t.Fatal(e)
	}
	saved, e := Load(p)
	if e != nil || saved.Theme != "amber" {
		t.Fatalf("%+v %v", saved, e)
	}
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	if got := ExpandPath(`~\Games`); got != filepath.Join(home, "Games") {
		t.Fatalf("%s", got)
	}
	if _, e = os.Stat(p); e != nil {
		t.Fatal(e)
	}
}
