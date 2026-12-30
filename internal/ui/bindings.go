package ui

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
	"github.com/pelletier/go-toml/v2"
)

// actionID values are the public configuration contract. Context, display
// label and physical assignment are deliberately separate from identity.
type actionID string
type bindingScope uint32

const (
	bindLibrary bindingScope = 1 << iota
	bindPlaylists
	bindCategories
	bindInfo
	bindGuide
	bindCredits
	bindAppearance
	bindSetup
	bindGamePicker
	bindGameEditor
	bindImportPreview
	bindPlaylistSave
	bindSetupText
	bindGameText
	bindImportText
	bindPlaylistText
	bindSearchText
	bindInfoText
	bindConfirm
	bindExit
	bindOpenPlaylist // controller-only context; keyboard uses bindLibrary
	bindVirtual
)
const (
	bindOrdinary = bindLibrary | bindPlaylists | bindCategories | bindInfo | bindGuide | bindCredits | bindAppearance | bindSetup
	bindNested   = bindGamePicker | bindGameEditor | bindImportPreview | bindPlaylistSave
	bindBrowse   = bindOrdinary | bindNested
	bindText     = bindSetupText | bindGameText | bindImportText | bindPlaylistText | bindSearchText | bindInfoText
	bindForms    = bindSetup | bindGamePicker | bindGameEditor | bindImportPreview | bindPlaylistSave
	bindLists    = bindBrowse &^ bindCredits
	bindAll      = bindBrowse | bindText | bindConfirm | bindExit
)

type bindingDef struct {
	ID    actionID
	Scope bindingScope
	Keys  []string
	Fixed bool
}

func kb(id actionID, scope bindingScope, keys string) bindingDef {
	return bindingDef{id, scope, strings.Fields(keys), false}
}
func fixed(id actionID, scope bindingScope, keys string) bindingDef {
	d := kb(id, scope, keys)
	d.Fixed = true
	return d
}

// A definition describes exactly where an action's input is meaningful.
// Disjoint contexts may use the same key. Text and destructive confirmation
// controls retain their conventional assignments, independent of browsing.
func keyboardDefaults(windows bool) []bindingDef {
	d := []bindingDef{
		kb("quit", bindBrowse, "q"),
		kb("toggle_hints", bindBrowse, "f shift+f"),
		kb("open_help", bindBrowse&^bindImportPreview, "i shift+i f1 ctrl+k"),
		kb("contextual_help", bindImportPreview|bindSetupText|bindGameText|bindImportText|bindPlaylistText, "ctrl+k f1"),
		kb("open_guide", bindBrowse, "g shift+g f2"),
		kb("open_setup", bindOrdinary, "s shift+s f3"),
		kb("open_appearance", bindOrdinary, "a shift+a f4"),
		kb("open_about", bindOrdinary, "o shift+o f9 ctrl+g"),
		kb("next_theme", bindOrdinary, "t ctrl+t"),
		kb("previous_theme", bindOrdinary, "shift+t"),
		kb("navigate_up", bindLists, "up k"),
		kb("navigate_down", bindLists, "down j"),
		kb("navigate_left", bindInfo|bindGuide|bindAppearance, "left"),
		kb("navigate_right", bindInfo|bindGuide|bindAppearance, "right"),
		kb("page_up", bindLibrary|bindInfo|bindGuide|bindImportPreview, "pgup"),
		kb("page_down", bindLibrary|bindInfo|bindGuide|bindImportPreview, "pgdown"),
		kb("first", bindLists&^(bindSetup|bindGameEditor|bindAppearance), "home"),
		kb("last", bindLists&^(bindSetup|bindGameEditor|bindAppearance), "end"),
		kb("previous_field", bindForms|bindPlaylists|bindAppearance, "shift+tab"),
		kb("next_field", bindForms|bindAppearance, "tab"),
		kb("confirm", bindLists&^bindInfo, "enter"),
		kb("back", bindBrowse, "esc"),
		kb("cycle_source", bindLibrary|bindPlaylists, "tab"),
		kb("search", bindLibrary|bindInfo, "/"),
		kb("previous_letter", bindLibrary, "["),
		kb("next_letter", bindLibrary, "]"),
		kb("categories", bindLibrary|bindCategories, "c"),
		kb("hide_non_arcade", bindLibrary|bindCategories, "h shift+h"),
		kb("refresh_arcade", bindLibrary|bindSetup, "r shift+r"),
		kb("save_to_playlist", bindLibrary, "p shift+p"),
		kb("remove_playlist_item", bindLibrary, "d shift+d"),
		kb("new_playlist", bindPlaylists, "n shift+n"),
		kb("rename_playlist", bindPlaylists, "r shift+r"),
		kb("delete_playlist", bindPlaylists, "d shift+d"),
		kb("remove_all_games", bindGamePicker, "a shift+a"),
		kb("save_configuration", bindSetup|bindGameEditor|bindSetupText|bindGameText, "ctrl+s"),
		kb("manual_game", bindImportText, "ctrl+n"),
		kb("toggle_candidate", bindImportPreview, "space"),
		kb("select_all_candidates", bindImportPreview, "a"),
		kb("select_no_candidates", bindImportPreview, "n"),
		kb("import_candidates", bindImportPreview, "i ctrl+s"),
		fixed("text_accept", bindText, "enter"),
		fixed("text_cancel", bindText, "esc"),
		fixed("text_left", bindText, "left"),
		fixed("text_right", bindText, "right"),
		fixed("text_start", bindText, "home"),
		fixed("text_end", bindText, "end"),
		fixed("text_delete_before", bindText, "backspace"),
		fixed("text_delete_after", bindText, "delete"),
		fixed("text_clear", bindText, "ctrl+u"),
		fixed("text_ignore_navigation", bindText, "up down pgup pgdown"),
		fixed("ignore_copy", bindAll, "ctrl+c"),
		fixed("confirm_yes", bindConfirm|bindExit, "y shift+y"),
		fixed("confirm_no", bindConfirm|bindExit, "n shift+n esc"),
		fixed("exit_no", bindExit, "left up"),
		fixed("exit_yes", bindExit, "right down"),
		fixed("exit_toggle", bindExit, "tab shift+tab"),
		fixed("exit_accept", bindExit, "enter"),
	}
	if windows {
		d = append(d, kb("rotate_display", bindBrowse|bindText, "ctrl+r"),
			kb("volume_up", bindAll, "ctrl+up"), kb("volume_down", bindAll, "ctrl+down"))
	}
	return d
}

