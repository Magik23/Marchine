package ui

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/gamepad"
	"github.com/magik23/marchine/internal/library"
	"github.com/magik23/marchine/internal/mame"
)

type arcadeLoadedMsg struct {
	IndexKey string
	Result   mame.Result
	Err      error
	Refresh  bool
}

type launchFinishedMsg struct {
	Name              string
	Err               error
	RestoreFullscreen bool
	DesktopHandoff    bool
}

type displayRotateFinishedMsg struct {
	Err error
}

// Platform-specific display rotation runs asynchronously.
func rotateDisplayCmd() tea.Cmd {
	return func() tea.Msg {
		return displayRotateFinishedMsg{Err: platformRotateDisplay()}
	}
}

type screenMode int

const (
	screenLibrary screenMode = iota
	screenSetup
	screenInfo
	screenCredits
	screenCategories
	screenGamePicker
	screenGameEditor
	screenGameImportPath
	screenGameImportPreview
	screenPlaylists
	screenPlaylistName
	screenPlaylistSave
	screenAppearance
	screenGuide
)

const (
	filterAll       = "ALL"
	filterArcade    = "ARCADE ONLY"
	filterVertical  = "VERTICAL"
	filterNonArcade = "NON - ARCADE"
)

const (
	setupFieldMAME = iota
	setupFieldROM
	setupFieldAddGame
	setupFieldEditGame
	setupFieldRemoveGame
	setupFieldCount
)

type Model struct {
	Version                string
	letterJump             string
	letterJumpOrigin       int
	cfg                    config.Config
	configPath             string
	theme                  Theme
	games                  []library.Game
	gameMetadataGeneration uint64
	gameMetadataLoading    bool
	gameMetadataRefreshing bool
	arcade                 []library.Game
	source                 library.Source
	filter                 string
	pcFilter               string
	cursor                 int
	search                 string
	searchMode             bool
	searchOrigin           string
	searchOriginCursor     int
	searchOriginID         string
	width                  int
	height                 int

	loading                bool
	arcadeRefreshing       bool
	playlistRefreshPending refreshSources
	playlistRefreshFailure string
	arcadeStale            bool
	forceRescan            bool
	arcadeMeta             mame.Result
	status                 string
	statusID               uint64
	arcadeIndexError       string
	lastLaunch             string
	launching              bool
	gameReturnCursor       tea.Cmd
	rotating               bool
	demo                   bool

	exitPending    bool
	exitYes        bool
	screen         screenMode
	overlayHistory []screenMode
	setupField     int
	setupEditing   bool
	setupBuffer    string
	setupMAME      string
	setupROM       string

	gamePickerAction     int
	gamePickerCursor     int
	gameDeletePending    bool
	gameDeleteAllPending bool
	gameIndex            int // config.Games index; -1 means Add
	gameAddFromImport    bool
	gameImportOrigin     *importCandidate // exact-file discovery; nil for custom and existing entries
	importEditCursor     int
	gameDraft            config.GameConfig
	gameField            int
	gameEditing          bool
	gameBuffer           string

	importEditing        bool
	importCustomSelected bool
	importBuffer         string
	importPattern        string
	importCandidates     []importCandidate
	importCursor         int
	importConfirm        bool
	importSkipped        int

	playlistIndex         int // -1 means playlist manager, >=0 means open playlist
	playlistResumeCursor  int
	playlistResumeSearch  string
	playlistResumeGameID  string
	playlistCursor        int
	playlistEditIndex     int
	playlistName          string
	playlistSaveGame      library.Game
	playlistDeletePending bool
	playlistRemovePending bool
	playlistRemoveID      string

	categoryCursor      int
	guideHelpAnchor     infoAnchor
	guideChapter        int
	guideOffset         int
	guideReading        bool
	infoHelpPage        int
	infoSearching       bool
	infoQuery           string
	infoPreviousQuery   string
	infoOrigin          infoAnchor
	virtualSearch       bool
	virtualKey          int
	virtualUpper        bool
	virtualSymbols      bool
	virtualOrigin       string
	virtualOriginCursor int
	editCursor          int // rune offset from the end of the active draft
	suspendedEdit       suspendedTextEdit
	controllerHints     bool
	confirmYes          bool
	themeNotice         string
	themeNoticeID       uint64
	themeSaveFailed     bool
	appearanceGroup     int
	appearanceCursor    [2]int

	bindingSet             *bindingRegistry
	bindingWarning         string
	libraryScroll          scrollHold
	rotationCenterPending  bool
	rotationCenterID       uint64
	rotationCenterAttempts int
}

func NewModel(cfg config.Config, configPath string, forceRescan, demo bool) Model {
	if strings.TrimSpace(configPath) == "" {
		configPath, _ = config.ConfigPath()
	}
	setupMAME := cfg.Arcade.MAMECommand
	if p, err := exec.LookPath(setupMAME); err == nil {
		setupMAME = p
	}
	setupROM := ""
	if len(cfg.Arcade.ROMPaths) > 0 {
		setupROM = cfg.Arcade.ROMPaths[0]
	}

	// Protect legacy config when NewModel is called directly (e.g. in tests).
	// Normal application startup already assigns these during config.Load.
	identityErr := cfg.EnsureGameIDs()
	m := Model{
		playlistIndex:    -1,
		cfg:              cfg,
		configPath:       configPath,
		theme:            ThemeByName(cfg.Theme),
		source:           library.SourceGames,
		loading:          cfg.Arcade.Enabled && !demo,
		forceRescan:      forceRescan,
		arcadeRefreshing: cfg.Arcade.Enabled && !demo && forceRescan,
		status:           "READY",
		demo:             demo,
		setupMAME:        setupMAME,
		setupROM:         setupROM,
	}
	m.reloadGames()
	if identityErr != nil {
		m.setStatus("GAME ID ERROR: " + identityErr.Error())
	}

	if demo {
		m.arcade = demoArcade()
		m.games = demoGames()
		m.loading = false
		m.arcadeMeta = mame.Result{MAMEVersion: "0.289", Warning: "DEMO MODE"}
	}
	if strings.EqualFold(cfg.StartupSource, "arcade") && (cfg.Arcade.Enabled || demo) {
		m.source = library.SourceArcade
		if demo && cfg.Arcade.HideJunk {
			m.filter = filterArcade
		}
	}
	return m
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.initialCommands(), m.statusExpiryCmd())
}

func (m Model) initialCommands() tea.Cmd {
	if m.loading {
		return tea.Batch(m.loadArcadeCmd(m.forceRescan), m.gameMetadataCmd())
	}
	return m.gameMetadataCmd()
}

