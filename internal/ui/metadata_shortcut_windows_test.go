//go:build windows

package ui

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/magik23/marchine/internal/config"
)

func TestMetadataWindowsNativeShortcut(t *testing.T) {
	root := filepath.Join(t.TempDir(), "a", "b", "c", "Out Zone")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "actual.exe")
	if err := os.WriteFile(target, []byte("not an executable; metadata must not launch it"), 0600); err != nil {
		t.Fatal(err)
	}
	shortcut := filepath.Join(t.TempDir(), "OutZone.lnk")
	// Fixture created by Windows itself. PowerShell is test-only, never
	// called by the application metadata resolver.
	t.Setenv("MARCHINE_TEST_LINK", shortcut)
	t.Setenv("MARCHINE_TEST_TARGET", target)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		`$ErrorActionPreference='Stop'; $s=(New-Object -ComObject WScript.Shell).CreateShortcut($env:MARCHINE_TEST_LINK); $s.TargetPath=$env:MARCHINE_TEST_TARGET; $s.Save()`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create shortcut fixture: %v %s", err, out)
	}
	got, args, ok := metadataShortcutTarget(shortcut)
	// The Shell can expand an 8.3 path or return another spelling of the
	// same file. Check the file identity, not the string representation.
	if !ok || args != "" {
		t.Fatalf("unexpected stored target %q, %q, %t", got, args, ok)
	}
	gotInfo, gotErr := os.Stat(got)
	wantInfo, wantErr := os.Stat(target)
	if gotErr != nil || wantErr != nil || !os.SameFile(gotInfo, wantInfo) {
		t.Fatalf("shortcut target %q is not expected file %q (got error: %v; expected error: %v)", got, target, gotErr, wantErr)
	}
	g := config.GameConfig{ID: "test", Name: "OutZone", Command: shortcut}
	if req := gameMetadataRequest(g); req.Ref != "" || req.Title != "OutZone" || req.FallbackTitle != "Out Zone" {
		t.Fatalf("shortcut folder title missing: %+v", req)
	}
	data, _ := json.Marshal(map[string]any{"gameId": "101", "rootGameId": "101", "name": "Out Zone",
		"playTasks": []map[string]any{{"type": "FileTask", "isPrimary": true, "path": "actual.exe"}}})
	if err := os.WriteFile(filepath.Join(root, "goggame-101.info"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if req := gameMetadataRequest(g); req.Ref != "gog:101" || req.Title != "Out Zone" || !req.AllowMissingRefTitle {
		t.Fatalf("GOG shortcut manifest missing: %+v", req)
	}
}