type padDef struct {
	ID    actionID
	Scope bindingScope
	// The transport action is the normalized, already consumed gesture
	// emitted by the native controller backend, not an injected key press.
	Transport gamepad.Action
	Control   string
	Fixed     bool
}

func padBinding(id actionID, scope bindingScope, a gamepad.Action, control string, fixed bool) padDef {
	return padDef{id, scope, a, control, fixed}
}

func controllerDefaults(windows bool) []padDef {
	// Directions, confirmation, Back, release-sensitive View/Menu and
	// accelerated volume remain protected. The registry maps configurable
	// contextual gestures only AFTER native chord consumption and rearming.
	const ordinary = bindOrdinary
	const active = bindBrowse | bindText
	d := []padDef{
		padBinding("navigate_up", bindAll, gamepad.ActionUp, "dpad_up", true),
		padBinding("navigate_down", bindAll, gamepad.ActionDown, "dpad_down", true),
		padBinding("navigate_left", bindAll, gamepad.ActionLeft, "dpad_left", true),
		padBinding("navigate_right", bindAll, gamepad.ActionRight, "dpad_right", true),
		padBinding("confirm", bindAll, gamepad.ActionConfirm, "a", true),
		padBinding("back", bindAll, gamepad.ActionBack, "b", true),
		padBinding("cycle_source", bindLibrary|bindPlaylists|bindAppearance, gamepad.ActionView, "view", true),
		padBinding("open_help", bindBrowse, gamepad.ActionInfo, "x", false),
		padBinding("contextual_help", bindSetupText|bindGameText|bindImportText|bindPlaylistText, gamepad.ActionInfo, "x", true),
		padBinding("next_theme", bindOrdinary&^bindPlaylists, gamepad.ActionTheme, "rb", false),
		padBinding("quit", bindAll, gamepad.ActionQuit, "view+menu", true),
		padBinding("font_increase", bindAll, gamepad.ActionFontIncrease, "view+x", true),
		padBinding("font_decrease", bindAll, gamepad.ActionFontDecrease, "view+a", true),
		padBinding("new_playlist", bindPlaylists, gamepad.ActionCategories, "y", false),
		padBinding("rename_playlist", bindPlaylists, gamepad.ActionTheme, "rb", false),
		padBinding("delete_playlist", bindPlaylists, gamepad.ActionHideNonArcade, "lb", false),
		padBinding("remove_playlist_item", bindOpenPlaylist, gamepad.ActionHideNonArcade, "lb", false),
		padBinding("select_all_candidates", bindImportPreview, gamepad.ActionHideNonArcade, "lb", false),
		padBinding("select_no_candidates", bindImportPreview, gamepad.ActionTheme, "rb", false),
		padBinding("import_candidates", bindImportPreview, gamepad.ActionMenu, "menu", true),
		padBinding("save_configuration", bindSetup|bindGameEditor, gamepad.ActionMenu, "menu", true),
		padBinding("manual_game", bindImportText, gamepad.ActionMenu, "menu", true),
		padBinding("remove_all_games", bindGamePicker, gamepad.ActionMenu, "menu", true),
	}
	d = append(d,
		padBinding("virtual_type", bindVirtual, gamepad.ActionConfirm, "a", true),
		padBinding("virtual_cancel", bindVirtual, gamepad.ActionBack, "b", true),
		padBinding("virtual_delete", bindVirtual, gamepad.ActionInfo, "x", true),
		padBinding("virtual_space", bindVirtual, gamepad.ActionCategories, "y", true),
		padBinding("virtual_case", bindVirtual, gamepad.ActionHideNonArcade, "lb", true),
		padBinding("virtual_symbols", bindVirtual, gamepad.ActionTheme, "rb", true),
		padBinding("virtual_apply", bindVirtual, gamepad.ActionMenu, "menu", true),
		padBinding("virtual_help", bindVirtual, gamepad.ActionView, "view", true),
		padBinding("text_apply", bindText, gamepad.ActionMenu, "menu", true),
	)
	left, right := gamepad.ActionPreviousLetter, gamepad.ActionNextLetter
	if windows {
		left, right = gamepad.ActionToggleHints, gamepad.ActionRightTrigger
	}
	d = append(d, padBinding("text_caret_left", bindText|bindVirtual, left, "lt", true), padBinding("text_caret_right", bindText|bindVirtual, right, "rt", true))

	if windows {
		// Y and RT have local meanings. Scope-limited overrides preserve
		// their native standalone/chord behavior and protected text roles.
		d = append(d,
			padBinding("open_guide", bindBrowse, gamepad.ActionGuide, "view+y", false),
			padBinding("save_to_playlist", bindLibrary, gamepad.ActionHideNonArcade, "lb", false),
			padBinding("open_setup", ordinary, gamepad.ActionOpenSetup, "view+lb", false),
			padBinding("open_about", ordinary, gamepad.ActionAbout, "view+b", false),
			padBinding("open_appearance", ordinary, gamepad.ActionThemeSelector, "view+rb", false),
			padBinding("toggle_fullscreen", bindAll, gamepad.ActionToggleFullscreen, "view+lt", true),
			padBinding("rotate_display", active, gamepad.ActionRotateDisplay, "view+rt", true),
			padBinding("volume_up", bindAll, gamepad.ActionVolumeUp, "view+dpad_up", true),
			padBinding("volume_down", bindAll, gamepad.ActionVolumeDown, "view+dpad_down", true),
			padBinding("toggle_hints", bindBrowse, gamepad.ActionToggleHints, "lt", false),
			padBinding("search", bindLibrary|bindInfo|bindSearchText|bindInfoText, gamepad.ActionFaceY, "y", false),
			padBinding("categories", bindLibrary|bindCategories, gamepad.ActionRightTrigger, "rt", false),
			padBinding("close_categories", bindCategories, gamepad.ActionFaceY, "y", true),
			padBinding("refresh_arcade", bindSetup, gamepad.ActionFaceY, "y", false),
		)
		// XInput emits contextual Y, not ActionCategories.
		for i := range d {
			if d[i].ID == "new_playlist" || d[i].ID == "virtual_space" {
				d[i].Transport = gamepad.ActionFaceY
			}
		}
	} else {
		d = append(d,
			padBinding("open_appearance", ordinary, gamepad.ActionThemeSelector, "view+lb", false),
			padBinding("open_guide", bindInfo, gamepad.ActionConfirm, "a", true),
			padBinding("open_about", ordinary&^(bindSetup|bindPlaylists), gamepad.ActionMenu, "menu", true),
			padBinding("search", bindLibrary|bindInfo|bindSearchText|bindInfoText, gamepad.ActionSearch, "view+b", false),
			padBinding("categories", bindLibrary|bindCategories, gamepad.ActionCategories, "y", false),
			padBinding("hide_non_arcade", bindLibrary, gamepad.ActionHideNonArcade, "lb", false),
			padBinding("save_to_playlist", bindLibrary, gamepad.ActionSaveToPlaylist, "view+y", false),
			padBinding("rotate_display", active, gamepad.ActionRotateDisplay, "view+rb", true),
			padBinding("refresh_arcade", bindSetup, gamepad.ActionCategories, "y", false),
		)
	}
	// An open playlist consumes LB for removal, never saving/hiding. Other
	// library gestures retain the same contextual meanings.
	for i := range d {
		if d[i].Scope&bindLibrary != 0 && d[i].ID != "save_to_playlist" && d[i].ID != "hide_non_arcade" {
			d[i].Scope |= bindOpenPlaylist
		}
	}
	return d
}