func (m Model) loadArcadeCmd(force bool) tea.Cmd {
	cfg := m.cfg.Arcade
	path := m.configPath
	key := mame.IndexKey(cfg)
	return func() tea.Msg {
		res, err := mame.Load(cfg, force, path)
		return arcadeLoadedMsg{IndexKey: key, Result: res, Err: err, Refresh: force}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if expired, ok := msg.(statusExpiredMsg); ok {
		if expired.id == m.statusID {
			m.setStatus("READY")
		}
		return m, nil
	}
	next, cmd := m.update(msg)
	updated := next.(Model)
	if updated.statusID != m.statusID || (m.statusIsActiveProgress() && !updated.statusIsActiveProgress()) {
		cmd = tea.Batch(cmd, updated.statusExpiryCmd())
	}
	return updated, cmd
}

func (m Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case gameMetadataLoadedMsg:
		return m.finishGameMetadata(msg)
	case themeNoticeExpiredMsg:
		if msg.id == m.themeNoticeID {
			m.themeNotice = ""
		}
		return m, nil

	case rotationCenterTickMsg:
		if msg.id != m.rotationCenterID || !m.rotationCenterPending || m.rotating {
			return m, nil
		}
		pending, retry := platformReconcileRotationCenter()
		m.rotationCenterPending = pending
		if retry && m.rotationCenterAttempts < 8 {
			m.rotationCenterAttempts++
			cmd := m.queueRotationCenter()
			return m, cmd
		}
		return m, nil
	case tea.FocusMsg:
		// A Steam splash window or Alt+Tab can precede the real return.
		// Keep checking on focus events until browsing resumes.
		refresh := m.gameReturnCursor
		if m.rotationCenterPending && !m.rotating {
			m.rotationCenterAttempts = 0
			cmd := m.queueRotationCenter()
			return m, tea.Batch(cmd, refresh)
		}
		return m, refresh
	case tea.WindowSizeMsg:
		var anchor infoAnchor
		guideAnchor := 0
		if m.screen == screenGuide && m.guideReading {
			guideAnchor = m.guideReadingAnchor()
		}
		if m.screen == screenInfo {
			if !m.infoSearching {
				anchor = m.infoPageAnchor()
			}
		}
		m.width, m.height = msg.Width, msg.Height
		if m.screen == screenGuide && m.guideReading {
			m.guideOffset = m.guideRestoreOffset(guideAnchor)
		}
		if m.screen == screenInfo {
			if !m.infoSearching {
				m.infoHelpPage = m.infoRestorePage(anchor)
			}
		}
		if m.rotationCenterPending && !m.rotating {
			m.rotationCenterAttempts = 0
			cmd := m.queueRotationCenter()
			return m, cmd
		}
		return m, nil

	case arcadeLoadedMsg:
		m.loading = false
		m.arcadeRefreshing = false
		if msg.IndexKey != "" && msg.IndexKey != mame.IndexKey(m.cfg.Arcade) {
			m.arcadeStale = true
			m.setStatus("ARCADE SETTINGS CHANGED · REFRESH REQUIRED")
			cmd := m.finishArcadeRefresh(msg, m.status)
			return m, cmd
		}
		if msg.Err != nil {
			m.arcadeIndexError = "ARCADE INDEX ERROR: " + msg.Err.Error()
			m.setStatus(m.arcadeIndexError)
			cmd := m.finishArcadeRefresh(msg, m.status)
			return m, cmd
		}
		selected, hadSelection := m.selected()
		m.arcadeStale = false
		m.arcadeIndexError = ""
		m.arcadeMeta = msg.Result
		// A refresh may finish while the category overlay (or an overlay
		// above it) is open. Preserve the highlighted category by identity,
		// not its old position in a possibly shorter/reordered menu.
		previousCategories := m.filters()
		previousCategory := previousCategories[min(max(0, m.categoryCursor), len(previousCategories)-1)]
		m.arcade = msg.Result.Games
		if m.source == library.SourceArcade {
			// Reclassification may remove the active genre entirely. Preserve
			// the scope, but don't strand the user in a vanished category.
			if !slices.Contains(m.filters(), m.activeFilter()) {
				m.filter = ""
			}
			m.categoryCursor = 0
			for i, category := range m.filters() {
				if category == m.activeFilter() {
					m.categoryCursor = i
				}
			}
			for i, category := range m.filters() {
				if category == previousCategory {
					m.categoryCursor = i
					break
				}
			}
		}
		if m.source == library.SourceArcade && m.filter == "" && m.cfg.Arcade.HideJunk {
			m.filter = filterArcade
		}
		if msg.Result.Warning != "" {
			m.setStatus(msg.Result.Warning)
		} else if msg.Result.FromCache {
			m.setStatus(fmt.Sprintf("ARCADE READY · %d GAMES · CACHE", len(m.arcade)))
		} else {
			m.setStatus(fmt.Sprintf("ARCADE READY · %d GAMES", len(m.arcade)))
		}
		if hadSelection {
			for i, game := range m.filtered() {
				if game.ID == selected.ID {
					m.cursor = i
					break
				}
			}
		}
		m.normalizeCursor()
		failure := msg.Result.Warning
		if failure == "" && msg.Result.FromCache {
			failure = "ARCADE REFRESH INCOMPLETE · SAVED LIBRARY KEPT"
		}
		cmd := m.finishArcadeRefresh(msg, failure)
		return m, cmd

	case launchFinishedMsg:
		m.launching = false
		SetGamepadSuspended(false)

		m.lastLaunch = msg.Name
		if msg.Err != nil {
			m.gameReturnCursor = nil
			m.setStatus("LAUNCH FAILED: " + msg.Err.Error())
		} else if msg.DesktopHandoff {
			// Desktop activation normally hands off to another process and exits
			// before the game does. Do not refocus fullscreen Marchine over
			// the new window or claim the game has already returned.
			m.setStatus("LAUNCH REQUEST SENT · " + strings.ToUpper(msg.Name))
			return m, m.gameReturnCursor
		} else {
			m.setStatus("RETURNED FROM " + strings.ToUpper(msg.Name))
		}

		if m.gameReturnCursor != nil {
			// The direct child may have exited with Marchine already active.
			return m, m.gameReturnCursor
		}
		return m, restoreMarchineWindowCmd(msg.RestoreFullscreen)

	case fullscreenFinishedMsg:
		if msg.Err != nil {
			m.setStatus("FULLSCREEN: " + msg.Err.Error())
		} else if m.rotationCenterPending && !m.rotating {
			m.rotationCenterAttempts = 0
			cmd := m.queueRotationCenter()
			return m, cmd
		}
		return m, nil

	case footFontZoomFinishedMsg:
		if msg.Err != nil {
			m.setStatus(platformZoomError(msg.Err))
		}
		return m, nil

	case displayRotateFinishedMsg:
		m.rotating = false
		switch {
		case msg.Err == nil:
			m.setStatus("READY")
			cmd := m.showTemporaryNotice("DISPLAY ROTATED")
			if runtime.GOOS == "windows" {
				m.rotationCenterPending = true
				m.rotationCenterAttempts = 0
				centerCmd := m.queueRotationCenter()
				return m, tea.Batch(cmd, centerCmd)
			}
			return m, cmd
		case errors.Is(msg.Err, exec.ErrNotFound):
			m.setStatus(platformRotateUnavailable())
		default:
			m.setStatus("DISPLAY ROTATE FAILED: " + msg.Err.Error())
		}
		return m, nil

	case tea.PasteMsg:
		if m.confirmationPending() || m.launching || m.rotating {
			return m, nil
		}
		if field := m.activeText(); field != nil {
			m.insertText(field, msg.Content, m.textLimit())
			if m.screen == screenLibrary {
				m.cursor = 0
			}
			return m, nil
		}

	case GamepadMsg:
		if msg.Native && !acceptNativeGamepad() {
			return m, nil
		}
		action := m.bindings().controllerAction(m.controllerScope(), msg.Action)
		if action == gamepad.ActionNone {
			return m, nil
		}
		if !m.launching {
			m.gameReturnCursor = nil
		}
		return m.updateGamepad(action)

	case tea.BlurMsg, tea.KeyReleaseMsg:
		m.libraryScroll = scrollHold{}
		return m, nil
	case tea.KeyPressMsg:
		return m.dispatchKeyboard(m.routeKey(msg, m.bindingScope()))
	case routedKey:
		return m.dispatchKeyboard(msg)
	}
	return m, nil
}

