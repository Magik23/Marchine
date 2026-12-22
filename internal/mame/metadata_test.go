package mame

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBundledCategoryMetadata(t *testing.T) {
	categories, source, warning, err := loadCategoryMetadata("")
	if err != nil || source != bundledCatVerSource || warning != "" || len(categories) < 10000 {
		t.Fatalf("bundled metadata: %d %q %q %v", len(categories), source, warning, err)
	}
	for rom, want := range map[string]string{"sf2": "FIGHTING", "ddonpach": "SHMUPS", "pacman": "MAZE"} {
		if got := BrowseCategory(categories[rom], rom); got != want {
			t.Errorf("%s: %s, want %s (raw %s)", rom, got, want, categories[rom])
		}
	}
	path := filepath.Join(t.TempDir(), "catver.ini")
	if err := os.WriteFile(path, []byte("[Category]\nsf2=Test override\n"), 0600); err != nil {
		t.Fatal(err)
	}
	categories, source, warning, err = loadCategoryMetadata(path)
	if err != nil || source != path || warning != "" || categories["sf2"] != "Test override" || BrowseCategory(categories["ddonpach"], "DoDonPachi") != "SHMUPS" {
		t.Fatal("external override failed")
	}
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	categories, source, warning, err = loadCategoryMetadata(path)
	if err != nil || source != bundledCatVerSource || warning == "" || len(categories) < 10000 {
		t.Fatal("invalid override fallback failed")
	}
}
