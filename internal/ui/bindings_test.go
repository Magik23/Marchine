package ui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBindingBuiltInDefaultsValidate(t *testing.T) {
	for _, windows := range []bool{false, true} {
		if err := newBindings(windows).validate(); err != nil {
			t.Errorf("windows=%v: %v", windows, err)
		}
	}
}

func TestNoticeAtSupportedSizes(t *testing.T) {
	for _, dim := range [][2]int{{80, 34}, {80, 48}, {124, 48}, {220, 65}, {80, 100}} {
		for _, top := range []int{0, 1} {
			for _, controller := range []bool{false, true} {
				for _, screen := range []screenMode{screenLibrary, screenSetup, screenInfo, screenGuide, screenCredits, screenAppearance, screenPlaylists, screenGamePicker, screenGameEditor, screenGameImportPreview, screenPlaylistSave} {
					m := NewModel(config.Default(), "", false, true)
					m.width, m.height, m.screen = dim[0], dim[1], screen
					m.controllerHints = controller
					before := strings.Split(ansi.Strip(m.viewWithTopGutter(top).Content), "\n")
					m.themeNotice = "NOTICE TEST"
					after := strings.Split(ansi.Strip(m.viewWithTopGutter(top).Content), "\n")
					if len(before) != len(after) {
						t.Fatal("notice shifted viewport")
					}
					changed := 0
					for i, row := range after {
						if row != before[i] {
							changed++
							if strings.TrimSpace(before[i]) != "" || !strings.Contains(row, "NOTICE TEST") {
								t.Fatalf("notice overlaid content at %v top=%d screen=%d row=%d", dim, top, screen, i)
							}
						}
					}
					if changed != 1 {
						t.Errorf("notice absent at %v top=%d screen=%d controller=%v", dim, top, screen, controller)
					}
				}
			}
		}
	}
}

