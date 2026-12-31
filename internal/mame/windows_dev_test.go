//go:build windows

package mame

import (
	"bytes"
	"fmt"
	"github.com/magik23/marchine/internal/config"
	"os"
	"path/filepath"
	"testing"
)

// The test EXE can act as the MAME fixture without an external emulator,
// shell script, downloaded ROM or PowerShell dependency. It refuses each
// probe unless the executable's directory is also the working directory.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "-version", "-showconfig", "-listxml":
			if _, err := os.Stat("fixture-sentinel"); err != nil {
				os.Exit(9)
			}
			switch os.Args[1] {
			case "-version":
				fmt.Println("fixture-mame 0.289")
			case "-showconfig":
				fmt.Println("rompath roms")
			case "-listxml":
				fmt.Print(`<mame><machine name="fixture" runnable="yes"><description>Fixture Game</description><year>1985</year><manufacturer>Fixture</manufacturer><driver status="good"/></machine></mame>`)
			}
			os.Exit(0)
		}
	}
	os.Exit(m.Run())
}
func TestWindowsMAMEPortableDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "MAME with spaces")
	roms := filepath.Join(dir, "roms")
	if err := os.MkdirAll(roms, 0700); err != nil {
		t.Fatal(err)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "mame.exe")
	for path, data := range map[string][]byte{exe: binary, filepath.Join(dir, "fixture-sentinel"): {}, filepath.Join(roms, "fixture.zip"): {}} {
		if err = os.WriteFile(path, data, 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("MARCHINE_DEV_ROOT", t.TempDir())
	cfg := config.Default().Arcade
	cfg.MAMECommand = exe
	res, err := Load(cfg, true)
	if err != nil || len(res.Games) != 1 || res.MAMEVersion != "fixture-mame 0.289" {
		t.Fatalf("%+v %v", res, err)
	}
	if res.Games[0].WorkingDir != dir || len(res.ROMPaths) == 0 || res.ROMPaths[0] != roms {
		t.Fatalf("wrong portable paths: %+v", res)
	}
	cached, err := Load(cfg, false)
	if err != nil || !cached.FromCache || cached.Games[0].WorkingDir != dir {
		t.Fatalf("cache identity: %+v %v", cached, err)
	}

	// Seed both input identities while the fixture is available. Auto-detected
	// and explicit ROM paths are distinct cache scopes, even if the explicit
	// path happens to be one that automatic detection found.
	explicit := cfg
	explicit.ROMPaths = []string{roms}
	explicitCache, err := cachePath(explicit)
	if err != nil {
		t.Fatal(err)
	}
	cache, err := cachePath(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if explicitCache == cache {
		t.Fatal("auto and explicit inputs share a cache identity")
	}
	res, err = Load(explicit, true)
	if err != nil || len(res.Games) != 1 {
		t.Fatalf("explicit scan: %+v %v", res, err)
	}
	before, err := os.ReadFile(cache)
	if err != nil {
		t.Fatal(err)
	}
	beforeExplicit, err := os.ReadFile(explicitCache)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(roms, "fixture.zip")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(roms, "unrelated.zip"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct {
		cfg    config.ArcadeConfig
		path   string
		before []byte
	}{
		{cfg, cache, before},
		{explicit, explicitCache, beforeExplicit},
	} {
		fallback, err := Load(input.cfg, true)
		if err != nil || !fallback.FromCache || len(fallback.Games) != 1 || fallback.Games[0].ROM != "fixture" {
			t.Fatalf("unmatched refresh did not preserve scoped library: %+v %v", fallback, err)
		}
		after, err := os.ReadFile(input.path)
		if err != nil || !bytes.Equal(input.before, after) {
			t.Fatalf("unmatched refresh modified cache: %v", err)
		}
	}
}
