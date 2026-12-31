package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAuditNestedConfigRevisionStableThroughCreation(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "new parent", "nested", "config.toml")

	before, err := CanonicalPath(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := SaveChecked(path, &cfg); err != nil {
		t.Fatalf("first save: %v", err)
	}

	after, err := CanonicalPath(path)
	if err != nil || !sameConfigPath(before, after) {
		t.Fatalf("identity changed after creation: before=%q after=%q err=%v", before, after, err)
	}
	cfg.Theme = "amber"
	if err := SaveChecked(path, &cfg); err != nil {
		t.Fatalf("second save: %v", err)
	}
	saved, err := Load(path)
	if err != nil || saved.Theme != "amber" {
		t.Fatalf("second save not persisted: %+v %v", saved, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := SaveChecked(path, &cfg); err == nil {
		t.Fatal("external deletion was silently overwritten")
	}
}
