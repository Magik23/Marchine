package mame

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/magik23/marchine/internal/library"
)

func TestBundledCategoryMetadata(t *testing.T) {
	if len(bundledCatVer) == 0 {
		t.Skip("local-only build")
	}
	s, err := loadCategoryMetadata("")
	if err != nil || s.source != bundledCatVerSource || s.warning != "" || len(s.labels) < 10000 || len(s.bundleSHA) != 64 {
		t.Fatalf("bundled metadata: %d %q %q %v", len(s.labels), s.source, s.warning, err)
	}
	for rom, want := range map[string]string{"sf2": "FIGHTING", "ddonpach": "SHMUPS", "pacman": "MAZE", "contra": "RUN&GUN", "mslug": "RUN&GUN", "galaga": "SHMUPS", "starwars": "SHOOTER"} {
		raw, source := s.lookup(rom)
		got, _ := classifyArcade(raw, rom, "", rom)
		if got != want || source != "bundled" {
			t.Errorf("%s: %s, want %s (raw %s)", rom, got, want, raw)
		}
	}
}

func TestCategorySnapshotExternalAndFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catver.ini")
	if err := os.WriteFile(path, []byte("[Category]\nsf2=Test override\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := loadCategoryMetadata(path)
	raw, source := s.lookup("sf2")
	if err != nil || s.source != path || s.warning != "" || raw != "Test override" || source != "external" || len(s.externalSHA) != 64 {
		t.Fatal("external override failed", err)
	}
	if len(bundledCatVer) != 0 {
		raw, source = s.lookup("ddonpach")
		if got, _ := classifyArcade(raw, "ddonpach", "", "DoDonPachi"); got != "SHMUPS" || source != "bundled" {
			t.Fatal("bundled fallback failed")
		}
	}
	if err := os.WriteFile(path, []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err = loadCategoryMetadata(path)
	if err != nil || s.warning == "" || s.externalSHA != "" {
		t.Fatal("invalid override fallback failed", err)
	}
	if len(bundledCatVer) != 0 && (s.source != bundledCatVerSource || len(s.labels) < 10000) {
		t.Fatal("invalid external lost bundle")
	}
}

func TestClassificationRevisionReclassifiesRawWithoutExternalProbe(t *testing.T) {
	games := []library.Game{
		{ROM: "contra", Name: "Contra", RawCategory: "Platform / Shooter Scrolling", Category: "PLATFORM", RawCategorySource: "external"},
		{ROM: "dx7", Name: "DX7", RawCategory: "Musical Instrument / Synthesizer", Category: "RHYTHM"},
		{ROM: "sf2", Name: "Street Fighter II", RawCategory: "Sports / Soccer", Category: "SPORTS"},
	}
	reclassifyCachedCategories(games, 0)
	if games[0].Category != "RUN&GUN" || games[0].RawCategorySource != "external" || games[1].Category != unknownCategory || !games[1].NonArcade || games[2].Category != "SPORTS" {
		t.Fatalf("bad reclassification: %#v", games)
	}
	c := (Result{Games: games}).CategoryCoverage()
	if c.External != 1 || c.Legacy != 2 || c.Uncategorized != 1 || c.Missing != 0 {
		t.Fatal(c)
	}
}

func TestLocalOnlyCategoryInput(t *testing.T) {
	original := bundledCatVer
	bundledCatVer = nil
	t.Cleanup(func() { bundledCatVer = original })
	s, err := loadCategoryMetadata("")
	if err != nil || s.source != "" || s.warning != "" || len(s.labels) != 0 {
		t.Fatalf("metadata must be optional: %+v %v", s, err)
	}
	if got, excluded := classifyArcade("", "newgame", "", "New game"); got != unknownCategory || excluded {
		t.Fatalf("unknown game hidden or misclassified: %s %t", got, excluded)
	}
	path := filepath.Join(t.TempDir(), "catver.ini")
	if err := os.WriteFile(path, []byte("[Category]\ncontra=Platform / Shooter Scrolling\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s, err = loadCategoryMetadata(path)
	raw, source := s.lookup("contra")
	if err != nil || source != "external" || s.bundleSHA != "" {
		t.Fatalf("local-only provider failed: %+v %v", s, err)
	}
	if got, _ := classifyArcade(raw, "contra", "", "Contra"); got != "RUN&GUN" {
		t.Fatal(got)
	}
}