func (m Model) dispatchKeyboard(msg routedKey) (tea.Model, tea.Cmd) {
	// A handoff need not open a window. Resume normal browsing without
	// carrying a pending refresh into an unrelated app switch.
	if !m.launching && msg.id != "" && !msg.Key().IsRepeat {
		m.gameReturnCursor = nil
	}
	if m.screen != screenLibrary || m.searchMode || m.confirmationPending() || m.launching || m.rotating || (msg.id != "navigate_up" && msg.id != "navigate_down") {
		m.libraryScroll = scrollHold{}
	}
	if (msg.id == "back" || msg.id == "text_cancel" || msg.id == "confirm_no" || msg.id == "confirm" || msg.id == "text_accept") && msg.Key().IsRepeat {
		return m, nil
	}
	if m.exitPending {
		if msg.Key().IsRepeat {
			return m, nil
		}
		return m.updateExit(msg)
	}
	if m.launching || m.rotating {
		return m, nil
	}
	// Foot uses Ctrl+Shift+C/V for clipboard operations. Ignore Ctrl+C
	// throughout Marchine rather than interpreting it as Quit. Handle it
	// before screen dispatch, including when the terminal is too small.
	if msg.id == "ignore_copy" {
		if (m.screen == screenSetup && m.setupEditing) ||
			(m.screen == screenGameEditor && m.gameEditing) ||
			(m.screen == screenGameImportPath) ||
			(m.screen == screenLibrary && m.searchMode) {
			m.setStatus("PASTE WITH CTRL+SHIFT+V")
		}
		return m, nil
	}

	if runtime.GOOS == "windows" && msg.id == "rotate_display" && !m.confirmationPending() {
		return m.requestRotation()
	}

	if ((msg.id == "toggle_hints" && m.activeText() == nil) || (msg.id == "text_toggle_hints" && m.activeText() != nil && !m.virtualSearch)) && !m.confirmationPending() {
		if msg.Key().IsRepeat {
			return m, nil
		}
		return m.toggleFooterHints()
	}
	if m.confirmationPending() && (msg.Key().IsRepeat || (m.width > 0 && m.height > 0 && terminalTooSmall(m.width, m.height))) {
		return m, nil
	}

	if m.confirmationPending() {
		switch msg.id {
		case "exit_no":
			m.confirmYes = false
			return m, nil
		case "exit_yes":
			m.confirmYes = true
			return m, nil
		case "exit_toggle":
			m.confirmYes = !m.confirmYes
			return m, nil
		case "exit_accept":
			if m.confirmYes {
				msg = actionKey("confirm_yes")
			} else {
				msg = actionKey("confirm_no")
			}
		case "confirm_yes", "confirm_no":
		default:
			return m, nil
		}
	}

	// Removal from a playlist is a deliberate two-step action. Never remove
	// underlying ROMs or launchers, and don't let unrelated keys act while pending.
	if m.screen == screenLibrary && m.source == library.SourcePlaylists && m.playlistRemovePending {
		switch msg.id {
		case "confirm_yes":
			cmd := m.removePlaylistSelected()
			m.playlistRemovePending = false
			m.playlistRemoveID = ""
			return m, cmd
		case "confirm_no":
			m.playlistRemovePending = false
			m.playlistRemoveID = ""
			m.setStatus("READY")
		}
		return m, nil
	}

	// Keyboard index navigation must match controller preview/confirm/cancel.
	if m.letterJump != "" && m.screen == screenLibrary && !m.searchMode {
		switch msg.id {
		case "previous_letter":
			m.cycleJumpLetter(-1)
			return m, nil
		case "next_letter":
			m.cycleJumpLetter(1)
			return m, nil
		case "confirm":
			cmd := m.confirmJumpLetter()
			return m, cmd
		case "back":
			m.cancelJumpLetter()
			return m, nil
		default:
			m.letterJump = ""
			m.setStatus("READY")
		}
	}

	// Match CLIAMP-style responsive behavior: while the terminal is below
	// Marchine's minimum usable geometry, hide the app and ignore launcher
	// actions. Resizing restores the exact previous state.
	if m.width > 0 && m.height > 0 && terminalTooSmall(m.width, m.height) {
		switch msg.id {
		case "quit":
			if m.activeText() == nil && !m.confirmationPending() {
				return m.requestExit()
			}
		}
		return m, nil
	}

	if msg.id == "open_guide" {
		if m.screen == screenGuide {
			return m.updateGuide(msg)
		}
		if m.canOpenGuide() && !msg.Key().IsRepeat {
			m.openGuide()
			return m, nil
		}
	}
	// F1 is safe during text entry; I remains literal text or Import.
	if m.contextualHelpActive() && !m.infoSearching && !m.virtualSearch {
		if key := msg.id; key == "open_help" || key == "contextual_help" {
			if !msg.Key().IsRepeat {
				m.closeOverlay()
			}
			return m, nil
		}
	}
	if m.canOpenContextualHelp() && (msg.id == "open_help" || msg.id == "contextual_help") {
		if !msg.Key().IsRepeat {
			m.openInfo()
		}
		return m, nil
	}
	// HELP from GUIDE returns to the existing reference (including its
	// filter/anchor), or opens contextual HELP above the suspended operation.
	if m.screen == screenGuide && (msg.id == "open_help" || msg.id == "contextual_help") && !msg.Key().IsRepeat {
		if len(m.overlayHistory) > 0 {
			parent := m.overlayHistory[len(m.overlayHistory)-1]
			if parent == screenInfo {
				m.closeOverlay()
				return m, nil
			}
			probe := m
			probe.screen = parent
			if probe.canOpenContextualHelp() {
				m.closeOverlay()
				return m.Update(actionKey("open_help"))
			}
		}
	}
	if m.canThemeShortcut() {
		var target screenMode
		switch msg.id {
		case "open_help", "contextual_help":
			target = screenInfo
		case "open_setup":
			target = screenSetup
		case "open_appearance":
			target = screenAppearance
		case "open_about":
			target = screenCredits
		}
		if target != screenLibrary {
			if msg.Key().IsRepeat {
				return m, nil
			}
			m.switchSection(target)
			return m, nil
		}
	}
	if m.canCycleTheme() {
		switch msg.id {
		case "next_theme":
			cmd := m.cycleTheme()
			return m, cmd
		case "previous_theme":
			cmd := m.stepTheme(-1)
			return m, cmd
		}
	}
	if m.screen == screenGuide {
		return m.updateGuide(msg)
	}
	if m.screen == screenAppearance {
		return m.updateAppearance(msg)
	}
	if m.screen == screenPlaylists {
		return m.updatePlaylists(msg)
	}
	if m.screen == screenPlaylistName {
		return m.updatePlaylistName(msg)
	}
	if m.screen == screenPlaylistSave {
		return m.updatePlaylistSave(msg)
	}
	if m.screen == screenCategories {
		return m.updateCategories(msg)
	}
	if m.screen == screenGamePicker {
		return m.updateGamePicker(msg)
	}
	if m.screen == screenGameEditor {
		return m.updateGameEditor(msg)
	}
	if m.screen == screenGameImportPath {
		return m.updateGameImportPath(msg)
	}
	if m.screen == screenGameImportPreview {
		return m.updateGameImportPreview(msg)
	}
	if m.screen == screenInfo {
		return m.updateInfo(msg)
	}
	if m.screen == screenCredits {
		return m.updateCredits(msg)
	}
	if m.screen == screenSetup {
		if m.setupEditing {
			return m.updateSetupEdit(msg)
		}
		return m.updateSetup(msg)
	}
	if m.searchMode {
		return m.updateSearch(msg)
	}

	key := msg.id
	switch key {
	case "quit":
		return m.requestExit()
	case "cycle_source":
		m.toggleSource()
	case "save_to_playlist":
		m.openPlaylistSave()
	case "remove_playlist_item":
		if m.source == library.SourcePlaylists && m.playlistIndex >= 0 && !m.playlistRemovePending {
			if game, ok := m.selected(); ok {
				m.playlistRemoveID = game.ID
				m.playlistRemovePending = true
				m.confirmYes = false
				m.setStatus("CONFIRM PLAYLIST ITEM REMOVAL")
			}
		}

	case "categories":
		if m.source != library.SourcePlaylists {
			m.openCategories()
		}
	case "navigate_up":
		m.moveLibraryScroll(-1, msg.Key().IsRepeat, false, time.Now())
	case "navigate_down":
		m.moveLibraryScroll(1, msg.Key().IsRepeat, false, time.Now())
	case "previous_letter":
		m.cycleJumpLetter(-1)
	case "next_letter":
		m.cycleJumpLetter(1)
	case "page_up":
		m.moveCursor(-m.pageSize())
	case "page_down":
		m.moveCursor(m.pageSize())
	case "first":
		m.cursor = 0
	case "last":
		if n := len(m.filtered()); n > 0 {
			m.cursor = n - 1
		}
	case "search":
		m.beginLibrarySearch()
	case "back":
		if m.search != "" {
			m.search = ""
			m.cursor = 0
		} else if m.source == library.SourcePlaylists && m.playlistIndex >= 0 {
			m.screen = screenPlaylists
			m.clearPlaylistResume()
			m.search = ""
			m.cursor = 0
			m.letterJump = ""
			m.setStatus("PLAYLISTS")
		} else {
			return m.requestExit()
		}
	case "hide_non_arcade":
		cmd := m.toggleHideNonArcade()
		return m, cmd
	case "refresh_arcade":
		cmd := m.refreshLibrary()
		return m, cmd
	case "confirm":
		if runtime.GOOS == "windows" && m.launching {
			return m, nil
		}
		if g, ok := m.selected(); ok {
			if g.Source == library.SourceArcade && m.arcadeStale {
				m.setStatus("ARCADE SETTINGS CHANGED · REFRESH REQUIRED")
				return m, nil
			}
			if g.Command == "" {
				m.setStatus("GAME UNAVAILABLE · " + g.Name)
				return m, nil
			}
			m.setStatus("LAUNCHING · " + strings.ToUpper(g.Name))

			m.launching = true
			m.gameReturnCursor = nil
			if g.Source != library.SourceArcade {
				m.gameReturnCursor = gameCursorCmd()
			}
			SetGamepadSuspended(true)

			name := g.Name
			restoreFullscreen := marchineHyprlandFullscreen()

			if g.Source != library.SourceArcade && platformLaunchHandoff(g.Command) {
				command, args, workingDir := g.Command, append([]string(nil), g.Args...), g.WorkingDir
				return m, func() tea.Msg {
					return launchFinishedMsg{
						Name: name, Err: launchPlatformHandoff(command, args, workingDir),
						RestoreFullscreen: restoreFullscreen, DesktopHandoff: true,
					}
				}
			}

			// Arcade/MAME is graphical, so keep Marchine's terminal UI alive
			// behind the game instead of handing the terminal over to MAME.
			if g.Source == library.SourceArcade || runtime.GOOS == "windows" {
				command := g.Command
				args := append([]string(nil), g.Args...)
				workingDir := g.WorkingDir
				arcade := g.Source == library.SourceArcade

				return m, func() tea.Msg {
					cmd := exec.Command(command, args...)
					if workingDir != "" {
						cmd.Dir = workingDir
					}
					err := runGameProcess(cmd, arcade)

					return launchFinishedMsg{
						Name:              name,
						Err:               err,
						RestoreFullscreen: restoreFullscreen,
					}
				}
			}

			// Generic GAMES entries keep the existing terminal-handoff behavior.
			cmd := exec.Command(g.Command, g.Args...)
			if g.WorkingDir != "" {
				cmd.Dir = g.WorkingDir
			}

			desktopHandoff := isDesktopGameLaunch(g.Command, g.Args)
			return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
				return launchFinishedMsg{
					Name:              name,
					Err:               err,
					RestoreFullscreen: restoreFullscreen,
					DesktopHandoff:    desktopHandoff,
				}
			})
		}
	}
	return m, nil
}

