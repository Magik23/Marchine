package mame

import (
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/library"
	"path/filepath"
	"testing"
)

func TestAuditCacheIsolation(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", filepath.Join(d, "cache"))
	t.Setenv("MARCHINE_DEV_ROOT", filepath.Join(d, "dev"))
	cfg := config.ArcadeConfig{Enabled: true, MAMECommand: filepath.Join(d, "missing"), ROMPaths: []string{filepath.Join(d, "roms-a")}}
	a, b := filepath.Join(d, "a.toml"), filepath.Join(d, "b.toml")
	cache, err := cachePath(cfg, a)
	if err != nil {
		t.Fatal(err)
	}
	other, err := cachePath(cfg, b)
	if err != nil || other == cache {
		t.Fatalf("cache scope collision: %s %v", other, err)
	}
	fixture := Result{Games: []library.Game{{ID: "mame:a", ROM: "a", Source: library.SourceArcade}}, ROMPaths: cfg.ROMPaths}
	if err := writeCache(cache, fixture); err != nil {
		t.Fatal(err)
	}
	got, err := Load(cfg, false, a)
	if err != nil || !got.FromCache || len(got.Games) != 1 {
		t.Fatalf("same config failed: %+v %v", got, err)
	}
	got, err = Load(cfg, false, b)
	if err != nil || got.FromCache || len(got.Games) != 0 {
		t.Fatalf("cross-config cache: %+v %v", got, err)
	}
	cfg.ROMPaths = []string{filepath.Join(d, "roms-b")}
	got, err = Load(cfg, false, a)
	if err != nil || got.FromCache || len(got.Games) != 0 {
		t.Fatalf("cross-input cache: %+v %v", got, err)
	}
}

func TestAuditInvalidCacheRowsRejected(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cache.json")
	if err := writeCache(p, Result{Games: []library.Game{{ID: "mame:a", ROM: "a", Source: library.SourceGames, Command: "unexpected.exe"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := readCache(p); err == nil {
		t.Fatal("invalid cache row accepted")
	}
}
