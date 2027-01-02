//go:build windows

package ui

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/magik23/marchine/internal/config"
	"github.com/magik23/marchine/internal/winhost"
	"golang.org/x/sys/windows"
)

func importPathKey(path string) string { return strings.ToLower(filepath.Clean(path)) }

func installedSteamRoot() string {
	var key windows.Handle
	sub, _ := windows.UTF16PtrFromString(`Software\Valve\Steam`)
	if windows.RegOpenKeyEx(windows.HKEY_CURRENT_USER, sub, 0, windows.KEY_QUERY_VALUE, &key) == nil {
		defer windows.RegCloseKey(key)
		name, _ := windows.UTF16PtrFromString("SteamPath")
		var typ uint32
		buf := make([]byte, 65536)
		size := uint32(len(buf))
		if windows.RegQueryValueEx(key, name, nil, &typ, &buf[0], &size) == nil && typ == windows.REG_SZ && size <= uint32(len(buf)) && size%2 == 0 {
			u := make([]uint16, size/2)
			for i := range u {
				u[i] = binary.LittleEndian.Uint16(buf[i*2:])
			}
			path := filepath.Clean(windows.UTF16ToString(u))
			if st, err := os.Stat(filepath.Join(path, "steam.exe")); err == nil && st.Mode().IsRegular() && filepath.IsAbs(path) {
				return path
			}
		}
	}
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if base := os.Getenv(env); base != "" {
			root := filepath.Join(base, "Steam")
			if st, err := os.Stat(filepath.Join(root, "steam.exe")); err == nil && st.Mode().IsRegular() {
				return root
			}
		}
	}
	return ""
}

func platformSteamImport(path string) ([]importCandidate, int, bool, error) {
	path = filepath.Clean(path)
	var dirs []string
	var err error
	if strings.EqualFold(path, "steam") {
		root := installedSteamRoot()
		if root == "" {
			return nil, 0, true, fmt.Errorf("Steam not found; enter a Steam library or steamapps/common path")
		}
		dirs, err = steamLibraryDirs(root)
	} else if strings.EqualFold(filepath.Base(path), "common") && strings.EqualFold(filepath.Base(filepath.Dir(path)), "steamapps") {
		dirs = []string{filepath.Dir(path)}
	} else if strings.EqualFold(filepath.Base(path), "steamapps") {
		dirs = []string{path}
	} else if st, e := os.Stat(filepath.Join(path, "steamapps")); e == nil && st.IsDir() {
		dirs, err = steamLibraryDirs(path)
	} else {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, true, err
	}
	rows, skipped, err := discoverSteamCandidates(dirs)
	return rows, skipped, true, err
}

func windowsShortcutCandidate(path string) (importCandidate, bool) {
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	switch strings.ToLower(filepath.Ext(path)) {
	case ".lnk":
		// Validate the Shell Link header without resolving or executing it.
		f, err := os.Open(path)
		if err != nil {
			return importCandidate{}, false
		}
		defer f.Close()
		var header [76]byte
		if _, err := io.ReadFull(f, header[:]); err != nil {
			return importCandidate{}, false
		}
		if [20]byte(header[:20]) != [20]byte{0x4c, 0, 0, 0, 1, 0x14, 2, 0, 0, 0, 0, 0, 0xc0, 0, 0, 0, 0, 0, 0, 0x46} {
			return importCandidate{}, false
		}
		return importCandidate{path: path, kind: "SHORTCUT", game: config.GameConfig{Name: name, Command: path}}, true
	case ".url":
		st, err := os.Stat(path)
		if err != nil || st.Size() > 65536 {
			return importCandidate{}, false
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return importCandidate{}, false
		}
		inSection := false
		for _, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "[") {
				inSection = strings.EqualFold(line, "[InternetShortcut]")
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if inSection && ok && strings.EqualFold(strings.TrimSpace(k), "URL") {
				if uri, valid := steamURI(strings.TrimSpace(v)); valid {
					return importCandidate{path: path, kind: "STEAM URL", game: config.GameConfig{Name: name, Command: uri}}, true
				}
				return importCandidate{}, false
			}
		}
	}
	return importCandidate{}, false
}

func platformImportCandidate(path string) (importCandidate, bool) {
	return windowsShortcutCandidate(path)
}

func platformLaunchHandoff(command string) bool {
	_, steam := steamURI(command)
	return steam || strings.EqualFold(filepath.Ext(command), ".lnk")
}

func launchPlatformHandoff(command string, args []string, workingDir string) error {
	if len(args) != 0 || workingDir != "" {
		return fmt.Errorf("Steam and shortcut entries do not accept extra arguments or a working directory")
	}
	if uri, ok := steamURI(command); ok {
		command = uri
		if winhost.Private() {
			argv := steamLaunchArgs(installedSteamRoot(), steamOpenCommand(), uri)
			if winhost.TryStartSteam(argv) {
				return nil
			}
		}
	} else if !filepath.IsAbs(command) || !strings.EqualFold(filepath.Ext(command), ".lnk") {
		return fmt.Errorf("invalid shortcut path")
	}
	verb, _ := windows.UTF16PtrFromString("open")
	target, err := windows.UTF16PtrFromString(command)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL)
}

// Ask Windows for the current user's effective protocol handler. Do not
// assume that installing Steam makes it the user's preferred handler.
func steamOpenCommand() string {
	const assocIsProtocol = 0x1000
	const assocCommand = 1
	query := windows.NewLazySystemDLL("shlwapi.dll").NewProc("AssocQueryStringW")
	protocol, _ := windows.UTF16PtrFromString("steam")
	verb, _ := windows.UTF16PtrFromString("open")
	var buf [4096]uint16
	size := uint32(len(buf))
	hr, _, _ := query.Call(assocIsProtocol, assocCommand, uintptr(unsafe.Pointer(protocol)),
		uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if hr != 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:])
}

// Reconstruct only known Steam templates. Never execute an arbitrary
// command string from the association or reinterpret a custom handler.
func steamLaunchArgs(root, command, uri string) []string {
	if !filepath.IsAbs(root) {
		return nil
	}
	target, ok := steamURI(uri)
	if !ok || command == "" {
		return nil
	}
	args, err := windows.DecomposeCommandLine(command)
	if err != nil || len(args) < 2 || len(args) > 3 || !strings.EqualFold(args[0], filepath.Join(root, "steam.exe")) {
		return nil
	}
	if (len(args) == 3 && args[1] != "--") || args[len(args)-1] != "%1" {
		return nil
	}
	args[len(args)-1] = target
	return args
}