// A registry is immutable once installed in a Model. In particular, retries
// never mutate its default definitions or user-owned file.
type bindingRegistry struct {
	Keyboard            []bindingDef
	Controller          []padDef
	KeyboardOverrides   map[actionID][]string
	ControllerOverrides map[actionID]string
}

var embeddedBindings = newBindings(runtime.GOOS == "windows")

func defaultBindings() *bindingRegistry { return embeddedBindings }
func newBindings(windows bool) *bindingRegistry {
	return &bindingRegistry{Keyboard: keyboardDefaults(windows), Controller: controllerDefaults(windows)}
}

func (r *bindingRegistry) keys(d bindingDef) []string {
	if !d.Fixed {
		if v, ok := r.KeyboardOverrides[d.ID]; ok {
			return v
		}
	}
	return d.Keys
}

func normalizeKey(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 1 && s[0] >= 'A' && s[0] <= 'Z' {
		return "shift+" + strings.ToLower(s)
	}
	if s == "" {
		return ""
	}
	return strings.ToLower(s)
}

func (r *bindingRegistry) keyboardAction(s bindingScope, raw string) actionID {
	k := normalizeKey(raw)
	for _, d := range r.Keyboard {
		if d.Scope&s == 0 {
			continue
		}
		keys := r.keys(d)
		if slices.Contains(keys, k) {
			return d.ID
		}
	}
	return ""
}

