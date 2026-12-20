//go:build windows

// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const markerPrefix = "Marchine-Visual-"

func validMarker(marker string) bool {
	if !strings.HasPrefix(marker, markerPrefix) {
		return false
	}
	b, err := hex.DecodeString(strings.TrimPrefix(marker, markerPrefix))
	return err == nil && len(b) == 16
}

func DesktopArgs(exe, configPath, marker string, demo bool) []string {
	return desktopArgsForProfile(exe, configPath, marker, demo, ProfileID)
}

func desktopArgsForProfile(exe, configPath, marker string, demo bool, profile string, grid ...int) []string {
	cols, rows := launchCols, launchRows
	if len(grid) == 2 {
		cols, rows = grid[0], grid[1]
	}
	args := []string{"--window", "new", "--size", fmt.Sprintf("%d,%d", cols, rows), "new-tab", "--profile", profile,
		"--title", marker, "--suppressApplicationTitle", "--startingDirectory", filepath.Dir(exe),
		exe, "--windows-marker", marker}
	if configPath != "" {
		args = append(args, "--config", configPath)
	}
	if demo {
		args = append(args, "--demo")
	}
	return args
}

// Font selection intentionally uses the primary monitor work area, matching
// the private Terminal host's initialPosition and native centerOnLaunch policy.
// Temporarily make this OS thread DPI-aware so
// GetDpiForSystem reports the real primary display scale, then restore it.
func currentLaunchPlan() launchPlan {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u := windows.NewLazySystemDLL("user32.dll")
	setContext := u.NewProc("SetThreadDpiAwarenessContext")
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4.
	old, _, _ := setContext.Call(^uintptr(3))
	if old != 0 {
		defer setContext.Call(old)
	}
	var work workArea
	ok, _, _ := u.NewProc("SystemParametersInfoW").Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0)
	if ok == 0 {
		return chooseLaunchPlan(workArea{}, 96)
	}
	dpi, _, _ := u.NewProc("GetDpiForSystem").Call()
	return chooseLaunchPlan(work, int(dpi))
}

// Record estimates for owner-side visual acceptance; no settings mutation.
func logLaunchPlan(p launchPlan) {
	if os.Getenv("LOCALAPPDATA") == "" {
		return
	}
	root := filepath.Join(os.Getenv("LOCALAPPDATA"), "Marchine-dev")
	if os.MkdirAll(root, 0700) != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(root, "native-window.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s Launch plan: %dx%d grid, %dpt, dpi=%d, estimated restored %dx%d, work known=%t, fits estimate=%t, compact target=%t\n", time.Now().Format(time.RFC3339), p.Cols, p.Rows, p.Profile.Font, p.DPI, p.Width, p.Height, p.WorkKnown, p.Fits, p.Compact)
}

// The installed Marchine executable lives in bin; its private portable host
// lives alongside bin. Never resolve the system wt alias or a PATH executable.
func portableHostPath(exe string) string {
	return filepath.Join(filepath.Dir(exe), "..", "host", "WindowsTerminal.exe")
}

func requirePortableHost(exe string) (string, error) {
	host := portableHostPath(exe)
	for _, path := range []string{host, filepath.Join(filepath.Dir(host), ".portable"), filepath.Join(filepath.Dir(host), "marchine-settings-template.json")} {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("Marchine private Terminal host is incomplete (%s); rerun the Marchine development installer", path)
		}
	}
	return host, nil
}

// Terminal can calculate startup geometry from defaultProfile rather than
// the profile given to new-tab. Generate our private settings from the
// app-owned template and set defaultProfile to the very same font tier.
// Never touch a system Terminal settings file.
func applyPrivateProfile(host string, profile launchProfile, grid ...int) error {
	dir := filepath.Dir(host)
	template, err := os.ReadFile(filepath.Join(dir, "marchine-settings-template.json"))
	if err != nil {
		return err
	}
	var settings map[string]json.RawMessage
	if err := json.Unmarshal(template, &settings); err != nil {
		return fmt.Errorf("invalid Marchine host settings template: %w", err)
	}
	if settings == nil {
		return fmt.Errorf("invalid empty Marchine host settings template")
	}
	id, err := json.Marshal(profile.ID)
	if err != nil {
		return err
	}
	settings["defaultProfile"] = id
	if len(grid) == 2 {
		settings["initialCols"], _ = json.Marshal(grid[0])
		settings["initialRows"], _ = json.Marshal(grid[1])
	}
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	settingsDir := filepath.Join(dir, "settings")
	target := filepath.Join(settingsDir, "settings.json")
	if current, err := os.ReadFile(target); err == nil && bytes.Equal(current, out) {
		return nil
	}
	if err := os.MkdirAll(settingsDir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(settingsDir, "marchine-settings-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.Write(out)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	// A previously running private host may briefly hold its settings file.
	for attempt := 0; attempt < 5; attempt++ {
		err = os.Rename(f.Name(), target)
		if err == nil {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("could not update Marchine's isolated host settings: %w", err)
}

func LaunchDesktop(exe, configPath string, demo bool) error {
	if _, err := os.Stat(exe); err != nil {
		return err
	}
	// WT treats semicolons as action separators. Refuse unusual paths rather than
	// risk creating a different Terminal action from a path supplied by the user.
	if strings.ContainsAny(exe+configPath, ";\r\n") {
		return fmt.Errorf("unsupported semicolon or newline in launch path")
	}
	host, err := requirePortableHost(exe)
	if err != nil {
		return err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	marker := markerPrefix + hex.EncodeToString(nonce[:])
	plan := currentLaunchPlan()
	if err := applyPrivateProfile(host, plan.Profile, plan.Cols, plan.Rows); err != nil {
		return err
	}
	logLaunchPlan(plan)
	args := desktopArgsForProfile(exe, configPath, marker, demo, plan.Profile.ID, plan.Cols, plan.Rows)
	// Native centering is app-private in the portable settings; do not pass
	// an estimated --pos or override the user's display scaling.
	cmd := exec.Command(host, args...)
	cmd.Dir = filepath.Dir(host)
	// Do not inherit the invoking system Terminal's session/profile paths.
	for _, entry := range os.Environ() {
		upper := strings.ToUpper(entry)
		if strings.HasPrefix(upper, "WT_SESSION=") || strings.HasPrefix(upper, "WT_PROFILE_ID=") || strings.HasPrefix(upper, "WT_SETTINGS_DIR=") {
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	if err := cmd.Start(); err != nil {
		return err
	}
	// The private host owns its window lifetime; no extra console.
	return cmd.Process.Release()
}
