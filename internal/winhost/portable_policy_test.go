// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableHostPolicy(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "packaging", "windows", "portable-terminal-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]any{
		"defaultProfile":              ProfileID,
		"launchMode":                  "fullscreen",
		"centerOnLaunch":              true,
		"initialPosition":             "0,0",
		"initialCols":                 float64(launchCols),
		"initialRows":                 float64(launchRows),
		"alwaysShowTabs":              false,
		"showTabsInTitlebar":          false,
		"showTerminalTitleInTitlebar": true,
		"windowingBehavior":           "useNew",
		"firstWindowPreference":       "defaultProfile",
		"alwaysOnTop":                 false,
	} {
		if cfg[k] != want {
			t.Errorf("host setting %s = %v, expected %v", k, cfg[k], want)
		}
	}
	profiles := cfg["profiles"].(map[string]any)
	defaults := profiles["defaults"].(map[string]any)
	for k, want := range map[string]any{
		"padding":                  "8, 0, 8, 8",
		"opacity":                  float64(100),
		"useAcrylic":               false,
		"scrollbarState":           "hidden",
		"suppressApplicationTitle": true,
	} {
		if defaults[k] != want {
			t.Errorf("profile default %s = %v, expected %v", k, defaults[k], want)
		}
	}
	font := defaults["font"].(map[string]any)
	if font["size"] != float64(launchProfiles[0].Font) {
		t.Error("default font does not match preferred launch tier")
	}
	disabled := map[string]bool{}
	f11Bound := false
	for _, binding := range cfg["keybindings"].([]any) {
		b := binding.(map[string]any)
		if b["id"] == "Terminal.ToggleFullscreen" && b["keys"] == "f11" {
			f11Bound = true
		}
		if b["id"] == "unbound" {
			disabled[b["keys"].(string)] = true
		}
	}
	if !f11Bound {
		t.Error("missing explicit native F11 fullscreen toggle")
	}
	for _, key := range []string{"ctrl+shift+t", "ctrl+shift+d", "ctrl+shift+p", "ctrl+,", "alt+shift+-", "alt+shift+="} {
		if !disabled[key] {
			t.Errorf("accidental host shortcut %s is not unbound", key)
		}
	}
	for _, key := range []string{"ctrl+-", "ctrl+=", "ctrl+0", "alt+f4", "alt+enter", "f11"} {
		if disabled[key] {
			t.Errorf("normal user window/zoom shortcut %s was disabled", key)
		}
	}
}