// Releases can be delivered with or without modifier state. Reset keyboard
// volume acceleration only for the effective volume gesture or its modifier.
func (r *bindingRegistry) volumeRelease(raw string) bool {
	key := normalizeKey(raw)
	for _, d := range r.Keyboard {
		if d.ID != "volume_up" && d.ID != "volume_down" {
			continue
		}
		for _, binding := range r.keys(d) {
			if key == binding {
				return true
			}
			parts := strings.Split(binding, "+")
			if len(parts) > 1 && (key == parts[0] || key == parts[len(parts)-1]) {
				return true
			}
		}
	}
	return false
}

func (r *bindingRegistry) controllerControl(d padDef) string {
	if !d.Fixed {
		if v, ok := r.ControllerOverrides[d.ID]; ok {
			return v
		}
	}
	return d.Control
}

// The backend's established event meanings are a stable transport vocabulary.
// Lookup is deliberately scope-aware, including the physical Y and RT roles.
func (r *bindingRegistry) controllerAction(s bindingScope, a gamepad.Action) gamepad.Action {
	if s&(bindSetupText|bindGameText|bindImportText|bindPlaylistText|bindVirtual|bindConfirm|bindExit) != 0 {
		return a
	}
	var physical string
	for _, d := range r.Controller {
		if d.Transport == a {
			physical = d.Control
			break
		}
	}
	if physical == "" {
		return a
	}
	for _, d := range r.Controller {
		if d.Scope&s != 0 && r.controllerControl(d) == physical {
			return d.Transport
		}
	}
	// A reassigned original gesture must not still invoke its old action.
	for _, d := range r.Controller {
		if d.Scope&s != 0 && !d.Fixed && d.Transport == a {
			return gamepad.ActionNone
		}
	}
	return a
}