func TestBindingFileLifecycle(t *testing.T) {
	for _, windows := range []bool{false, true} {
		dir := t.TempDir()
		example := filepath.Join(dir, "keybindings.example.toml")
		override := filepath.Join(dir, "keybindings.toml")
		r, err := loadPlatformBindings(dir, windows)
		if err != nil || r.keyboardAction(bindLibrary, "f2") != "open_guide" {
			t.Fatalf("embedded default: %v", err)
		}
		if _, err = os.Stat(override); !os.IsNotExist(err) {
			t.Fatal("created user-owned file")
		}
		initial, err := os.ReadFile(example)
		if err != nil || !strings.Contains(string(initial), "FIXED / HOST-OWNED") {
			t.Fatalf("reference missing: %v", err)
		}
		// Copying the complete generated example must be a valid no-op.
		if err = os.WriteFile(override, initial, 0600); err != nil {
			t.Fatal(err)
		}
		r, err = loadPlatformBindings(dir, windows)
		if err != nil {
			t.Fatalf("windows=%v generated example invalid: %v", windows, err)
		}
		if got := r.keyboardAction(bindLibrary, "f2"); got != "open_guide" {
			t.Fatal(got)
		}
		// Reference regeneration and refresh never modify override bytes.
		for _, missing := range []bool{true, false} {
			if missing {
				err = os.Remove(example)
			} else {
				err = os.WriteFile(example, []byte("stale reference"), 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = loadPlatformBindings(dir, windows); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(example)
			if string(got) != string(initial) {
				t.Fatal("example not restored")
			}
			got, _ = os.ReadFile(override)
			if string(got) != string(initial) {
				t.Fatal("override modified")
			}
		}
		// Minimal override replaces aliases; everything else inherits.
		payload := []byte("[keyboard]\nopen_guide = [\"u\"]\n")
		if err = os.WriteFile(override, payload, 0600); err != nil {
			t.Fatal(err)
		}
		r, err = loadPlatformBindings(dir, windows)
		if err != nil {
			t.Fatal(err)
		}
		if r.keyboardAction(bindLibrary, "u") != "open_guide" || r.keyboardAction(bindLibrary, "f2") != "" || r.keyboardAction(bindLibrary, "s") != "open_setup" {
			t.Fatal("override/inheritance failed")
		}
		if err = os.Remove(override); err != nil {
			t.Fatal(err)
		}
		r, err = loadPlatformBindings(dir, windows)
		if err != nil || r.keyboardAction(bindLibrary, "f2") != "open_guide" {
			t.Fatal("deletion did not restore defaults")
		}
	}
}

func TestInvalidBindingOverridesAreAtomic(t *testing.T) {
	for _, payload := range []string{
		"[keyboard]\nopen_guide = [\"u\"]\nunknown_action=[\"z\"]",
		"[keyboard]\nopen_guide = [\"i\"]",
		"[keyboard]\nopen_guide = [\"ctrl+f\"]",
		"[keyboard]\nopen_guide = []",
		"[keyboard]\nopen_guide = \"u\"",
		"[keyboard]\nopen_guide = [\"u\", \"u\"]",
		"[keyboard]\nopen_guide = [\"\"]",
		"[keyboard]\ncontextual_help = [\"z\"]",
		"[keyboard]\ntext_accept = [\"z\"]",
		"[controller]\nopen_guide = \"view+menu\"",
		"[controller]\nopen_guide = \"x\"",
		"[controller]\nopen_guide = \"view+lb\"",
		"[keyboard\n",
		"[unexpected]\nfoo=42",
	} {
		dir := t.TempDir()
		path := filepath.Join(dir, "keybindings.toml")
		if err := os.WriteFile(path, []byte(payload), 0600); err != nil {
			t.Fatal(err)
		}
		r, err := loadPlatformBindings(dir, true)
		if err == nil || !strings.Contains(err.Error(), "keybindings.toml") {
			t.Fatalf("invalid file accepted: %q", payload)
		}
		if got := r.keyboardAction(bindLibrary, "f2"); got != "open_guide" {
			t.Fatalf("not atomic: %q", got)
		}
		got, _ := os.ReadFile(path)
		if string(got) != payload {
			t.Fatal("invalid file rewritten")
		}
	}
}

func TestExampleWriteFailureKeepsValidOverride(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "keybindings.example.toml"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "keybindings.toml"), []byte("[keyboard]\nopen_guide=[\"u\"]"), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := loadPlatformBindings(dir, true)
	if err == nil || r.keyboardAction(bindLibrary, "u") != "open_guide" {
		t.Fatalf("example error damaged effective registry: %v", err)
	}
}

func TestActualRemappedKeyboardAndReferences(t *testing.T) {
	dir := t.TempDir()
	payload := "[keyboard]\nopen_guide=[\"u\"]\nopen_help=[\"z\"]\nsearch=[\"?\"]\nconfirm=[\"e\"]\nback=[\"b\"]\n"
	if err := os.WriteFile(filepath.Join(dir, "keybindings.toml"), []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	m := NewModel(config.Default(), filepath.Join(dir, "config.toml"), false, true)
	m.LoadKeybindings()
	if m.bindingWarning != "" {
		t.Fatal(m.bindingWarning)
	}
	keyboardSend(&m, specialKey(tea.KeyF2))
	if m.screen == screenGuide {
		t.Fatal("old guide key still active")
	}
	keyboardSend(&m, textKey("u"))
	if m.screen != screenGuide {
		t.Fatal("remapped guide not routed")
	}
	keyboardSend(&m, textKey("e"))
	if !m.guideReading {
		t.Fatal("remapped confirm didn't open guide")
	}
	keyboardSend(&m, textKey("b"))
	if m.screen != screenLibrary {
		t.Fatal("remapped Back didn't close guide")
	}
	if !strings.Contains(ansi.Strip(m.renderFooter(180)), "Z HELP") {
		t.Fatal("footer not updated")
	}
	keyboardSend(&m, textKey("z"))
	if m.screen != screenInfo {
		t.Fatal("remapped Help didn't open")
	}
	entries := m.infoDirectory()
	found := false
	for _, e := range entries {
		if e.key == "U" && strings.Contains(e.detail, "guide") {
			found = true
		}
	}
	if !found {
		t.Fatal("HELP didn't use effective guide binding")
	}
	guide := strings.Join(func() []string { l, _ := m.completeGuideLines(100); return l }(), "\n")
	if !strings.Contains(guide, "U opens this guide") || strings.Contains(guide, "<!--kb:") {
		t.Fatal("Guide not dynamically resolved")
	}
	keyboardSend(&m, textKey("?"))
	if !m.infoSearching {
		t.Fatal("remapped search didn't open")
	}
	keyboardSend(&m, textKey("b"))
	if m.infoQuery != "b" || !m.infoSearching {
		t.Fatal("ordinary Back consumed literal text")
	}
	keyboardSend(&m, specialKey(tea.KeyEscape))
	if m.infoSearching {
		t.Fatal("fixed text cancel didn't work")
	}
	// Controller confirms and Back must not depend on remapped keyboard.
	controllerSend(&m, gamepad.ActionBack)
	if m.screen != screenLibrary {
		t.Fatal("controller Back broken by keyboard override")
	}
}

func TestActualRemappedControllerChords(t *testing.T) {
	r := newBindings(true)
	r.ControllerOverrides = map[actionID]string{"open_guide": "view+lb", "open_setup": "view+y"}
	if err := r.validate(); err != nil {
		t.Fatal(err)
	}
	m := NewModel(config.Default(), "", false, true)
	m.bindingSet = r
	m.controllerHints = true
	controllerSend(&m, gamepad.ActionOpenSetup)
	if m.screen != screenGuide {
		t.Fatal("old setup gesture didn't invoke remapped Guide")
	}
	controllerSend(&m, gamepad.ActionBack)
	controllerSend(&m, gamepad.ActionGuide)
	if m.screen != screenSetup {
		t.Fatal("old guide gesture didn't invoke remapped Setup")
	}
	if m.pLabel("open_setup") != "VIEW+Y" || m.pLabel("open_guide") != "VIEW+LB" {
		t.Fatal("controller hints stale")
	}
	// Native confirmation gates still own A/B and direction repeats.
	m.exitPending = true
	controllerSend(&m, gamepad.ActionRepeatRight)
	if m.exitYes {
		t.Fatal("repeat escaped confirmation protection")
	}
	controllerSend(&m, gamepad.ActionBack)
	if m.exitPending {
		t.Fatal("fixed Back broken")
	}
}

func TestControllerDisjointContextOverride(t *testing.T) {
	r := newBindings(true)
	r.ControllerOverrides = map[actionID]string{"new_playlist": "rt"}
	if err := r.validate(); err != nil {
		t.Fatal(err)
	}
	if r.controllerAction(bindPlaylists, gamepad.ActionRightTrigger) != gamepad.ActionFaceY {
		t.Fatal("contextual gesture not resolved")
	}
	if r.controllerAction(bindLibrary, gamepad.ActionRightTrigger) != gamepad.ActionRightTrigger {
		t.Fatal("library categories incorrectly remapped")
	}
	if r.controllerAction(bindPlaylists, gamepad.ActionFaceY) != gamepad.ActionNone {
		t.Fatal("old playlist gesture still active")
	}
}
func controllerSetupKey() string { return (Model{}).pRef("open_setup") }

func controllerCategoryKey() string     { return (Model{}).pRef("categories") }
func controllerPlaylistSaveKey() string { return (Model{}).pRef("save_to_playlist") }
func controllerSearchKey() string       { return (Model{}).pRef("search") }
func controllerAboutKey() string        { return (Model{}).pRef("open_about") }
func controllerGuideKey() string        { return (Model{}).pRef("open_guide") }

func controllerAppearanceKey() string { return (Model{}).pRef("open_appearance") }

func controllerRotationKey() string { return (Model{}).pRef("rotate_display") }

func TestBindingWarningVisibleAndActionable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "keybindings.toml"), []byte("[keyboard]\nopen_guide=[\"i\"]"), 0600); err != nil {
		t.Fatal(err)
	}
	m := NewModel(config.Default(), filepath.Join(dir, "config.toml"), false, true)
	m.width, m.height = 124, 48
	m.LoadKeybindings()
	if !strings.Contains(ansi.Strip(m.View().Content), "KEYBINDINGS WARNING") {
		t.Fatal("startup warning not rendered")
	}
	keyboardSend(&m, textKey("i"))
	if m.screen != screenInfo || !strings.Contains(m.infoDirectory()[0].detail, "conflict") {
		t.Fatal("actionable Help warning not available")
	}
}