func (m *Model) toggleHideNonArcade() tea.Cmd {
	// Remember the selected game, not just its list index: hiding entries
	// changes the indexes of games that remain visible.
	before := m.filtered()
	previousCursor := m.cursor
	next := m.cfg
	next.Arcade.HideJunk = !next.Arcade.HideJunk
	if !m.demo {
		if err := config.SaveChecked(m.configPath, &next); err != nil {
			m.setStatus("FILTER SAVE FAILED: " + err.Error())
			return m.showTemporaryNotice("FILTER NOT SAVED")
		}
	}
	m.cfg = next

	// H changes the visibility of non-arcade games within the current
	// category (including VERTICAL); it must not discard that selection.
	// Only the broad ALL / ARCADE ONLY / NON - ARCADE views are replaced
	// when toggling Hide Non-Arcade, as before.
	switch m.filter {
	case "", filterAll, filterArcade, filterNonArcade:
		if m.cfg.Arcade.HideJunk {
			m.filter = filterArcade
		} else {
			m.filter = ""
		}
	}
	if m.cfg.Arcade.HideJunk {
		m.setStatus("HIDE NON-ARCADE · ON")
	} else {
		m.setStatus("HIDE NON-ARCADE · OFF")
	}
	m.categoryCursor = 0
	for i, category := range m.filters() {
		if category == m.activeFilter() {
			m.categoryCursor = i
			break
		}
	}

	// Keep the same game selected if it survived. If it was hidden, select
	// the next surviving game in the old list order, or the previous one
	// when there is no next game. The list renderer follows m.cursor.
	after := m.filtered()
	m.cursor = 0
	if previousCursor >= 0 && previousCursor < len(before) && len(after) > 0 {
		positions := make(map[string]int, len(after))
		for i, game := range after {
			positions[game.ID] = i
		}

		if i, ok := positions[before[previousCursor].ID]; ok {
			m.cursor = i
		} else {
			found := false
			for i := previousCursor + 1; i < len(before); i++ {
				if next, ok := positions[before[i].ID]; ok {
					m.cursor = next
					found = true
					break
				}
			}
			if !found {
				for i := previousCursor - 1; i >= 0; i-- {
					if previous, ok := positions[before[i].ID]; ok {
						m.cursor = previous
						break
					}
				}
			}
		}
	}
	if m.cfg.Arcade.HideJunk {
		return m.showTemporaryNotice("ARCADE ONLY")
	}
	return m.showTemporaryNotice("ALL GAMES")
}