func (r *bindingRegistry) keyboardLabel(id actionID, full bool) string {
	for _, d := range r.Keyboard {
		if d.ID == id {
			keys := r.keys(d)
			if !full {
				keys = keys[:1]
			}
			out := make([]string, 0, len(keys))
			for _, k := range keys {
				if strings.HasPrefix(k, "shift+") && slices.Contains(keys, strings.TrimPrefix(k, "shift+")) {
					continue
				}
				if full && id == "open_help" && k == "ctrl+k" && slices.Equal(keys, d.Keys) {
					continue
				}
				out = append(out, displayKey(k))
			}
			return strings.Join(out, " / ")
		}
	}
	return ""
}

func displayKey(k string) string {
	switch k {
	case "up":
		return "↑"
	case "down":
		return "↓"
	case "left":
		return "←"
	case "right":
		return "→"
	case "pgup":
		return "PgUp"
	case "pgdown":
		return "PgDn"
	case "ctrl+up":
		return "Ctrl+↑"
	case "ctrl+down":
		return "Ctrl+↓"
	case "esc":
		return "Esc"
	case "enter":
		return "Enter"
	case "tab":
		return "Tab"
	case "space":
		return "Space"
	}
	parts := strings.Split(k, "+")
	for i, p := range parts {
		if p == "ctrl" {
			parts[i] = "Ctrl"
		} else if p == "shift" {
			parts[i] = "Shift"
		} else {
			parts[i] = strings.ToUpper(p)
		}
	}
	return strings.Join(parts, "+")
}

func (r *bindingRegistry) controllerLabel(id actionID) string {
	for _, d := range r.Controller {
		if d.ID == id {
			v := r.controllerControl(d)
			v = strings.ReplaceAll(v, "dpad_up", "D-Pad ↑")
			v = strings.ReplaceAll(v, "dpad_down", "D-Pad ↓")
			v = strings.ReplaceAll(v, "dpad_left", "D-Pad ←")
			v = strings.ReplaceAll(v, "dpad_right", "D-Pad →")
			return strings.ToUpper(v)
		}
	}
	return ""
}

func validKey(k string) bool {
	if len(k) == 1 && strings.Contains("abcdefghijklmnopqrstuvwxyz0123456789/[];,.?'=-", k) {
		return true
	}
	for _, name := range []string{"up", "down", "left", "right", "home", "end", "pgup", "pgdown", "enter", "esc", "tab", "space", "backspace", "delete", "shift+tab", "f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f12", "ctrl+up", "ctrl+down", "ctrl+left", "ctrl+right"} {
		if k == name {
			return true
		}
	}
	if strings.HasPrefix(k, "shift+") && len(k) == 7 && k[6] >= 'a' && k[6] <= 'z' {
		return true
	}
	if strings.HasPrefix(k, "ctrl+") && len(k) == 6 && strings.Contains("abdegklnopqrstuwxyz", k[5:]) {
		return k != "ctrl+f" && k != "ctrl+c" && k != "ctrl+u"
	}
	return false
}