func TestControllerRemappedSearchInPhysicalSearch(t *testing.T) {
	r := newBindings(true)
	r.ControllerOverrides = map[actionID]string{"search": "lb", "save_to_playlist": "y", "remove_playlist_item": "y"}
	if err := r.validate(); err != nil {
		t.Fatal(err)
	}
	m := NewModel(config.Default(), "", false, true)
	m.bindingSet = r
	m.beginLibrarySearch()
	controllerSend(&m, gamepad.ActionFaceY)
	if m.virtualSearch {
		t.Fatal("old physical-search gesture still active")
	}
	controllerSend(&m, gamepad.ActionHideNonArcade)
	if !m.virtualSearch {
		t.Fatal("remapped physical-search gesture didn't open keyboard")
	}
	controllerSend(&m, gamepad.ActionBack)
	if m.virtualSearch || m.searchMode {
		t.Fatal("fixed virtual keyboard Back broken")
	}
}

func TestControllerRemappedLocalPlaylistAction(t *testing.T) {
	r := newBindings(true)
	r.ControllerOverrides = map[actionID]string{"new_playlist": "rt"}
	if err := r.validate(); err != nil {
		t.Fatal(err)
	}
	m := NewModel(config.Default(), filepath.Join(t.TempDir(), "config.toml"), false, false)
	m.bindingSet = r
	m.screen = screenPlaylists
	m.controllerHints = true
	m.cfg.Playlists = []config.PlaylistConfig{{Name: "Existing"}}
	if !strings.Contains(ansi.Strip(m.renderPlaylistFooter(180)), "RT NEW") {
		t.Fatal("local controller hint stale")
	}
	controllerSend(&m, gamepad.ActionFaceY)
	if m.screen != screenPlaylists {
		t.Fatal("old New gesture still active")
	}
	controllerSend(&m, gamepad.ActionRightTrigger)
	if m.screen != screenPlaylistName || !m.virtualSearch {
		t.Fatal("remapped local gesture didn't open name keyboard")
	}
}

func TestRegistryDefaultKeyboardRoutes(t *testing.T) {
	for _, w := range []bool{false, true} {
		r := newBindings(w)
		for _, d := range r.Keyboard {
			for scope := bindingScope(1); scope <= bindExit; scope <<= 1 {
				if d.Scope&scope == 0 {
					continue
				}
				for _, key := range d.Keys {
					if got := r.keyboardAction(scope, key); got != d.ID {
						t.Fatalf("windows=%v scope=%d %s: got %s want %s", w, scope, key, got, d.ID)
					}
				}
			}
		}
	}
}
