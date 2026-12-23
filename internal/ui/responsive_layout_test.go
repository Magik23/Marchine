package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
)

// Test adapters keep focused existing tests on the same production renderers,
// without re-running filtering during the production View.
func (m Model) renderMain(w, h int) string { return m.renderMainItems(w, h, m.filtered()) }
func (m Model) renderList(w, h int) string { return m.renderListItems(w, h, m.filtered()) }
func (m Model) renderDetail(w, h int) string {
	g, ok := m.selected()
	return m.renderDetailGame(w, h, g, ok)
}
func (m Model) renderSourceTabs(w int) string {
	count := 0
	if m.screen == screenLibrary {
		count = len(m.filtered())
	}
	return m.renderSourceTabsCount(w, count)
}

func TestResponsiveScreens(t *testing.T) {
	type size struct{ w, h int }
	sizes := []size{{80, 34}, {90, 36}, {116, 48}, {123, 48}, {124, 48}, {237, 79}, {80, 85}, {160, 40}}
	for _, dim := range sizes {
		for _, top := range []int{0, 1} {
			t.Run(fmt.Sprintf("%dx%d/top%d", dim.w, dim.h, top), func(t *testing.T) {
				cfg := config.Default()
				for i := 0; i < 80; i++ {
					name := fmt.Sprintf("Game %03d", i)
					cfg.Games = append(cfg.Games, config.GameConfig{Name: name, Command: "example.exe"})
					cfg.Playlists = append(cfg.Playlists, config.PlaylistConfig{Name: fmt.Sprintf("List %03d", i)})
				}
				base := NewModel(cfg, "", false, true)
				base.width, base.height = dim.w, dim.h
				base.source = library.SourceArcade
				base.loading = false
				base.arcade = []library.Game{{Name: "Test Arcade", ID: "mame:test", Source: library.SourceArcade, Year: "1991", Manufacturer: "Capcom", Category: "FIGHTING", Players: 2, Orientation: "H", Video: "384×224 · 59.64 Hz", Controls: "8-way joystick · 6 buttons"}}
				base.status = "EXTERNAL CATVER INVALID"
				base.cursor = 0
				base.playlistCursor = 79
				base.gamePickerCursor = 79
				base.playlistIndex = 0
				base.gamePickerAction = setupFieldRemoveGame
				base.setupField = setupFieldRemoveGame
				base.gameField, base.gameEditing = gameFieldWorkingDir, true
				base.gameBuffer = strings.Repeat("folder/", 30) + "TAIL"
				base.importPattern = strings.Repeat("folder/", 30) + "TAIL"
				base.playlistName = "New Collection"
				base.playlistEditIndex = -1
				for i := 0; i < 80; i++ {
					base.importCandidates = append(base.importCandidates, importCandidate{game: cfg.Games[i], kind: "EXE", path: "example.exe", selected: i == 79})
				}
				base.importCursor = 79
				cases := []struct {
					mode screenMode
					want []string
					change func(*Model)
				}{
					{screenLibrary, []string{"Test Arcade", "Capcom", "59.64 Hz", "EXTERNAL CATVER INVALID", "Q QUIT"}, nil},
					{screenLibrary, []string{"Hades", "Q QUIT"}, func(m *Model) { m.source = library.SourceGames }},
					{screenCategories, []string{"ARCADE CATEGORIES", "ENTER APPLY"}, nil},
					{screenSetup, []string{"ARCADE SETUP", "REMOVE GAME", "ESC RETURN"}, nil},
					{screenInfo, []string{"QUICK SETTINGS", "HIDE NON-ARCADE", "THEME", "O CREDITS"}, nil},
					{screenCredits, []string{"Pierre Dionne", "CatVer", "I INFO"}, nil},
					{screenPlaylists, []string{"List 079", "R RENAME", "D DELETE"}, nil},
					{screenPlaylistName, []string{"NEW PLAYLIST", "New Collection", "ENTER SAVE"}, nil},
					{screenPlaylistSave, []string{"SAVE TO PLAYLIST", "List 079", "ENTER/A ADD"}, nil},
					{screenGamePicker, []string{"Game 079", "Y YES", "REMOVE"}, func(m *Model) { m.gameDeletePending = true }},
					{screenGameEditor, []string{"WORKING DIRECTORY", "TAIL", "CTRL+S SAVE"}, nil},
					{screenGameImportPath, []string{"PATH OR PATTERN", "TAIL", "ENTER PREVIEW"}, nil},
					{screenGameImportPreview, []string{"Game 079", "80/80", "IMPORT 1 SELECTED", "Y YES"}, func(m *Model) { m.importConfirm = true }},
				}
				for i, tc := range cases {
					m := base
					m.screen = tc.mode
					if tc.change != nil {
						tc.change(&m)
					}
					view := m.viewWithTopGutter(top).Content
					if lipgloss.Width(view) != dim.w || lipgloss.Height(view) != dim.h {
						t.Fatalf("case %d: viewport %dx%d", i, lipgloss.Width(view), lipgloss.Height(view))
					}
					plain := ansi.Strip(view)
					for _, want := range tc.want {
						if !strings.Contains(plain, want) {
							t.Fatalf("case %d missing %q:\n%s", i, want, plain)
						}
					}
					lines := strings.Split(plain, "\n")
					if top == 0 && !strings.Contains(lines[dim.h-2], "F11 FULL/WINDOW") {
						t.Fatalf("case %d: missing anchored native fullscreen hint", i)
					}
					if tc.mode == screenLibrary {
						found := false
						for _, line := range lines {
							found = found || strings.Count(line, "└") >= 2 && strings.Count(line, "┘") >= 2
						}
						if !found {
							t.Fatalf("case %d: bottom panel borders clipped", i)
						}
					}
				}
				base.exitPending = true
				if !strings.Contains(ansi.Strip(base.viewWithTopGutter(top).Content), "EXIT MARCHINE?") {
					t.Fatal("exit confirmation lost at supported geometry")
				}
			})
		}
	}
}