func (r *bindingRegistry) validate() error {
	for id, values := range r.KeyboardOverrides {
		found := false
		for _, d := range r.Keyboard {
			if d.ID != id || d.Fixed {
				continue
			}
			found = true
			if d.Scope&bindText != 0 {
				for _, k := range values {
					if !strings.HasPrefix(k, "ctrl+") && !(len(k) > 1 && strings.HasPrefix(k, "f")) {
						return fmt.Errorf("keyboard.%s: text-safe Ctrl or function key required", id)
					}
				}
			}
		}
		if !found {
			return fmt.Errorf("keyboard.%s: unknown or fixed action", id)
		}
		if len(values) > 8 {
			return fmt.Errorf("keyboard.%s: maximum eight aliases", id)
		}
		if len(values) == 0 {
			return fmt.Errorf("keyboard.%s: at least one key required", id)
		}
		for i, k := range values {
			if !validKey(k) {
				return fmt.Errorf("keyboard.%s: unsupported key %q", id, k)
			}
			if slices.Contains(values[:i], k) {
				return fmt.Errorf("keyboard.%s: duplicate key %q", id, k)
			}
		}
	}
	for i, a := range r.Keyboard {
		for _, b := range r.Keyboard[i+1:] {
			if a.Scope&b.Scope == 0 || a.ID == b.ID {
				continue
			}
			for _, k := range r.keys(a) {
				if slices.Contains(r.keys(b), k) {
					return fmt.Errorf("keyboard.%s and keyboard.%s conflict on %q", a.ID, b.ID, k)
				}
			}
		}
	}
	for id, value := range r.ControllerOverrides {
		found := false
		for _, d := range r.Controller {
			if d.ID != id || d.Fixed {
				continue
			}
			found = true
			if strings.Contains(d.Control, "+") != strings.Contains(value, "+") {
				return fmt.Errorf("controller.%s: preserve standalone/chord gesture class", id)
			}
			allowed := false
			for _, p := range r.Controller {
				if p.Control == value && !p.Fixed {
					allowed = true
				}
			}
			if !allowed {
				return fmt.Errorf("controller.%s: unsupported or protected gesture %q", id, value)
			}
		}
		if !found {
			return fmt.Errorf("controller.%s: unknown or fixed action", id)
		}
	}
	for i, a := range r.Controller {
		for _, b := range r.Controller[i+1:] {
			if a.Scope&b.Scope == 0 || a.ID == b.ID || a.Transport == b.Transport {
				continue
			}
			if r.controllerControl(a) == r.controllerControl(b) {
				return fmt.Errorf("controller.%s and controller.%s conflict on %q", a.ID, b.ID, r.controllerControl(a))
			}
		}
	}
	return nil
}

func scopeDescription(scope bindingScope) string {
	if scope == bindAll || scope&bindAll == bindAll {
		return "all supported interactions"
	}
	var names []string
	for _, pair := range []struct {
		s bindingScope
		n string
	}{
		{bindLibrary, "library"}, {bindOpenPlaylist, "open playlist"}, {bindPlaylists, "playlist manager"}, {bindCategories, "categories"}, {bindInfo, "HELP"}, {bindGuide, "GUIDE"}, {bindCredits, "ABOUT"}, {bindAppearance, "APPEARANCE"}, {bindSetup, "SETUP"}, {bindGamePicker, "game picker"}, {bindGameEditor, "game editor"}, {bindImportPreview, "import preview"}, {bindPlaylistSave, "playlist save picker"}, {bindSetupText, "setup field"}, {bindGameText, "game field"}, {bindImportText, "import path"}, {bindPlaylistText, "playlist name"}, {bindSearchText, "library search"}, {bindInfoText, "HELP search"}, {bindConfirm, "confirmations"}, {bindExit, "exit dialog"}, {bindVirtual, "virtual keyboard"},
	} {
		if scope&pair.s != 0 {
			names = append(names, pair.n)
		}
	}
	return strings.Join(names, ", ")
}

