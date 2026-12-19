//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestMain(m *testing.M) {
	root, err := os.MkdirTemp("", "marchine-dev-tests-")
	if err != nil {
		panic(err)
	}
	os.Setenv("MARCHINE_DEV_ROOT", root)
	n := m.Run()
	os.RemoveAll(root)
	os.Exit(n)
}
func TestWindowsArgumentRoundTrip(t *testing.T) {
	want := []string{`C:\Games\ROMs\Game.zip`, `C:\Program Files\Game\data\`, "", `literal"quote`, `\\server\share`}
	got, err := parseGameArguments(formatGameArguments(want))
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%q %v vs %q", got, err, want)
	}
	got, err = parseGameArguments(`"C:\My Games\game.exe" C:\ROMs\game.zip`)
	if err != nil || len(got) != 2 || got[1] != `C:\ROMs\game.zip` {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := parseGameArguments(`"bad`); err == nil {
		t.Fatal("unbalanced quote accepted")
	}
}
func TestWindowsEXEImportOnly(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"Game 1.EXE", "Game 2.exe", "Bad.lnk", "Ignore.desktop", "script.bat"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("fixture only"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	rows, skipped, err := discoverImportCandidates(dir, nil)
	if err != nil || len(rows) != 2 || skipped != 3 || rows[0].game.WorkingDir != dir {
		t.Fatalf("%+v %d %v", rows, skipped, err)
	}
}
