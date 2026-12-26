//go:build !windows

package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"os"
	"os/exec"
)

func platformTopGutter() int  { return 1 }
func privateAppearance() bool { return false }
func configurePlatformView(v tea.View, t Theme, background string) tea.View {
	v = coordinatedView(v, t)
	if background != "" && background != "match" {
		v.BackgroundColor = lipgloss.Color(canvasFor(t.Name, background))
		v.ForegroundColor = t.Text
	}
	v.WindowTitle = "Marchine — Game Machinery."
	return v
}
func configureGameProcess(_ *exec.Cmd) {}
func allowDesktopImport() bool         { return true }
func importableExecutable(path string, mode os.FileMode) bool {
	return mode.Perm()&0o111 != 0 && nativeImportFile(path)
}
func importExample() string          { return "~/Desktop/*.desktop" }
func importExampleSecondary() string { return "~/Games/*.AppImage  ·  ~/Games/*/start.sh" }
func mamePathHint() string           { return "mame, /usr/bin/mame, or emulator path" }
func rotationHelp() string {
	return "Hypr Rotate: separate Hyprland utility.\nhttps://github.com/Magik23/hypr-rotate\n\nSystem key: Super+Alt+R (Suggested)\nView+RB: Hypr Rotate (if installed)."
}
func controllerFontHint(line func(string, string) string) string {
	return line("View + X / A", "Font Larger / Smaller")
}
func platformZoomError(err error) string { return "FONT ZOOM REQUIRES HYPRLAND: " + err.Error() }
func platformRotateUnavailable() string  { return "DISPLAY ROTATE NOT INSTALLED" }

func fontRecoveryHint() string {
	return "Need at least %d × %d.\nReduce font: Ctrl+- or View+A.\nOr enlarge the window."
}

func acceptNativeGamepad() bool { return true }

func romPathHint() string { return "/path/to/MAME/ROMs" }
func sourcesHelp() string {
	return "ARCADE: MAME ROMs only.\nGAMES: Executables, scripts, emulator commands.\nPLAYLISTS: Mixed ARCADE and GAMES collections.\n\nDocumentation: github.com/Magik23/Marchine"
}

func executableHint() string { return "Native binary / script / runner (wine, etc.)" }

func nativeFontZoom(_ bool) (bool, error) { return false, nil }

func platformRotateDisplay() error { return exec.Command("hypr-rotate").Run() }

func nativeToggleFullscreen() error { return nil }