func (r *bindingRegistry) example() string {
	var b strings.Builder
	b.WriteString("# Marchine keybindings reference — generated from embedded defaults.\n# Copy to keybindings.toml to customize; do not edit this reference.\n# Omitted entries inherit defaults; an assignment replaces all aliases.\n# Remove an entry to restore it; remove/rename keybindings.toml to restore all defaults.\n# Restart to apply. Invalid overrides are rejected atomically.\n# Keyboard: quoted arrays (1–8 keys), e.g. [\"g\", \"f6\"].\n# Use lower-case names, shift+letter for capitals, ctrl+letter for safe chords.\n# Do not assign terminal-owned Ctrl+F, F11, Ctrl+plus/minus/0 or clipboard shortcuts.\n# Controller: one quoted gesture, preserving standalone/chord class.\n# Protected gestures and native controls are listed at the end.\n\n[keyboard]\n")
	seen := map[actionID]bool{}
	for _, d := range r.Keyboard {
		if d.Fixed || seen[d.ID] {
			continue
		}
		seen[d.ID] = true
		fmt.Fprintf(&b, "# %s — %s.\n%s = [%s]\n", strings.ReplaceAll(string(d.ID), "_", " "), scopeDescription(d.Scope), d.ID, quoteKeys(d.Keys))
	}
	b.WriteString("\n[controller]\n")
	seen = map[actionID]bool{}
	for _, d := range r.Controller {
		if d.Fixed || seen[d.ID] {
			continue
		}
		seen[d.ID] = true
		fmt.Fprintf(&b, "# %s — %s.\n%s = %q\n", strings.ReplaceAll(string(d.ID), "_", " "), scopeDescription(d.Scope), d.ID, d.Control)
	}
	b.WriteString("\n# FIXED / HOST-OWNED (not override entries)\n")
	for _, d := range r.Keyboard {
		if d.Fixed {
			fmt.Fprintf(&b, "# keyboard.%s = [%s] — %s\n", d.ID, quoteKeys(d.Keys), scopeDescription(d.Scope))
		}
	}
	for _, d := range r.Controller {
		if d.Fixed {
			fmt.Fprintf(&b, "# controller.%s = %q — %s\n", d.ID, d.Control, scopeDescription(d.Scope))
		}
	}
	b.WriteString("# Terminal owned: font zoom/reset, clipboard, native keyboard fullscreen.\n# Left stick duplicates protected D-pad movement; View consumes its recognized chords.\n")
	return b.String()
}
func quoteKeys(keys []string) string {
	values := make([]string, len(keys))
	for i, k := range keys {
		values[i] = fmt.Sprintf("%q", k)
	}
	return strings.Join(values, ", ")
}

func refreshBindingExample(dir string, r *bindingRegistry) error {
	path := filepath.Join(dir, "keybindings.example.toml")
	content := []byte(r.example())
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, content) {
		return nil
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".keybindings-example-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(content); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return config.ReplaceFile(f.Name(), path)
}

func loadBindings(dir string) (*bindingRegistry, error) {
	return loadPlatformBindings(dir, runtime.GOOS == "windows")
}

func loadPlatformBindings(dir string, windows bool) (*bindingRegistry, error) {
	base := newBindings(windows)
	exampleErr := refreshBindingExample(dir, base)
	if exampleErr != nil {
		exampleErr = fmt.Errorf("keybindings.example.toml: %w", exampleErr)
	}
	path := filepath.Join(dir, "keybindings.toml")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return base, exampleErr
	}
	if err != nil {
		return base, fmt.Errorf("%s: %w; fix or rename the file and restart", path, err)
	}
	var v struct {
		Keyboard   map[actionID][]string `toml:"keyboard"`
		Controller map[actionID]string   `toml:"controller"`
	}
	dec := toml.NewDecoder(bytes.NewReader(raw)).DisallowUnknownFields()
	if err = dec.Decode(&v); err != nil {
		return base, fmt.Errorf("%s: %w; fix or rename the file and restart", path, err)
	}
	for id, keys := range v.Keyboard {
		for i, k := range keys {
			keys[i] = normalizeKey(k)
		}
		v.Keyboard[id] = keys
	}
	for id, k := range v.Controller {
		v.Controller[id] = strings.ToLower(strings.TrimSpace(k))
	}
	effective := newBindings(windows)
	effective.KeyboardOverrides = v.Keyboard
	effective.ControllerOverrides = v.Controller
	if err = effective.validate(); err != nil {
		return base, fmt.Errorf("%s: %w; rename or fix file and restart", path, err)
	}
	return effective, exampleErr
}

func (m Model) bindings() *bindingRegistry {
	if m.bindingSet != nil {
		return m.bindingSet
	}
	return defaultBindings()
}
func (m Model) controllerScope() bindingScope {
	s := m.bindingScope()
	if m.virtualSearch {
		return bindVirtual
	}
	if s == bindLibrary && m.source == library.SourcePlaylists && m.playlistIndex >= 0 {
		return bindOpenPlaylist
	}
	return s
}
func (m Model) bindingScope() bindingScope {
	if m.exitPending {
		return bindExit
	}
	if m.confirmationPending() {
		return bindConfirm
	}
	switch m.screen {
	case screenLibrary:
		if m.searchMode {
			return bindSearchText
		}
		return bindLibrary
	case screenInfo:
		if m.infoSearching {
			return bindInfoText
		}
		return bindInfo
	case screenSetup:
		if m.setupEditing {
			return bindSetupText
		}
		return bindSetup
	case screenGameEditor:
		if m.gameEditing {
			return bindGameText
		}
		return bindGameEditor
	case screenPlaylists:
		return bindPlaylists
	case screenCategories:
		return bindCategories
	case screenCredits:
		return bindCredits
	case screenGuide:
		return bindGuide
	case screenAppearance:
		return bindAppearance
	case screenGamePicker:
		return bindGamePicker
	case screenGameImportPath:
		return bindImportText
	case screenGameImportPreview:
		return bindImportPreview
	case screenPlaylistName:
		return bindPlaylistText
	case screenPlaylistSave:
		return bindPlaylistSave
	}
	return bindLibrary
}

