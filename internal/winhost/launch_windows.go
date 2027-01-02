//go:build windows

// Copyright (C) 2026 Pierre Dionne
// SPDX-License-Identifier: GPL-3.0-only

package winhost

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

func DesktopArgs(exe, configPath, marker string, demo bool, rescan ...bool) []string {
	args := []string{"--window", "new", "new-tab", "--profile", ProfileID,
		"--title", marker, "--suppressApplicationTitle", "--startingDirectory", filepath.Dir(exe),
		exe, "--windows-marker", marker}
	if configPath != "" {
		args = append(args, "--config", configPath)
	}
	if demo {
		args = append(args, "--demo")
	}
	if len(rescan) > 0 && rescan[0] {
		args = append(args, "--rescan")
	}
	return args
}

// The installed Marchine executable lives in bin; its private portable host
// lives alongside bin. Never resolve the system wt alias or a PATH executable.
func portableHostPath(exe string) string {
	return filepath.Join(filepath.Dir(exe), "..", "host", "WindowsTerminal.exe")
}

func requirePortableHost(exe string) (string, error) {
	host := portableHostPath(exe)
	for _, path := range []string{host, filepath.Join(filepath.Dir(host), ".portable"), filepath.Join(filepath.Dir(host), "settings", "settings.json")} {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("Marchine private Terminal host is incomplete (%s); rerun the Marchine development installer", path)
		}
	}
	return host, nil
}

func LaunchDesktop(exe, configPath string, demo bool, rescan ...bool) error {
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
	// The installed private profile owns font, DPI and native window geometry.
	args := DesktopArgs(exe, configPath, marker, demo, rescan...)
	env, err := portableEnvironment()
	if err != nil {
		return err
	}
	process, err := startExecutable(host, append([]string{host}, args...), filepath.Dir(host), &env[0])
	if err != nil {
		return err
	}
	// The private host owns its window lifetime.
	return windows.CloseHandle(process)
}

// Filter the inherited Windows environment in its original order.
// Each entry is NUL terminated, with another NUL at the end of the block.
func portableEnvironment() ([]uint16, error) {
	var block []uint16
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "WT_SESSION", "WT_PROFILE_ID", "WT_SETTINGS_DIR":
			continue
		}
		wide, err := windows.UTF16FromString(entry)
		if err != nil {
			return nil, err
		}
		block = append(block, wide...)
	}
	if len(block) == 0 {
		return nil, fmt.Errorf("private Terminal environment unavailable")
	}
	return append(block, 0), nil
}
