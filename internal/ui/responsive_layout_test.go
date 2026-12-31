package ui

import (
	"fmt"
	"strings"
	"testing"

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
					mode   screenMode
					want   []string
					change func(*Model)
				}{
					{screenLibrary, []string{"Test Arcade", "Capcom", "EXTERNAL CATVER INVALID", "Q QUIT"}, nil},
					{screenLibrary, []string{"Hades", "Q QUIT"}, func(m *Model) { m.source = library.SourceGames }},
					{screenCategories, []string{"ARCADE CATEGORIES", "ENTER APPLY"}, nil},
					{screenSetup, []string{"ARCADE SETUP", "REMOVE GAME", "ESC BACK"}, nil},
					{screenInfo, []string{"/ SEARCH", "DISPLAY", "O ABOUT"}, nil},
					{screenAppearance, []string{"APPEARANCE", "Themes", "Backgrounds"}, nil},
					{screenCredits, []string{"Pierre Dionne", "CatVer", "I HELP"}, nil},
					{screenPlaylists, []string{"List 079", "R RENAME", "D DELETE"}, nil},
					{screenPlaylistName, []string{"NEW PLAYLIST", "New Collection", "ENTER SAVE"}, nil},
					{screenPlaylistSave, []string{"SAVE TO PLAYLIST", "List 079", "ENTER ADD"}, nil},
					{screenGamePicker, []string{"Game 079", "Y YES", "REMOVE"}, func(m *Model) { m.gameDeletePending = true }},
					{screenGameEditor, []string{"WORKING DIRECTORY", "TAIL", "CTRL+S SAVE"}, nil},
					{screenGameImportPath, []string{"PATH OR PATTERN", "TAIL", "ENTER EDIT"}, nil},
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
					// Optional arcade metadata must remain available when space permits.
					if i == 0 && dim.w == 237 && dim.h == 79 {
						if !strings.Contains(plain, "59.64 Hz") {
							t.Fatal("spacious arcade detail lost refresh rate")
						}
					}
					for _, want := range tc.want {
						if !strings.Contains(plain, want) {
							t.Fatalf("case %d missing %q:\n%s", i, want, plain)
						}
					}
					lines := strings.Split(plain, "\n")
					if top == 0 && !strings.Contains(lines[dim.h-2], "F11 FULL") {
						t.Fatalf("case %d: missing anchored native fullscreen hint", i)
					}
					if tc.mode == screenLibrary {
						found := false
						for _, line := range lines {
							found = found || strings.Count(line, "└") >= 2 && strings.Count(line, "┘") >= 2
						}
						if !found {
							t.Fatalf("case %d: bottom panel borders clipped:\n%s", i, plain)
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
	reference := allInfoPages(m, 78, 25)
	for _, want := range []string{"DISPLAY", "BASIC NAVIGATION", "CONTROLLER", "Prev / Next Letter", "View + Menu", "Font Larger / Smaller"} {
		if !strings.Contains(reference, want) {
			t.Fatalf("help lost %q", want)
		}
	}
	next, _ := m.Update(GamepadMsg{Action: gamepad.ActionDown})
	m = next.(Model)
	if m.infoHelpPage != 1 {
		t.Fatal("controller must scroll one row")
	}

}

func TestNarrowFooterKeepsWholeActions(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	w, hint := m.footerGeometry(78, 0)
	footer := m.pageFooter(m.renderFooter(w), hint, w)
	if lipgloss.Width(footer) > 78 {
		t.Fatal("footer exceeds terminal")
	}
	for _, want := range []string{"C CATEGORIES", "TAB SOURCE", "S SETUP", "Q QUIT", "F11 FULL"} {
		if !strings.Contains(ansi.Strip(footer), want) {
			t.Fatalf("compact footer lost action %q", want)
		}
	}
}

func TestLibraryASCIIPanelWidths(t *testing.T) {
	for _, width := range []int{78, 90, 110, 112, 120, 150, 170, 200, 240, 317, 360} {
		left, right := mainPanelWidths(width, true)
		if left < 44 || right < 32 || left+right+2 != width || right > sculpturePanelWidth() {
			t.Fatalf("width %d: panels %d/%d", width, left, right)
		}
		if width >= sculpturePanelWidth()+46 && right != sculpturePanelWidth() {
			t.Fatalf("width %d: native artwork width not reserved", width)
		}
	}
}

func TestLibraryASCIIArtworkFit(t *testing.T) {
	for _, width := range []int{90, 120, 150, 237} {
		_, right := mainPanelWidths(width, true)
		art := FightstickSculpture(right-4, 22, ThemeByName("violet"))
		if (art != "") != (width >= sculpturePanelWidth()+46) {
			t.Fatalf("width %d: unexpected artwork visibility", width)
		}
	}
}

func TestMetadataOnlyPanelReclaimsWidth(t *testing.T) {
	for _, width := range []int{78, 110, 112, 150, 237} {
		left, right := mainPanelWidths(width, false)
		if left < 44 || right < 32 || right > 48 || left+right+2 != width {
			t.Fatalf("metadata-only width %d: %d/%d", width, left, right)
		}
	}
}

func TestLibraryArtworkTransitions(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.source = library.SourceArcade
	m.loading = false
	m.arcade = []library.Game{{Name: "Test Arcade", ID: "mame:test", Source: library.SourceArcade, Year: "1991", Manufacturer: "Capcom"}}
	_, artH := sculptureDimensions()
	for _, top := range []int{0, 1} {
		for h := 34; h <= 85; h++ {
			m.width, m.height = 150, h
			plain := ansi.Strip(m.viewWithTopGutter(top).Content)
			rows := 0
			artLines := fightstickPlainLines()
			for _, line := range strings.Split(plain, "\n") {
				if rows < len(artLines) && strings.Contains(line, artLines[rows]) {
					rows++
				}
			}
			// Also detect a cropped asset that lacks its first row.
			if rows == 0 {
				for _, artLine := range artLines {
					if strings.Contains(plain, artLine) {
						t.Fatalf("height %d top %d: artwork fragment without first row", h, top)
					}
				}
			}
			if rows != 0 && rows != artH {
				t.Fatalf("height %d top %d: partial artwork %d rows", h, top, rows)
			}
			if rows != 0 && lipgloss.Height(m.renderHeader(148, h-1-top)) == 1 {
				t.Fatal("artwork survived compact header")
			}
			for _, hint := range []string{"C CATEGORIES", "Q QUIT"} {
				if !strings.Contains(plain, hint) {
					t.Fatalf("height %d lost %s", h, hint)
				}
			}
			if h == 85 && rows != artH {
				t.Fatal("large viewport lost sculpture")
			}
		}
	}
}

func TestLibraryArtworkSelectionStable(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.status = "READY"
	pc := library.Game{Name: "Stable title", Source: library.SourceGames}
	rich := pc
	rich.PCMetadata = &library.PCMetadata{Year: "2023", Developer: "Developer", Genre: "Action", Mode: "Local multiplayer", Description: strings.Repeat("Explore the city. ", 8)}
	arcade := library.Game{Name: pc.Name, Source: library.SourceArcade}
	long := arcade
	long.Year, long.Manufacturer = "1991", strings.Repeat("Manufacturer ", 8)
	long.Category, long.Players = strings.Repeat("Category ", 10), 2
	long.Orientation, long.Video, long.Controls = "H", strings.Repeat("Video ", 15), "Joystick"
	for _, source := range []library.Source{library.SourceGames, library.SourceArcade, library.SourcePlaylists} {
		m.source = source
		games := []library.Game{pc, rich}
		if source == library.SourceArcade {
			games = []library.Game{arcade, long}
		} else if source == library.SourcePlaylists {
			games = append(games, arcade, long)
		}
		for _, width := range []int{80, 124, 150} {
			for height := 24; height <= 60; height++ {
				var first string
				for i := range games {
					m.cursor = i
					plain := ansi.Strip(m.renderMainItemsWithArtwork(width, height, games, true))
					// The title appears in the list too; inspect the right panel only.
					var signature string
					for row, line := range strings.Split(plain, "\n") {
						if strings.Contains(line, fightstickPlainLines()[0]) {
							signature += fmt.Sprintf("art:%d;", row)
						}
						cells := strings.Split(line, "│")
						if len(cells) >= 5 && strings.TrimSpace(cells[len(cells)-2]) == "Stable title" {
							signature += fmt.Sprintf("title:%d;", row)
						}
					}
					if i == 0 {
						first = signature
					} else if signature != first {
						t.Fatalf("%s %dx%d selection %d: %q != %q", source, width, height, i, signature, first)
					}
					if signature == "" {
						t.Fatal("missing detail title")
					}
				}
			}
		}
	}
}

func TestArtworkPriorityOverOptionalMetadata(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.status = "READY"
	_, artH := sculptureDimensions()
	for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
		m.source = source
		g := library.Game{Name: "Priority title", Source: library.SourceArcade, Year: "1991", Manufacturer: "Capcom", Category: "Fighting", Players: 2, Orientation: "H", Video: "384x224", Controls: "Joystick"}
		if source == library.SourceGames {
			g.Source = library.SourceGames
			g.PCMetadata = &library.PCMetadata{Year: "2023", Developer: "Developer", Genre: "Action", Description: "A long description."}
		}
		height := artH + 6
		if source == library.SourcePlaylists {
			height++
		}
		m.cursor = 0
		view := m.renderMainItemsWithArtwork(150, height, []library.Game{g}, true)
		plain := ansi.Strip(view)
		if !strings.Contains(plain, fightstickPlainLines()[0]) || !strings.Contains(plain, fightstickPlainLines()[artH-1]) {
			t.Fatalf("%s: optional metadata displaced artwork", source)
		}
		if lipgloss.Height(view) != height {
			t.Fatalf("%s: panel overflow: %d", source, lipgloss.Height(view))
		}
	}
}

func TestSharedDetailPanelSpacing(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.status = "READY"
	_, artH := sculptureDimensions()
	for _, source := range []library.Source{library.SourceArcade, library.SourceGames, library.SourcePlaylists} {
		m.source = source
		for _, gameSource := range []library.Source{library.SourceArcade, library.SourceGames} {
			g := library.Game{Name: "Spacing title", Source: gameSource, Year: "1991", Manufacturer: "Developer", PCMetadata: &library.PCMetadata{Year: "2023", Developer: "Developer", Genre: "Action"}}
			for _, height := range []int{artH + 6, artH + 12, 60} {
				lines := strings.Split(ansi.Strip(m.renderDetailGameWithArtwork(70, height, g, true, true)), "\n")
				cell := func(row int) string { return strings.TrimSpace(strings.Trim(lines[row], "│")) }
				if cell(artH+1) != strings.Repeat("─", 68) || cell(artH+2) != g.Name || cell(artH+3) != "" {
					t.Fatalf("%s/%s height %d: inconsistent artwork separator/title spacing", source, gameSource, height)
				}
				for row := artH + 3; row < len(lines)-1; row++ {
					if strings.Contains(cell(row), "──") {
						t.Fatalf("unexpected title underline at row %d", row)
					}
				}
			}
		}
	}
}

func TestNarrowDetailWrapsWithoutArtwork(t *testing.T) {
	m := NewModel(config.Default(), "", false, true)
	m.status = "READY"
	m.source = library.SourceGames
	g := library.Game{Name: "Skinny and Franko Fists of Violence", Source: library.SourceGames, PCMetadata: &library.PCMetadata{Year: "2023", Developer: "Blue Sunset Games and Console Labs", Genre: "Action Adventure Casual", Mode: "Local multiplayer", Description: "Gameplay and themes: Arcade, Metroidvania, Side Scroller, Story Rich, 2D."}}
	for _, width := range []int{78, 90, 108} {
		_, right := mainPanelWidths(width, false)
		view := m.renderDetailGameWithArtwork(right, 24, g, true, false)
		plain := ansi.Strip(view)
		if lipgloss.Width(view) != right || lipgloss.Height(view) != 24 || strings.Contains(plain, "…") {
			t.Fatalf("clipped or overflowing detail: %s", plain)
		}
		var rows []string
		for _, line := range strings.Split(plain, "\n")[1:23] {
			rows = append(rows, strings.TrimSpace(strings.Trim(line, "│")))
		}
		text := strings.Join(strings.Fields(strings.Join(rows, " ")), " ")
		for _, want := range []string{g.Name, g.PCMetadata.Developer, g.PCMetadata.Mode, g.PCMetadata.Description} {
			if !strings.Contains(text, want) {
				t.Fatalf("missing %q: %s", want, text)
			}
		}
	}
}