type keyInput interface {
	String() string
	Key() tea.Key
}
type routedKey struct {
	raw tea.Key
	id  actionID
}

func (k routedKey) String() string    { return string(k.id) }
func (k routedKey) Key() tea.Key      { return k.raw }
func actionKey(id actionID) routedKey { return routedKey{id: id} }

func (m Model) routeKey(k keyInput, s bindingScope) routedKey {
	if r, ok := k.(routedKey); ok {
		return r
	}
	raw := k.Key()
	key := k.String()
	if key == " " {
		key = "space"
	}
	return routedKey{raw, m.bindings().keyboardAction(s, key)}
}

// LoadKeybindings is invoked once at interactive startup, after the active
// config path has been resolved. No user-owned override is ever written.
func (m *Model) LoadKeybindings() {
	if m.configPath == "" {
		return
	}
	registry, err := loadBindings(filepath.Dir(m.configPath))
	m.bindingSet = registry
	if err != nil {
		m.bindingWarning = err.Error()
		m.status = "KEYBINDINGS WARNING · SEE HELP"
	}
}

// Presentation queries use action identity rather than a remembered shortcut.
// Short hints use the primary assignment; reference entries include aliases.
func (m Model) kLabel(id actionID) string {
	return strings.ToUpper(m.bindings().keyboardLabel(id, false))
}
func (m Model) kRef(ids ...actionID) string {
	var labels []string
	for _, id := range ids {
		if v := m.bindings().keyboardLabel(id, true); v != "" {
			labels = append(labels, v)
		}
	}
	return strings.Join(labels, " / ")
}
func (m Model) pLabel(id actionID) string { return m.bindings().controllerLabel(id) }
func (m Model) pRef(ids ...actionID) string {
	if len(ids) == 1 {
		switch ids[0] {
		case "open_setup", "open_guide", "open_about", "search", "save_to_playlist", "categories":
			return m.pLabel(ids[0])
		}
	}
	if len(ids) == 2 && ids[0] == "font_increase" && ids[1] == "font_decrease" {
		return strings.ReplaceAll(m.pLabel("font_increase"), "VIEW+", "View + ") + " / " + strings.TrimPrefix(m.pLabel("font_decrease"), "VIEW+")
	}
	if len(ids) == 1 && ids[0] == "quit" {
		return strings.ReplaceAll(strings.ReplaceAll(m.pLabel("quit"), "VIEW+", "View + "), "MENU", "Menu")
	}
	var labels []string
	for _, id := range ids {
		if v := m.pLabel(id); v != "" {
			labels = append(labels, strings.ReplaceAll(strings.ReplaceAll(v, "VIEW", "View"), "MENU", "Menu"))
		}
	}
	return strings.Join(labels, " / ")
}
func (m Model) acceptLabel() string {
	if m.activeText() != nil {
		return m.kLabel("text_accept")
	}
	return m.kLabel("confirm")
}
func (m Model) backLabel() string {
	if m.activeText() != nil {
		return m.kLabel("text_cancel")
	}
	return m.kLabel("back")
}
func (m Model) helpPadLabel() string {
	if m.activeText() != nil {
		return m.pLabel("contextual_help")
	}
	return m.pLabel("open_help")
}
func (m Model) directionLabel(horizontal bool) string {
	if m.controllerHints {
		if horizontal {
			return "←→"
		}
		return "↑↓"
	}
	a, b := m.kLabel("navigate_up"), m.kLabel("navigate_down")
	if horizontal {
		a, b = m.kLabel("navigate_left"), m.kLabel("navigate_right")
	}
	if (a == "↑" && b == "↓") || (a == "←" && b == "→") {
		return a + b
	}
	return a + "/" + b
}
