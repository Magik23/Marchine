package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
)

func TestImportSelectionTextAndFooterModes(t *testing.T) {
	m := accessibilityModel(t)
	m.openGameImport()
	if m.activeText() != nil {
		t.Fatal("path should be selected, not editing")
	}
	keyboardSend(&m, textKey("f"))
	if !m.controllerHints || m.importPattern != "" {
		t.Fatal("selected path swallowed footer toggle")
	}
	keyboardSend(&m, specialKey(tea.KeyEnter))
	keyboardSend(&m, textKey("f"))
	if m.importBuffer != "f" || !m.controllerHints {
		t.Fatal("literal text overwritten by global shortcut")
	}
	keyboardSend(&m, specialKey(tea.KeyF6))
	if m.controllerHints || m.importBuffer != "f" {
		t.Fatal("text-safe footer toggle failed")
	}
	controllerSend(&m, gamepad.ActionView)
	if !m.controllerHints || m.importBuffer != "f" {
		t.Fatal("controller text-safe toggle failed")
	}
	controllerSend(&m, gamepad.ActionLeft)
	keyboardSend(&m, textKey("a"))
	if m.importBuffer != "af" {
		t.Fatal("D-pad caret: " + m.importBuffer)
	}
	keyboardSend(&m, specialKey(tea.KeyEnter))
	if m.importEditing || m.importPattern != "af" || !m.importPreviewSelected {
		t.Fatal("accept did not transfer draft")
	}
	controllerSend(&m, gamepad.ActionUp)
	controllerSend(&m, gamepad.ActionConfirm)
	if !m.virtualSearch {
		t.Fatal("A did not open VK")
	}
	vkPress(t, &m, "CLEAR")
	controllerSend(&m, gamepad.ActionMenu)
	if m.importEditing || m.virtualSearch || m.importPattern != "" || m.importPreviewSelected {
		t.Fatal("blank path could not be accepted")
	}
	m.importPattern = "original"
	controllerSend(&m, gamepad.ActionConfirm)
	vkPress(t, &m, "CLEAR")
	controllerSend(&m, gamepad.ActionBack)
	if m.importPattern != "original" || m.importEditing || m.virtualSearch {
		t.Fatal("cancel lost original")
	}
	controllerSend(&m, gamepad.ActionToggleHints)
	if m.controllerHints {
		t.Fatal("LT did not toggle selected footer")
	}
	keyboardSend(&m, specialKey(tea.KeyEnter))
	keyboardSend(&m, ctrlKey('u'))
	keyboardSend(&m, specialKey(tea.KeyEnter))
	if m.importPattern != "" || m.importEditing {
		t.Fatal("physical blank acceptance failed")
	}
}
func TestFooterTextSafetyAcrossForms(t *testing.T) {
	for _, sc := range []screenMode{screenSetup, screenGameEditor, screenGameImportPath, screenPlaylistName, screenLibrary, screenInfo} {
		m := accessibilityModel(t)
		m.screen = sc
		m.setupEditing = sc == screenSetup
		m.gameEditing = sc == screenGameEditor
		m.importEditing = sc == screenGameImportPath
		m.searchMode = sc == screenLibrary
		m.infoSearching = sc == screenInfo
		*m.activeText() = "draft"
		keyboardSend(&m, specialKey(tea.KeyF6))
		if !m.controllerHints || *m.activeText() != "draft" {
			t.Fatalf("keyboard toggle changed draft, screen %v", sc)
		}
		controllerSend(&m, gamepad.ActionView)
		if m.controllerHints || *m.activeText() != "draft" {
			t.Fatalf("controller toggle changed draft, screen %v", sc)
		}
	}
}
func TestLibraryScrollHoldProgression(t *testing.T) {
	var h scrollHold
	now := time.Unix(0, 0)
	for _, v := range []struct {
		elapsed   time.Duration
		repeat    bool
		dir, want int
	}{
		{0, false, 1, 1}, {330 * time.Millisecond, true, 1, 1}, {700 * time.Millisecond, true, 1, 2}, {1400 * time.Millisecond, true, 1, 2}, {1500 * time.Millisecond, true, 1, 5},
		{2100 * time.Millisecond, true, 1, 5}, {2800 * time.Millisecond, true, 1, 5}, {3 * time.Second, true, 1, 12},
		{3050 * time.Millisecond, false, 1, 1}, {3100 * time.Millisecond, true, -1, -1}, {5 * time.Second, true, -1, -1},
	} {
		if got := h.step(v.dir, v.repeat, true, now.Add(v.elapsed), 1000); got != v.want {
			t.Fatalf("at %s got %d want %d", v.elapsed, got, v.want)
		}
	}
	m := accessibilityModel(t)
	m.source = library.SourceGames
	m.games = make([]library.Game, 1000)
	m.cursor = 999
	m.moveLibraryScroll(1, false, true, now)
	if m.cursor != 0 {
		t.Fatal("fresh controller press no longer wraps")
	}
	m.cursor = 999
	m.moveLibraryScroll(1, true, true, now.Add(time.Second))
	if m.cursor != 999 {
		t.Fatal("held scroll wrapped")
	}
	if m.libraryScroll.step(1, true, false, now.Add(2*time.Second), 15) != 1 {
		t.Fatal("small list accelerated")
	}
}
func TestRemovedVolumeBindings(t *testing.T) {
	r := newBindings(true)
	if r.keyboardAction(bindLibrary, "ctrl+up") != "" || strings.Contains(r.keyboardLabel("volume_up", true), "Ctrl") || r.controllerLabel("volume_up") != "" {
		t.Fatal("volume remains registered")
	}
}
