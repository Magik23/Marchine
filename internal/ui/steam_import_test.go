package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/magik23/marchine/internal/config"
)

func steamFixture(t *testing.T, root, id, name string, flags int) string {
	t.Helper()
	dir := filepath.Join(root, "steamapps")
	if err := os.MkdirAll(filepath.Join(dir, "common", "Game "+id), 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "appmanifest_"+id+".acf")
	data := fmt.Sprintf(`"AppState" { "appid" "%s" "name" "%s" "StateFlags" "%d" "installdir" "Game %s" }`, id, name, flags, id)
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSteamLibrariesAndDuplicates(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	steamFixture(t, root, "123", "One", 4)
	steamFixture(t, other, "456", "Two", 6)
	steamFixture(t, other, "789", "Not installed", 2)
	steamFixture(t, root, "228980", "Redistributables", 4)
	vdf := fmt.Sprintf(`"libraryfolders" { "0" { "path" %q "apps" { "123" "1" } } "1" { "path" %q } }`, root, other)
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0600); err != nil {
		t.Fatal(err)
	}
	dirs, err := steamLibraryDirs(root)
	if err != nil {
		t.Fatal(err)
	}
	rows, skipped, err := discoverSteamCandidates(dirs)
	if err != nil || len(rows) != 2 || skipped != 2 {
		t.Fatalf("rows=%+v skipped=%d err=%v", rows, skipped, err)
	}
	rows = finalizeImportCandidates(rows, []config.GameConfig{{Name: "Renamed", Command: "steam://run/123"}}, false)
	if rows[0].game.Name != "One" || !rows[0].duplicate || rows[0].selected || rows[1].game.Command != "steam://rungameid/456" || !rows[1].selected {
		t.Fatalf("unexpected preview: %+v", rows)
	}
}

func TestSteamURIValidation(t *testing.T) {
	for _, value := range []string{"steam://rungameid/0", "steam://rungameid/01", "steam://run/1?foo", "steam://run/1/2", "steam://open/settings", "https://example.org", "steam://run/4294967296"} {
		if _, ok := steamURI(value); ok {
			t.Fatalf("accepted %q", value)
		}
	}
	if uri, ok := steamURI("STEAM://RUN/123"); !ok || uri != "steam://rungameid/123" {
		t.Fatal(uri, ok)
	}
}

func TestSteamManifestMissingInstallAndMalformed(t *testing.T) {
	root := t.TempDir()
	path := steamFixture(t, root, "100", "Missing", 4)
	if err := os.RemoveAll(filepath.Join(root, "steamapps", "common", "Game 100")); err != nil {
		t.Fatal(err)
	}
	if _, ok := steamManifestCandidate(path); ok {
		t.Fatal("missing install accepted")
	}
	if err := os.WriteFile(path, []byte(`"AppState" { "name" "broken"`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := steamManifestCandidate(path); ok {
		t.Fatal("malformed manifest accepted")
	}
}
