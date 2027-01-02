package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
	"github.com/magik23/marchine/internal/mame"
)

func TestGameArgumentsQuotesAndRoundTrip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Linux-specific fixture; see Windows native tests")
	}
	input := `-window "My Game.exe" 'other file' "" /tmp/file`
	want := []string{"-window", "My Game.exe", "other file", "", "/tmp/file"}
	got, err := parseGameArguments(input)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("parseGameArguments = %#v, %v; want %#v", got, err, want)
	}
	roundTrip, err := parseGameArguments(formatGameArguments(want))
	if err != nil || !reflect.DeepEqual(roundTrip, want) {
		t.Fatalf("argument round trip = %#v, %v; want %#v", roundTrip, err, want)
	}
	for _, input := range []string{`"unterminated`, `'unterminated`, `trailing\`} {
		if _, err := parseGameArguments(input); err == nil {
			t.Fatalf("unbalanced arguments %q were accepted", input)
		}
	}
}

func TestSetupArcadeFirstAndGamesActions(t *testing.T) {
	m := NewModel(config.Default(), "", false, false)
	ui := m.renderSetup(122, 35)
	arcade := strings.Index(ui, "ARCADE SETUP")
	games := strings.Index(ui, "GAMES")
	if arcade < 0 || games < arcade {
		t.Fatalf("Setup should have ARCADE before GAMES")
	}
	for _, want := range []string{"ADD GAME", "EDIT GAME", "REMOVE GAME"} {
		if !strings.Contains(ui, want) {
			t.Fatalf("Setup missing %q", want)
		}
	}
	m.openSetup()
	m.setupField = setupFieldAddGame
	next, _ := m.updateSetup(specialKey(tea.KeyEnter))
	if next.(Model).screen != screenGameImportPath {
		t.Fatal("Add Games did not open path entry")
	}
	next, _ = next.(Model).Update(specialKey(tea.KeyDown))
	next, _ = next.(Model).Update(specialKey(tea.KeyEnter))
	if next.(Model).screen != screenGameEditor {
		t.Fatal("custom entry unavailable")
	}
}

func TestSetupRefreshNeverSavesPendingArcadeEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	cfg := config.Default()
	cfg.Arcade.ROMPaths = []string{"/roms/saved"}
	if err := config.Save(path, cfg); err != nil {
		t.Fatal(err)
	}
	m := NewModel(cfg, path, false, false)
	m.loading = false
	m.openSetup()
	m.setupField = setupFieldROM
	m.setupROM = "/roms/unsaved"
	m.setupMAME = "/tmp/unsaved-mame"

	next, cmd := m.updateSetup(textKey("r"))
	m = next.(Model)
	if cmd == nil || !m.loading {
		t.Fatal("R should start Arcade refresh without saving")
	}
	if m.cfg.Arcade.MAMECommand != cfg.Arcade.MAMECommand ||
		!reflect.DeepEqual(m.cfg.Arcade.ROMPaths, cfg.Arcade.ROMPaths) {
		t.Fatal("R applied pending Arcade edits to running config")
	}
	saved, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Arcade.MAMECommand != cfg.Arcade.MAMECommand ||
		!reflect.DeepEqual(saved.Arcade.ROMPaths, cfg.Arcade.ROMPaths) {
		t.Fatal("R changed saved Arcade settings")
	}

	// The Games section has no refresh action: games appear on save.
	m.loading = false
	m.setupField = setupFieldAddGame
	next, cmd = m.updateSetup(textKey("r"))
	if cmd != nil || next.(Model).loading {
		t.Fatal("R in Games Setup should not start Arcade refresh")
	}
}

func TestSetupAndRemovalShowConciseInstructions(t *testing.T) {
	m := NewModel(config.Default(), "", false, false)
	setup := ansiEscape.ReplaceAllString(m.renderSetup(122, 35), "")
	for _, want := range []string{"ARCADE SETUP", "GAMES SETUP", "LIBRARY 0 games"} {
		if !strings.Contains(setup, want) {
			t.Fatalf("Setup missing %q", want)
		}
	}
	for _, forbidden := range []string{"Ctrl+S saves paths", "R rescans library", "Enter edits Arcade paths", "R saves and refreshes", "auto-detect", "Changes appear immediately in GAMES."} {
		if strings.Contains(setup, forbidden) {
			t.Fatalf("obsolete Setup hint %q", forbidden)
		}
	}
	found := false
	for _, entry := range m.infoDirectory() {
		if entry.section == "SETUP & GAME EDITOR" && entry.key == "" && infoMatch(entry, "ROM auto-detect") && strings.Contains(entry.detail, "empty primary ROM path") {
			found = true
		}
	}
	if !found {
		t.Fatal("HELP missing searchable ROM auto-detection guidance")
	}
	m.cfg.Games = []config.GameConfig{{Name: "Example", Command: "/bin/true"}}
	m.openGamePicker(setupFieldRemoveGame)
	m.gameDeletePending = true
	confirm := ansiEscape.ReplaceAllString(m.View().Content, "")
	for _, want := range []string{"REMOVE GAME?", "Example", "YES", "NO"} {
		if !strings.Contains(confirm, want) {
			t.Fatalf("Remove confirmation missing %q", want)
		}
	}
	if strings.Contains(confirm, "Files remain untouched") {
		t.Fatal("Remove confirmation contains redundant file disclaimer")
	}
}

func TestAddEditRemoveConfiguredGame(t *testing.T) {
	path := filepath.Join(t.TempDir(), "marchine", "config.toml")
	cfg := config.Default()
	cfg.Arcade.ROMPaths = []string{"/roms/one", "/roms/two"}
	cfg.Games = []config.GameConfig{{Name: "Zebra", Command: "zebra"}}
	m := NewModel(cfg, path, false, false)
	m.loading = false
	m.source = library.SourceGames

	// Add and persist a game with an executable path and quoted argument.
	m.openGameEditor(-1)
	m.gameDraft = config.GameConfig{
		Name:       "Alpha",
		Command:    "/tmp/alpha.x86_64",
		Args:       []string{"--path", "/tmp/with spaces"},
		WorkingDir: "/tmp",
	}
	if cmd := m.saveConfiguredGame(); cmd == nil || m.themeNotice != "GAME ADDED" {
		t.Fatal("missing add notice")
	}
	if m.screen != screenSetup || len(m.games) != 2 || m.games[0].Name != "Alpha" {
		t.Fatalf("new game did not show immediately: %#v", m.games)
	}
	if setup := ansiEscape.ReplaceAllString(m.renderSetup(122, 35), ""); !strings.Contains(setup, "LIBRARY 2 games") {
		t.Fatal("Setup library count did not update after add")
	}
	loaded, err := config.Load(path)
	if err != nil || len(loaded.Games) != 2 || loaded.Games[1].Name != "Alpha" {
		t.Fatalf("added game not persisted: %#v, %v", loaded.Games, err)
	}
	if !reflect.DeepEqual(loaded.Arcade.ROMPaths, cfg.Arcade.ROMPaths) {
		t.Fatalf("game save altered Arcade paths: %#v", loaded.Arcade.ROMPaths)
	}

	// Picker displays sorted names, but preserves the original config index.
	m.openGamePicker(setupFieldEditGame)
	rows := m.configuredGames()
	if rows[0].name != "Alpha" || rows[0].index != 1 {
		t.Fatalf("picker lost config index: %#v", rows)
	}
	m.gamePickerCursor = 0
	next, _ := m.updateGamePicker(specialKey(tea.KeyEnter))
	m = next.(Model)
	if m.screen != screenGameEditor || m.gameIndex != 1 {
		t.Fatalf("editing wrong game: screen=%d index=%d", m.screen, m.gameIndex)
	}
	m.gameDraft.Name = "Beta"
	m.gameDraft.Command = "wine"
	m.gameDraft.Args = []string{"/tmp/game.exe"}
	if cmd := m.saveConfiguredGame(); cmd == nil || m.themeNotice != "GAME UPDATED" {
		t.Fatalf("missing edit notice: %s", m.status)
	}
	if len(m.games) != 2 || m.games[0].Name != "Beta" || m.games[0].Command != "wine" {
		t.Fatalf("edit didn't refresh library: %#v", m.games)
	}

	// Removal is non-destructive and requires explicit Y confirmation.
	m.openGamePicker(setupFieldRemoveGame)
	m.gamePickerCursor = 0
	next, _ = m.updateGamePicker(specialKey(tea.KeyEnter))
	m = next.(Model)
	if !m.gameDeletePending {
		t.Fatal("Remove Game should request confirmation")
	}
	next, _ = m.updateGamePicker(textKey("n"))
	m = next.(Model)
	if len(m.cfg.Games) != 2 || m.gameDeletePending {
		t.Fatal("N should cancel deletion")
	}
	next, _ = m.updateGamePicker(specialKey(tea.KeyEnter))
	m = next.(Model)
	next, _ = m.updateGamePicker(textKey("y"))
	m = next.(Model)
	if len(m.games) != 1 || m.games[0].Name != "Zebra" {
		t.Fatalf("removal failed: %#v", m.games)
	}
	if setup := ansiEscape.ReplaceAllString(m.renderSetup(122, 35), ""); !strings.Contains(setup, "LIBRARY 1 games") {
		t.Fatal("Setup library count did not update after removal")
	}
	loaded, err = config.Load(path)
	if err != nil || len(loaded.Games) != 1 || loaded.Games[0].Name != "Zebra" {
		t.Fatalf("removal not persisted: %#v, %v", loaded.Games, err)
	}
}

func TestGameEditorValidationAndCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.openGameEditor(-1)
	m.saveConfiguredGame()
	if m.screen != screenGameEditor || !strings.Contains(m.status, "NAME IS REQUIRED") {
		t.Fatalf("missing name wasn't rejected: %q", m.status)
	}
	m.gameDraft.Name = "Invalid"
	m.saveConfiguredGame()
	if m.screen != screenGameEditor || !strings.Contains(m.status, "EXECUTABLE IS REQUIRED") {
		t.Fatalf("missing executable wasn't rejected: %q", m.status)
	}
	next, _ := m.updateGameEditor(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.screen != screenSetup || len(m.cfg.Games) != 0 {
		t.Fatal("Esc should cancel without saving")
	}
}

func TestNewGameScreensMaintainFooterAtMinimumGeometry(t *testing.T) {
	cfg := config.Default()
	cfg.Games = []config.GameConfig{{Name: "First Game", Command: "/bin/true"}}
	m := NewModel(cfg, "", false, true)
	m.width, m.height = minTerminalWidth, minTerminalHeight
	m.openGamePicker(setupFieldEditGame)
	plain := ansiEscape.ReplaceAllString(m.View().Content, "")
	if !strings.Contains(plain, "FIRST") && !strings.Contains(plain, "First Game") {
		t.Fatalf("picker lost game name at minimum geometry")
	}
	if !strings.Contains(plain, "ESC BACK") {
		t.Fatalf("picker lost footer at minimum geometry")
	}
	m.openGameEditor(0)
	plain = ansiEscape.ReplaceAllString(m.View().Content, "")
	for _, want := range []string{"NAME", "EXECUTABLE", "ARGUMENTS", "WORKING DIRECTORY", "ESC CANCEL"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("editor lost %q at minimum geometry", want)
		}
	}
}

// Bracketed terminal paste is a dedicated Bubble Tea message. Ctrl+S must
// commit the active input before saving, without a separate Enter press.
func TestGameEditorPasteAndSaveActiveField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.openGameEditor(-1)
	m.gameDraft.Name = "Marchine Test"
	m.gameField = gameFieldCommand
	m.gameEditing = true
	m.gameBuffer = ""

	next, cmd := m.Update(tea.PasteMsg{Content: "/home/user/My Games/marchine"})
	m = next.(Model)
	if cmd != nil || m.gameBuffer != "/home/user/My Games/marchine" {
		t.Fatalf("paste was not inserted into active field: %q", m.gameBuffer)
	}

	// Ctrl+C must never quit an active editor or lose the unsaved field.
	next, cmd = m.updateGameEditor(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	m = next.(Model)
	if cmd != nil || !m.gameEditing || m.gameBuffer != "/home/user/My Games/marchine" {
		t.Fatal("Ctrl+C exited or erased active game field")
	}

	next, cmd = m.updateGameEditor(tea.KeyPressMsg(tea.Key{Code: 's', Mod: tea.ModCtrl}))
	m = next.(Model)
	if cmd == nil || m.themeNotice != "GAME ADDED" || m.screen != screenSetup {
		t.Fatalf("Ctrl+S in active field did not save: screen=%d", m.screen)
	}
	saved, err := config.Load(path)
	if err != nil || len(saved.Games) != 1 || saved.Games[0].Command != "/home/user/My Games/marchine" {
		t.Fatalf("active game field was not persisted: %#v, %v", saved.Games, err)
	}
}

func TestGameEditorInvalidArgumentsStayEditableOnSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.openGameEditor(-1)
	m.gameDraft.Name = "Test"
	m.gameDraft.Command = "code"
	m.gameField = gameFieldArgs
	m.gameEditing = true
	m.gameBuffer = `"unterminated`
	next, cmd := m.updateGameEditor(tea.KeyPressMsg(tea.Key{Code: 's', Mod: tea.ModCtrl}))
	m = next.(Model)
	if cmd != nil || m.screen != screenGameEditor || !m.gameEditing || m.gameBuffer != `"unterminated` {
		t.Fatal("invalid arguments unexpectedly saved or discarded active input")
	}
	if !strings.Contains(m.status, "GAME ARGUMENTS:") {
		t.Fatalf("expected validation error, got %q", m.status)
	}
}

