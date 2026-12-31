package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAuditRevisionRejectsStaleAndExternalWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	a, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	a.Games = []GameConfig{{Name: "First", Command: "game.exe"}}
	if err := SaveChecked(path, &a); err != nil {
		t.Fatal(err)
	}
	b.Theme = "amber"
	if err := SaveChecked(path, &b); err == nil {
		t.Fatal("stale create overwrote first save")
	}
	a.Theme = "green"
	if err := SaveChecked(path, &a); err != nil {
		t.Fatal("revision not advanced:", err)
	}
	saved, err := Load(path)
	if err != nil || len(saved.Games) != 1 || saved.Theme != "green" {
		t.Fatalf("%+v %v", saved, err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(raw, []byte("\n# external edit\n")...), 0600); err != nil {
		t.Fatal(err)
	}
	if err := SaveChecked(path, &a); err == nil {
		t.Fatal("external edit overwritten")
	}
}

func TestAuditLiteralInvocationRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	t.Setenv("MARCHINE_TEST_VALUE", "EXPANDED")
	c := Default()
	c.Games = []GameConfig{{Name: "Literal", Command: "game-$MARCHINE_TEST_VALUE.exe", Args: []string{"", "price=$5", "$MARCHINE_TEST_VALUE", "${MARCHINE_UNKNOWN}"}, WorkingDir: "dir-$MARCHINE_TEST_VALUE"}}
	if err := SaveChecked(path, &c); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MARCHINE_TEST_VALUE", "CHANGED")
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.Games, c.Games) {
		t.Fatalf("literal values changed: %+v", loaded.Games)
	}
}

func TestAuditLegacyExpansionAndFailedSaveIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	t.Setenv("MARCHINE_TEST_VALUE", "legacy")
	if err := os.WriteFile(path, []byte(`[[games]]
name = "Game"
command = "$MARCHINE_TEST_VALUE"
args = ["price=$5"]
`), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil || len(c.Games) != 1 || c.Games[0].Command != "legacy" || c.Games[0].Args[0] != "price=$5" {
		t.Fatalf("%+v %v", c, err)
	}
	c.Games[0].ID = ""
	before := c.Clone()
	if err := SaveChecked(filepath.Join(path, "blocked.toml"), &c); err == nil {
		t.Fatal("save should fail")
	}
	if !reflect.DeepEqual(c, before) {
		t.Fatal("failed save mutated caller")
	}
	if err := SaveChecked(path, &c); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "literal_paths = true") {
		t.Fatalf("%s %v", raw, err)
	}
}