func TestCompactInfoReferencePaging(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.width, m.height = 80, 34
	m.openInfo()
	var reference strings.Builder
	for page := 0; page < 8; page++ {
		plain := ansi.Strip(m.renderInfo(78, 25))
		if !strings.Contains(plain, "QUICK SETTINGS") || !strings.Contains(plain, "←/→ HELP") {
			t.Fatal("compact reference displaced settings")
		}
		reference.WriteString(plain)
		next, _ := m.Update(specialKey(tea.KeyRight))
		m = next.(Model)
	}
	for _, want := range []string{"ABOUT MARCHINE", "KEYBOARD SHORTCUTS", "CONTROLLER", "Prev / Next Letter", "View + Menu", "Font Larger / Smaller"} {
		if !strings.Contains(reference.String(), want) {
			t.Fatalf("help pages lost %q", want)
		}
	}
	before := m.infoHelpPage
	next, _ := m.Update(GamepadMsg{Action: gamepad.ActionLeft})
	m = next.(Model)
	if m.infoHelpPage != before-1 || m.infoSetting != infoSettingHideNonArcade {
		t.Fatal("controller help navigation changed quick settings")
	}
}

func TestNarrowFooterKeepsWholeActions(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	w, hint := m.footerGeometry(78, 0)
	footer := m.pageFooter(m.renderFooter(w), hint, w)
	if lipgloss.Width(footer) > 78 {
		t.Fatal("footer exceeds terminal")
	}
	for _, want := range []string{"P SAVE TO PLAYLIST", "C CATEGORIES", "TAB SOURCE", "Q QUIT", "F11 FULL/WINDOW"} {
		if !strings.Contains(ansi.Strip(footer), want) {
			t.Fatalf("compact footer lost action %q", want)
		}
	}
}