func (m *Model) openCategories() {
	if m.source != library.SourceArcade && m.source != library.SourceGames {
		return
	}
	filters := m.filters()
	m.categoryCursor = 0
	for i, f := range filters {
		if f == m.activeFilter() {
			m.categoryCursor = i
			break
		}
	}
	m.screen = screenCategories
	m.searchMode = false
	m.setStatus("CATEGORIES")
}

func (m Model) updateCategories(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindCategories)
	filters := m.filters()
	if len(filters) == 0 {
		m.screen = screenLibrary
		m.setStatus("READY")
		return m, nil
	}

	m.categoryCursor = min(max(0, m.categoryCursor), len(filters)-1)
	switch msg.id {
	case "quit":
		return m.requestExit()
	case "back", "categories":
		m.screen = screenLibrary
		m.setStatus("READY")
	case "hide_non_arcade":
		if m.source != library.SourceArcade {
			return m, nil
		}
		cmd := m.toggleHideNonArcade()
		return m, cmd
	case "navigate_up":
		m.categoryCursor--
		if m.categoryCursor < 0 {
			m.categoryCursor = len(filters) - 1
		}
	case "navigate_down":
		m.categoryCursor++
		if m.categoryCursor >= len(filters) {
			m.categoryCursor = 0
		}
	case "first":
		m.categoryCursor = 0
	case "last":
		m.categoryCursor = len(filters) - 1
	case "confirm":
		choice := filters[m.categoryCursor]
		var cmd tea.Cmd
		changed := m.source == library.SourceArcade && ((choice == filterAll && m.cfg.Arcade.HideJunk) ||
			(choice == filterArcade && !m.cfg.Arcade.HideJunk))
		if changed {
			before := m.cfg.Arcade.HideJunk
			cmd = m.toggleHideNonArcade()
			if m.cfg.Arcade.HideJunk == before {
				// Failed persistence must not apply a contradictory scope.
				return m, cmd
			}
		}
		if m.source == library.SourceGames {
			m.pcFilter = choice
		} else if choice == filterAll {
			m.filter = ""
		} else {
			m.filter = choice
		}
		m.search = ""
		m.cursor = 0
		m.screen = screenLibrary
		if !changed {
			m.setStatus("READY")
		}
		return m, cmd
	}
	return m, nil
}

// openOverlay remembers the current screen so Esc can return to where the
// user actually came from. Switching back to the immediate previous overlay
// unwinds history instead of building an Info/Credits loop.
func (m *Model) openOverlay(target screenMode) bool {
	if m.screen == target {
		return true
	}
	n := len(m.overlayHistory)
	if n > 0 && m.overlayHistory[n-1] == target {
		m.overlayHistory = m.overlayHistory[:n-1]
		m.screen = target
		return true
	}
	m.overlayHistory = append(m.overlayHistory, m.screen)
	m.screen = target
	return false
}