func TestArcadeSetupPasteAndSaveActiveField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	m := NewModel(config.Default(), path, false, false)
	m.openSetup()
	m.setupField = setupFieldMAME
	m.setupEditing = true
	m.setupBuffer = ""
	next, cmd := m.Update(tea.PasteMsg{Content: "/opt/mame custom/mame"})
	m = next.(Model)
	if cmd != nil || m.setupBuffer != "/opt/mame custom/mame" {
		t.Fatalf("Arcade field paste failed: %q", m.setupBuffer)
	}
	next, cmd = m.updateSetupEdit(tea.KeyPressMsg(tea.Key{Code: 's', Mod: tea.ModCtrl}))
	m = next.(Model)
	if cmd == nil || m.themeNotice != "PATHS SAVED" || m.setupEditing || m.cfg.Arcade.MAMECommand != "/opt/mame custom/mame" {
		t.Fatal("Ctrl+S in Arcade field did not apply and save")
	}
	saved, err := config.Load(path)
	if err != nil || saved.Arcade.MAMECommand != "/opt/mame custom/mame" {
		t.Fatalf("Arcade paste was not persisted: %#v, %v", saved.Arcade, err)
	}
}

func TestRemoveAllConfiguredGamesRequiresConfirmationAndPreservesFiles(t *testing.T) {
	base := t.TempDir()
	cfgPath := filepath.Join(base, "marchine", "config.toml")
	launcher := filepath.Join(base, "Steam Game.desktop")
	if err := os.WriteFile(launcher, []byte("[Desktop Entry]\nType=Application\nName=Steam Game\nExec=steam steam://rungameid/123\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.Theme = "amber"
	cfg.Arcade.ROMPaths = []string{"/roms/one", "/roms/two"}
	for i := 0; i < 200; i++ {
		cfg.Games = append(cfg.Games, config.GameConfig{Name: fmt.Sprintf("Game %03d", i), Command: "gio", Args: []string{"launch", launcher}})
	}
	if err := config.Save(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	m := NewModel(cfg, cfgPath, false, false)
	m.openGamePicker(setupFieldRemoveGame)
	if !strings.Contains(ansiEscape.ReplaceAllString(m.renderGamePickerFooter(122), ""), "A REMOVE ALL") {
		t.Fatal("Remove All shortcut is not visible in footer")
	}

	// A only opens a warning, never deletes anything immediately.
	next, _ := m.updateGamePicker(textKey("a"))
	m = next.(Model)
	if !m.gameDeletePending || !m.gameDeleteAllPending || len(m.cfg.Games) != 200 {
		t.Fatal("A must request, but not execute, Remove All")
	}
	plain := ansiEscape.ReplaceAllString(m.View().Content, "")
	for _, text := range []string{"REMOVE ALL 200 GAMES", "no files deleted", "YES", "NO"} {
		if !strings.Contains(plain, text) {
			t.Fatalf("Remove All warning missing %q", text)
		}
	}
	next, _ = m.updateGamePicker(specialKey(tea.KeyEscape))
	m = next.(Model)
	if m.gameDeletePending || m.gameDeleteAllPending || len(m.cfg.Games) != 200 {
		t.Fatal("Esc should cancel Remove All")
	}
	loaded, err := config.Load(cfgPath)
	if err != nil || len(loaded.Games) != 200 {
		t.Fatalf("cancellation changed saved library: %d games, %v", len(loaded.Games), err)
	}

	// Y confirms one atomic save clearing the GAMES list only.
	next, _ = m.updateGamePicker(textKey("a"))
	m = next.(Model)
	next, _ = m.updateGamePicker(textKey("y"))
	m = next.(Model)
	if len(m.cfg.Games) != 0 || len(m.games) != 0 || m.screen != screenSetup || m.setupField != setupFieldRemoveGame {
		t.Fatalf("Remove All did not refresh screen and library: games=%d entries=%d screen=%v", len(m.cfg.Games), len(m.games), m.screen)
	}
	if !strings.Contains(m.status, "200 ENTRIES REMOVED") {
		t.Fatalf("expected visible success feedback: %q", m.status)
	}
	loaded, err = config.Load(cfgPath)
	if err != nil || len(loaded.Games) != 0 || loaded.Theme != cfg.Theme || !reflect.DeepEqual(loaded.Arcade.ROMPaths, cfg.Arcade.ROMPaths) {
		t.Fatalf("Remove All affected other config: %+v, %v", loaded, err)
	}
	if _, err := os.Stat(launcher); err != nil {
		t.Fatalf("Remove All touched a .desktop shortcut file: %v", err)
	}
}

func TestRemoveAllOnlyInRemovePickerAndDemoProtected(t *testing.T) {
	cfg := config.Default()
	cfg.Games = []config.GameConfig{{Name: "Only game", Command: "/bin/true"}}
	m := NewModel(cfg, filepath.Join(t.TempDir(), "config.toml"), false, true)
	m.openGamePicker(setupFieldEditGame)
	next, _ := m.updateGamePicker(textKey("a"))
	m = next.(Model)
	if m.gameDeletePending || m.gameDeleteAllPending {
		t.Fatal("Remove All shortcut must do nothing from EDIT GAME")
	}
	m.openGamePicker(setupFieldRemoveGame)
	next, _ = m.updateGamePicker(textKey("a"))
	m = next.(Model)
	next, _ = m.updateGamePicker(textKey("y"))
	m = next.(Model)
	if len(m.cfg.Games) != 1 || !strings.Contains(m.status, "DISABLED IN DEMO MODE") || m.gameDeletePending {
		t.Fatal("demo mode unexpectedly allowed Remove All")
	}
}

func TestRemoveAllFailedSaveLeavesGameListIntact(t *testing.T) {
	cfg := config.Default()
	cfg.Games = []config.GameConfig{{Name: "Safe", Command: "/bin/true"}}
	base := t.TempDir()
	notDir := filepath.Join(base, "a-file")
	if err := os.WriteFile(notDir, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := NewModel(cfg, filepath.Join(notDir, "config.toml"), false, false)
	m.openGamePicker(setupFieldRemoveGame)
	next, _ := m.updateGamePicker(textKey("a"))
	m = next.(Model)
	next, _ = m.updateGamePicker(textKey("y"))
	m = next.(Model)
	if len(m.cfg.Games) != 1 || len(m.games) != 1 || m.screen != screenGamePicker || !strings.Contains(m.status, "GAME REMOVE FAILED") {
		t.Fatalf("failed save changed game library: %+v status=%q", m.cfg.Games, m.status)
	}
}

func TestControllerRemoveAllNeedsTwoActions(t *testing.T) {
	cfg := config.Default()
	cfg.Games = []config.GameConfig{{Name: "Controller game", Command: "/bin/true"}}
	m := NewModel(cfg, filepath.Join(t.TempDir(), "config.toml"), false, false)
	m.openGamePicker(setupFieldRemoveGame)
	next, _ := m.updateGamepad(gamepad.ActionMenu)
	m = next.(Model)
	if !m.gameDeleteAllPending || len(m.cfg.Games) != 1 {
		t.Fatal("Menu must request Remove All without saving")
	}
	next, _ = m.updateGamepad(gamepad.ActionBack)
	m = next.(Model)
	if m.gameDeletePending || m.gameDeleteAllPending || len(m.cfg.Games) != 1 {
		t.Fatal("controller Back must cancel Remove All")
	}
	next, _ = m.updateGamepad(gamepad.ActionMenu)
	m = next.(Model)
	next, _ = m.updateGamepad(gamepad.ActionConfirm)
	m = next.(Model)
	if m.gameDeletePending || m.gameDeleteAllPending || len(m.cfg.Games) != 1 {
		t.Fatal("controller Confirm must not bypass explicit deletion confirmation")
	}
	next, _ = m.updateGamepad(gamepad.ActionMenu)
	m = next.(Model)
	// The deliberate keyboard Y remains a valid explicit confirmation.
	next, _ = m.updateGamePicker(textKey("y"))
	m = next.(Model)
	if m.gameDeletePending || len(m.cfg.Games) != 0 {
		t.Fatal("keyboard Y failed to confirm Remove All")
	}
}

func TestSetupOperationFeedback(t *testing.T) {
	m := NewModel(config.Default(), filepath.Join(t.TempDir(), "config.toml"), false, false)
	m.openSetup()
	m.width, m.height = minTerminalWidth, minTerminalHeight
	for _, status := range []string{"SETUP SAVE FAILED: denied", "ARCADE INDEX ERROR: missing", "NO ROMS FOUND", "FIELD UPDATED · CTRL+S TO SAVE", "IMPORT COMPLETE · 2 ADDED · 1 SKIPPED"} {
		m.status = status
		if !strings.Contains(ansiEscape.ReplaceAllString(m.View().Content, ""), status) {
			t.Fatalf("missing Setup feedback %q", status)
		}
	}
	next, cmd := m.Update(arcadeLoadedMsg{Refresh: true})
	m = next.(Model)
	if cmd == nil || m.themeNotice != "ARCADE REFRESHED" {
		t.Fatal("missing refresh notice")
	}
	m.themeNotice = ""
	next, cmd = m.Update(arcadeLoadedMsg{Refresh: true, Result: mame.Result{Warning: "NO ROMS FOUND"}})
	m = next.(Model)
	if cmd == nil || m.themeNotice != "" || m.setupFeedback() != "NO ROMS FOUND" {
		t.Fatal("warning treated as success")
	}
	m.cfg.Games = []config.GameConfig{{Name: "Example", Command: "example.exe"}}
	if cmd := m.removeAllConfiguredGames(); cmd == nil || m.themeNotice != "GAMES CLEARED" {
		t.Fatal("missing clear notice")
	}
}

func TestSetupLibraryCountsFollowHeadings(t *testing.T) {
	m := NewModel(config.Default(), "", false, false)
	m.arcade = []library.Game{{Name: "Arcade test"}}
	m.games = []library.Game{{Name: "Native test"}, {Name: "Second test"}}
	for _, version := range []string{"", "0.288"} {
		m.arcadeMeta.MAMEVersion = version
		plain := ansiEscape.ReplaceAllString(m.renderSetup(122, 45), "")
		previous := -1
		for _, want := range []string{"ARCADE SETUP", "LIBRARY 1 games", "EMULATOR EXECUTABLE", "GAMES SETUP", "LIBRARY 2 games", "ADD GAMES", "REMOVE GAME"} {
			pos := strings.Index(plain, want)
			if pos <= previous {
				t.Fatalf("missing or misplaced %q: %s", want, plain)
			}
			previous = pos
		}
		if version != "" && !strings.Contains(plain, "LIBRARY 1 games  ·  "+version) {
			t.Fatal("Arcade version missing from library count")
		}
	}
}

func TestSetupInlinePathStatus(t *testing.T) {
	cfg := config.Default()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Arcade.MAMECommand = exe
	rom := t.TempDir()
	cfg.Arcade.ROMPaths = []string{rom}
	m := NewModel(cfg, "", false, false)
	plain := func() string { return ansiEscape.ReplaceAllString(m.renderSetup(122, 45), "") }
	for _, want := range []string{"EMULATOR EXECUTABLE · OK", "PRIMARY ROM PATH · OK"} {
		if !strings.Contains(plain(), want) {
			t.Fatalf("missing %q", want)
		}
	}
	if strings.Count(plain(), rom) != 1 {
		t.Fatal("ROM path duplicated")
	}
	m.setupROM = filepath.Join(rom, "missing")
	if !strings.Contains(plain(), "PRIMARY ROM PATH · NOT FOUND · UNSAVED") {
		t.Fatal("missing draft status")
	}
	m.setupROM = ""
	if !strings.Contains(plain(), "PRIMARY ROM PATH · AUTO-DETECT · UNSAVED") {
		t.Fatal("missing auto-detect status")
	}
	m.setupField, m.setupEditing = setupFieldROM, true
	if !strings.Contains(plain(), "PRIMARY ROM PATH · EDITING") {
		t.Fatal("stale status during editing")
	}
}
