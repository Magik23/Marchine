package ui

import (
	"runtime"
	"strings"
	"testing"
)

func TestInfoInputMethodSeparation(t *testing.T) {
	entries := (Model{}).infoDirectory()
	controller := false
	for _, e := range entries {
		if strings.HasPrefix(e.section, "CONTROLLER — ") {
			controller = true
			continue
		}
		if controller {
			t.Fatalf("keyboard entry after controller reference: %s", e.section)
		}
		for _, token := range []string{"View+", "View +", "D-Pad", "Ctrl+K / F1 / X"} {
			if strings.Contains(e.key+" "+e.detail, token) {
				t.Fatalf("mixed input reference: %+v", e)
			}
		}
	}
	for _, key := range []string{controllerGuideKey(), controllerAppearanceKey(), controllerRotationKey(), controllerSearchKey(), controllerPlaylistSaveKey()} {
		found := false
		for _, e := range entries {
			if strings.HasPrefix(e.section, "CONTROLLER — ") && e.key == key {
				found = true
			}
		}
		if !found {
			t.Errorf("missing controller binding %s", key)
		}
	}
	if runtime.GOOS == "windows" && privateAppearance() {
		found := false
		for _, e := range entries {
			if e.section == "CONTROLLER — DISPLAY" && e.key == "View+LT" {
				found = true
			}
		}
		if !found {
			t.Fatal("missing fullscreen chord")
		}
	}
}