func (m *Model) closeOverlay() {
	n := len(m.overlayHistory)
	if n == 0 {
		m.screen = screenLibrary
		return
	}
	previous := m.screen
	m.screen = m.overlayHistory[n-1]
	m.overlayHistory = m.overlayHistory[:n-1]
	if previous == screenInfo {
		m.restoreTextEdit()
	}
	if previous == screenGuide && m.screen == screenInfo {
		m.infoHelpPage = m.infoRestorePage(m.guideHelpAnchor)
	}
}

// Section destinations share one library return point, not a stack.
// Setup drafts live in the model and must survive switching destinations.
func (m *Model) switchSection(target screenMode) {
	previous := m.screen
	if previous == screenGuide && len(m.overlayHistory) > 0 && m.overlayHistory[len(m.overlayHistory)-1] == target {
		m.closeOverlay()
		return
	}
	root := screenLibrary
	if m.source == library.SourcePlaylists && m.playlistIndex < 0 {
		root = screenPlaylists
	}
	m.overlayHistory = nil
	m.screen = root
	if previous == target {
		return
	}
	switch target {
	case screenInfo:
		m.openInfo()
	case screenSetup:
		mame, rom := m.setupMAME, m.setupROM
		m.openSetup()
		m.setupMAME, m.setupROM = mame, rom
	case screenAppearance:
		m.openAppearance()
	case screenCredits:
		m.openCredits()
	}
}

// Nested Help suspends an operation without replacing its drafts or history.
func (m Model) contextualHelpActive() bool {
	if m.screen != screenInfo || len(m.overlayHistory) == 0 {
		return false
	}
	switch m.overlayHistory[len(m.overlayHistory)-1] {
	case screenSetup, screenGamePicker, screenGameEditor, screenGameImportPath, screenGameImportPreview, screenPlaylistName, screenPlaylistSave:
		return true
	}
	return false
}

func (m Model) canOpenContextualHelp() bool {
	if m.confirmationPending() || m.launching || m.rotating {
		return false
	}
	switch m.screen {
	case screenSetup:
		return m.setupEditing
	case screenGamePicker, screenGameEditor, screenGameImportPath, screenGameImportPreview, screenPlaylistName, screenPlaylistSave:
		return true
	}
	return false
}

func (m *Model) openInfo() {
	if m.screen != screenInfo && m.canOpenContextualHelp() {
		m.suspendTextEdit()
	}
	returning := m.openOverlay(screenInfo)
	m.searchMode = false
	if !returning {
		m.infoHelpPage = 0
		m.infoSearching = false
		m.infoQuery = ""
		m.infoPreviousQuery = ""
		m.virtualSearch = false
	}
}

func (m Model) updateInfo(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, m.bindingScope())
	if m.infoSearching {
		return m.updateInfoSearch(msg)
	}
	switch msg.id {
	case "quit":
		return m.requestExit()
	case "navigate_up":
		m.infoHelpPage--
	case "navigate_down":
		m.infoHelpPage++
	case "navigate_left", "page_up":
		w, h := m.infoGeometry()
		m.infoHelpPage -= m.infoCapacity(w, h)
	case "navigate_right", "page_down":
		w, h := m.infoGeometry()
		m.infoHelpPage += m.infoCapacity(w, h)
	case "first":
		m.infoHelpPage = 0
	case "last":
		m.infoHelpPage = int(^uint(0) >> 1)
	case "search":
		m.beginInfoSearch()
	case "back":
		if m.infoQuery != "" {
			m.infoQuery = ""
			m.infoHelpPage = 0
			return m, nil
		}
		m.closeOverlay()
		if m.status == "" {
			m.setStatus("READY")
		}
	}
	w, h := m.infoGeometry()
	m.infoHelpPage = infoPageStart(m.infoHelpPage, len(m.infoRows(w-6, m.infoQuery)), m.infoCapacity(w, h))
	return m, nil
}

func (m *Model) openCredits() {
	m.openOverlay(screenCredits)
	m.searchMode = false
}

func (m Model) updateCredits(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindCredits)
	switch msg.id {
	case "quit":
		return m.requestExit()
	case "back":
		m.closeOverlay()
		m.setStatus("READY")
	}
	return m, nil
}

func (m *Model) openSetup() {
	// Setup is a destination; discard INFO/CREDITS return history.
	m.overlayHistory = nil
	m.screen = screenSetup
	m.setupEditing = false
	m.virtualSearch = false
	m.setupBuffer = ""
	if strings.TrimSpace(m.setupMAME) == "" {
		m.setupMAME = m.cfg.Arcade.MAMECommand
	}
	if strings.TrimSpace(m.setupROM) == "" && len(m.cfg.Arcade.ROMPaths) > 0 {
		m.setupROM = m.cfg.Arcade.ROMPaths[0]
	}
	m.setStatus("ARCADE SETUP")
}

func (m Model) updateSetup(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindSetup)
	key := msg.id
	switch key {
	case "quit":
		return m.requestExit()
	case "back":
		m.screen = screenLibrary
		if m.source == library.SourcePlaylists && m.playlistIndex < 0 {
			m.screen = screenPlaylists
		}
		m.setStatus("READY")
	case "navigate_up", "previous_field":
		m.setupField = (m.setupField - 1 + setupFieldCount) % setupFieldCount
	case "navigate_down", "next_field":
		m.setupField = (m.setupField + 1) % setupFieldCount
	case "confirm":
		switch m.setupField {
		case setupFieldMAME, setupFieldROM:
			m.setupEditing = true
			m.editCursor = 0
			if m.setupField == setupFieldMAME {
				m.setupBuffer = m.setupMAME
			} else {
				m.setupBuffer = m.setupROM
			}
		case setupFieldAddGame:
			m.openGameImport()
		case setupFieldEditGame:
			m.openGamePicker(setupFieldEditGame)
		case setupFieldRemoveGame:
			m.openGamePicker(setupFieldRemoveGame)
		}
	case "save_configuration":
		if m.setupField >= setupFieldAddGame {
			m.setStatus("SELECT ADD, EDIT OR REMOVE GAME")
			return m, nil
		}
		return m.saveSetup()
	case "refresh_arcade":
		// Setup always refreshes ARCADE using saved values, never drafts.
		if m.setupField >= setupFieldAddGame {
			return m, nil
		}
		cmd := m.refreshArcadeLibrary()
		return m, cmd
	}
	return m, nil
}

