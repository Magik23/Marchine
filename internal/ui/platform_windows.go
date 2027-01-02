//go:build windows

package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/magik23/marchine/internal/winhost"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func platformTopGutter() int {
	if winhost.Private() {
		return 0
	}
	return 1
}
func privateAppearance() bool { return winhost.Private() }
func configurePlatformView(v tea.View, t Theme, background string) tea.View {
	v = coordinatedView(v, t)
	v.ReportFocus = true
	if background != "" && background != "match" {
		v.BackgroundColor = lipgloss.Color(canvasFor(t.Name, background))
		v.ForegroundColor = t.Text
	}
	v.WindowTitle = "Marchine — Game Machinery."
	if winhost.Private() {
		v.WindowTitle = ""
		v.BackgroundColor = lipgloss.Color(canvasFor(t.Name, background))
		winhost.ApplyTheme(t.Name+":"+background, v.BackgroundColor, t.Border, t.Accent)
	}
	return v
}

func gameCursorCmd() tea.Cmd {
	if !winhost.Private() {
		return nil
	}
	return func() tea.Msg {
		winhost.RefreshGameCursor()
		return nil
	}
}

func runGameProcess(cmd *exec.Cmd, arcade bool) error {
	if path, err := filepath.Abs(cmd.Path); err == nil && cmd.Err == nil {
		cmd.Path = path
		if cmd.Dir == "" {
			cmd.Dir = filepath.Dir(path)
		}
		// Preserve os/exec's lookup errors, including ErrDot. Leave MAME
		// and commands needing extension resolution on their existing path.
		if !arcade && strings.EqualFold(filepath.Ext(path), ".exe") {
			return winhost.RunGame(path, cmd.Args, cmd.Dir)
		}
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	return cmd.Run()
}
func allowDesktopImport() bool { return false }
func importableExecutable(path string, mode os.FileMode) bool {
	return mode.IsRegular() && strings.EqualFold(filepath.Ext(path), ".exe")
}
func importExample() string {
	return `Type steam for all installed Steam libraries, or paste a steamapps\common path.`
}
func importExampleSecondary() string {
	return `C:\Games\**  ·  C:\Games\*.exe  ·  .lnk / Steam .url shortcuts`
}
func mamePathHint() string { return `mame.exe or C:\MAME\mame.exe` }

func fontRecoveryHint() string {
	return "Need at least %d × %d.\nReduce font: Ctrl+- or View+A.\nOr enlarge the window."
}
func platformZoomError(err error) string { return "FONT ZOOM: " + err.Error() }
func platformRotateUnavailable() string  { return "ROTATE IN WINDOWS DISPLAY SETTINGS" }

func acceptNativeGamepad() bool { return !GamepadSuspended() && winhost.Foreground() }

func romPathHint() string { return `C:\MAME\roms` }
func sourcesHelp() string {
	return "ARCADE: MAME ROMs only.\nGAMES: Executables, emulator commands.\nPLAYLISTS: Mixed ARCADE and GAMES collections.\n\nDocumentation: github.com/Magik23/Marchine"
}

func executableHint() string { return `C:\Games\Example\Game.exe` }

func nativeFontZoom(increase bool) (bool, error) { return true, winhost.ZoomFont(increase) }

func platformRotateDisplay() error { return winhost.RotateDisplay() }

func nativeToggleFullscreen() error { return winhost.ToggleFullscreen() }

func platformReconcileRotationCenter() (pending, retry bool) {
	return winhost.ReconcileRotationCenter()
}