func (m Model) updateSetupEdit(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindSetupText)
	key := msg.id
	switch key {
	case "text_cancel":
		m.setupEditing = false
		m.virtualSearch = false
		m.setupBuffer = ""
		return m, nil
	case "text_accept", "save_configuration":
		if m.setupField == setupFieldMAME {
			m.setupMAME = strings.TrimSpace(m.setupBuffer)
		} else {
			m.setupROM = strings.TrimSpace(m.setupBuffer)
		}
		m.setupEditing = false
		m.virtualSearch = false
		m.setupBuffer = ""
		if key == "save_configuration" {
			return m.saveSetup()
		}
		m.setStatus("FIELD UPDATED · " + m.kLabel("save_configuration") + " TO SAVE")
		if m.controllerHints {
			m.setStatus("FIELD UPDATED · " + m.pLabel("save_configuration") + " TO SAVE")
		}
		return m, nil
	default:
		m.editText(&m.setupBuffer, msg, 0)
	}
	return m, nil
}

// Save the Arcade settings only; refreshing the index is a separate action.
func (m Model) saveSetup() (tea.Model, tea.Cmd) {
	if m.demo {
		m.setStatus("DEMO MODE · SETTINGS NOT WRITTEN")
		return m, nil
	}
	mameCommand := strings.TrimSpace(m.setupMAME)
	if resolved, err := exec.LookPath(m.cfg.Arcade.MAMECommand); err == nil && mameCommand == resolved {
		mameCommand = m.cfg.Arcade.MAMECommand
	}
	if mameCommand != m.cfg.Arcade.MAMECommand {
		mameCommand = config.InputPath(mameCommand)
	}
	if mameCommand == "" {
		mameCommand = "mame"
	}
	next := m.cfg
	next.Arcade.Enabled = true
	next.Arcade.MAMECommand = mameCommand

	// Setup intentionally edits only the primary ROM path. Preserve any
	// additional paths that were configured manually instead of silently
	// collapsing a multi-path configuration to one entry. Clearing the primary
	// field is explicit: it restores MAME rompath auto-detection and clears the
	// configured list.
	rom := strings.TrimSpace(m.setupROM)
	if len(m.cfg.Arcade.ROMPaths) == 0 || rom != m.cfg.Arcade.ROMPaths[0] {
		rom = config.InputPath(rom)
	}
	if rom == "" {
		next.Arcade.ROMPaths = nil
	} else {
		paths := []string{rom}
		seen := map[string]bool{rom: true}
		if len(m.cfg.Arcade.ROMPaths) > 1 {
			for _, existing := range m.cfg.Arcade.ROMPaths[1:] {
				existing = strings.TrimSpace(existing)
				if existing == "" || seen[existing] {
					continue
				}
				seen[existing] = true
				paths = append(paths, existing)
			}
		}
		next.Arcade.ROMPaths = paths
	}

	// The typed paths above are resolved once. Config saves preserve literal tokens.
	next.Normalize()

	if err := config.SaveChecked(m.configPath, &next); err != nil {
		m.setStatus("SETUP SAVE FAILED: " + err.Error())
		return m, nil
	}

	changed := mame.IndexKey(m.cfg.Arcade) != mame.IndexKey(next.Arcade)
	m.cfg = next
	// Keep the visible old index, but never launch it with incompatible paths.
	// Refresh remains an explicit action, as before.
	if changed {
		m.arcadeStale = true
	}
	m.setStatus("ARCADE SETTINGS SAVED")
	if m.arcadeStale {
		m.setStatus(m.status + " · REFRESH REQUIRED")
	}
	return m, m.showTemporaryNotice("PATHS SAVED")
}

func (m *Model) beginLibrarySearch() {
	if m.searchMode {
		return
	}
	m.searchOrigin = m.search
	m.searchOriginCursor = m.cursor
	m.searchOriginID = ""
	if g, ok := m.selected(); ok {
		m.searchOriginID = g.ID
	}
	m.letterJump = ""
	m.searchMode = true
	m.editCursor = 0
	m.setStatus("SEARCH")
}

func (m Model) librarySearchOrigin() Model {
	m.search = m.searchOrigin
	m.cursor = m.searchOriginCursor
	m.searchMode = false
	m.virtualSearch = false
	items := m.filtered()
	if m.searchOriginID != "" {
		for i, g := range items {
			if g.ID == m.searchOriginID {
				m.cursor = i
				break
			}
		}
	}
	m.cursor = min(max(0, m.cursor), max(0, len(items)-1))
	return m
}

func (m Model) updateSearch(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindSearchText)
	key := msg.id
	switch key {
	case "text_cancel", "text_accept":
		if key == "text_cancel" {
			m = m.librarySearchOrigin()
		}
		m.virtualSearch = false
		m.searchMode = false
		m.setStatus("READY")
		return m, nil
	default:
		if m.editText(&m.search, msg, 0) {
			m.cursor = 0
		}
	}
	return m, nil
}

func (m *Model) toggleSource() {
	switch m.source {
	case library.SourceArcade:
		m.source = library.SourceGames
		m.screen = screenLibrary
		m.pcFilter = ""
	case library.SourceGames:
		m.resumePlaylistSource()
		return
	default:
		m.rememberPlaylistSource()
		m.source = library.SourceArcade
		m.screen = screenLibrary
		if m.cfg.Arcade.HideJunk {
			m.filter = filterArcade
		} else {
			m.filter = ""
		}
	}
	m.playlistRemovePending = false
	m.letterJump = ""
	m.searchMode = false
	m.search = ""
	m.cursor = 0
	m.setStatus("READY")
}

func (m *Model) moveCursor(delta int) {
	n := len(m.filtered())
	if n == 0 {
		m.cursor = 0
		return
	}
	m.cursor += delta
	if m.cursor < 0 {
		m.cursor = 0
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
}

func (m *Model) normalizeCursor() {
	n := len(m.filtered())
	if n == 0 {
		m.cursor = 0
	} else if m.cursor >= n {
		m.cursor = n - 1
	}
}

func (m Model) pageSize() int {
	w, h := m.width, m.height
	if w <= 0 {
		w = minTerminalWidth
	}
	if h <= 0 {
		h = minTerminalHeight
	}
	top := platformTopGutter()
	cw, ch := w-2, h-1-top
	fw, hint := m.footerGeometry(cw, top)
	base := m
	base.searchMode = false
	footer := m.pageFooter(base.renderFooter(fw), hint, fw)
	mainH := availableBodyHeight(ch, top, 9, m.renderHeader(cw, ch),
		m.renderSourceTabsCount(cw, 0), m.renderSearch(cw), footer)
	return max(4, mainH-4)
}

func (m Model) selected() (library.Game, bool) {
	items := m.filtered()
	if len(items) == 0 || m.cursor < 0 || m.cursor >= len(items) {
		return library.Game{}, false
	}
	return items[m.cursor], true
}

func (m Model) activeFilter() string {
	if m.source == library.SourceGames {
		if m.pcFilter == "" {
			return filterAll
		}
		return m.pcFilter
	}
	if m.source == library.SourceArcade && m.cfg.Arcade.HideJunk {
		if m.filter == "" || m.filter == filterAll || m.filter == filterNonArcade {
			return filterArcade
		}
	}
	if m.filter == "" {
		return filterAll
	}
	return m.filter
}

func (m Model) filters() []string {
	if m.source == library.SourceGames {
		counts := m.pcCategoryCounts()
		out := []string{filterAll}
		for _, c := range pcCategories {
			if counts[c] > 0 || c == m.pcFilter {
				out = append(out, c)
			}
		}
		return out
	}
	if len(m.arcade) == 0 {
		return []string{filterAll, filterArcade}
	}

	seen := map[string]bool{}
	arcadeSeen := map[string]bool{}
	hasVertical := false
	for _, g := range m.arcade {
		if g.Vertical && (!m.cfg.Arcade.HideJunk || !g.NonArcade) {
			hasVertical = true
		}
		category := primaryCategory(g)
		seen[category] = true
		if !g.NonArcade {
			arcadeSeen[category] = true
		}
	}

	out := []string{filterAll, filterArcade}

	if hasVertical {
		out = append(out, filterVertical)
	}

	// Curate navigation only; all game classifications remain intact.
	preferred := []string{
		"ACTION", "BALL & PADDLE", "BEAT'EM UP", "FIGHTING", "LIGHTGUN",
		"MAZE", "PLATFORM", "PUZZLE", "RACING", "RHYTHM", "RUN&GUN",
		"SHMUPS", "SHOOTER", "SPORTS", "MINIGAMES", "QUIZ", "PINBALL", uncategorized,
	}
	for _, f := range preferred {
		if !seen[f] || (m.cfg.Arcade.HideJunk && !arcadeSeen[f]) {
			continue
		}
		out = append(out, f)
	}

	return out
}

func matchesArcadeFilter(g library.Game, filter string, hideNonArcade bool) bool {
	if hideNonArcade && g.NonArcade {
		return false
	}
	switch filter {
	case "", filterAll:
		return true
	case filterArcade:
		return !g.NonArcade
	case filterVertical:
		return g.Vertical
	case filterNonArcade:
		return g.NonArcade
	default:
		return primaryCategory(g) == filter
	}
}

func (m Model) filtered() []library.Game {
	var src []library.Game
	switch m.source {
	case library.SourceArcade:
		src = m.arcade
	case library.SourcePlaylists:
		src = m.playlistGames()
	default:
		src = m.games
	}
	q := strings.ToLower(strings.TrimSpace(m.search))
	filter := m.filter
	if m.source == library.SourceGames {
		filter = m.pcFilter
	}
	if q == "" && m.source != library.SourceArcade && (m.source != library.SourceGames || filter == "" || filter == filterAll) {
		return src
	}
	out := make([]library.Game, 0, len(src))
	for _, g := range src {
		if m.source == library.SourceArcade && !matchesArcadeFilter(g, filter, m.cfg.Arcade.HideJunk) {
			continue
		}
		if m.source == library.SourceGames && !matchesPCFilter(g, filter) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(g.Name + " " + g.ROM + " " + g.Manufacturer + " " + g.Year + " " + primaryCategory(g) + " " + g.RawCategory + pcMetadataSearch(g))
			if !containsAll(hay, q) {
				continue
			}
		}
		out = append(out, g)
	}
	return out
}

func containsAll(hay, query string) bool {
	for _, token := range strings.Fields(query) {
		if !strings.Contains(hay, token) {
			return false
		}
	}
	return true
}

func demoArcade() []library.Game {
	rows := []struct {
		n, y, m, c, raw, r string
		nonArcade          bool
	}{
		{"1942", "1984", "Capcom", "SHMUPS", "Shooter / Flying Vertical", "1942", false},
		{"Batsugun", "1993", "Toaplan", "SHMUPS", "Shooter / Flying Vertical", "batsugun", false},
		{"Battle Garegga", "1996", "Raizing", "SHMUPS", "Shooter / Flying Vertical", "bgaregga", false},
		{"DoDonPachi", "1997", "Cave", "SHMUPS", "Shooter / Flying Vertical", "ddonpach", false},
		{"ESP Ra.De.", "1998", "Cave", "SHMUPS", "Shooter / Flying Vertical", "esprade", false},
		{"Metal Slug", "1996", "SNK", "RUN&GUN", "Shooter / Walking", "mslug", false},
		{"R-Type", "1987", "Irem", "SHMUPS", "Shooter / Flying Horizontal", "rtype", false},
		{"Street Fighter II': Champion Edition", "1992", "Capcom", "FIGHTING", "Fighter / Versus", "sf2ce", false},
		{"Tetris", "1988", "Atari", "PUZZLE", "Puzzle / Drop", "tetris", false},
		{"Super Mahjong", "1990", "Example", "MAHJONG", "Mahjong / Tiles", "mahjong", true},
		{"Video Poker", "1991", "Example", "CASINO / GAMBLING", "Casino / Cards", "vpoker", true},
	}
	out := make([]library.Game, 0, len(rows))
	for _, r := range rows {
		out = append(out, library.Game{ID: "mame:" + r.r, Name: r.n, Year: r.y, Manufacturer: r.m, Category: r.c, RawCategory: r.raw, NonArcade: r.nonArcade, ROM: r.r, Source: library.SourceArcade, Command: "mame", Args: []string{r.r}})
	}
	return out
}

func demoGames() []library.Game {
	return []library.Game{
		{ID: "game:1", Name: "Hades", Category: "RPG", Source: library.SourceGames, Command: "hades"},
		{ID: "game:2", Name: "OpenTyrian", Category: "SHMUPS", Source: library.SourceGames, Command: "opentyrian"},
		{ID: "game:3", Name: "Quake", Category: "SHOOTER", Source: library.SourceGames, Command: "quake"},
		{ID: "game:4", Name: "Terminator 2D", Category: "RUN&GUN", Source: library.SourceGames, Command: "steam", Args: []string{"-applaunch", "1718460"}},
		{ID: "game:5", Name: "VVVVVV", Category: "PLATFORM", Source: library.SourceGames, Command: "vvvvvv"},
	}
}
