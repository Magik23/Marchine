//go:build windows

package winhost

import (
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func TestDesktopArgsAndPrivateMarker(t *testing.T) {
	marker := markerPrefix + "0123456789abcdef0123456789abcdef"
	if !validMarker(marker) || validMarker("foreign") || validMarker(marker+"f") {
		t.Fatal("marker contract")
	}
	a := strings.Join(DesktopArgs(`C:\My App\marchine.exe`, "", marker, true), "|")
	for _, want := range []string{"--window|new", "--profile|" + ProfileID, "--title|" + marker, "--windows-marker|" + marker, "--demo"} {
		if !strings.Contains(a, want) {
			t.Fatal(a)
		}
	}

	for _, forbidden := range []string{"--size", "--pos", "--fullscreen", "--maximized"} {
		if strings.Contains(a, forbidden) {
			t.Fatal(a)
		}
	}

}

func TestPortableHostIsolation(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	exe := filepath.Join(bin, "marchine.exe")
	expected := filepath.Join(root, "host", "WindowsTerminal.exe")
	if !samePortableHost(portableHostPath(exe), expected) ||
		samePortableHost(`C:\Program Files\WindowsApps\WindowsTerminal.exe`, expected) {
		t.Fatal("private host path contract")
	}
	if _, err := requirePortableHost(exe); err == nil {
		t.Fatal("missing host must fail closed")
	}
	if err := os.MkdirAll(filepath.Join(root, "host", "settings"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{expected, filepath.Join(root, "host", ".portable"), filepath.Join(root, "host", "settings", "settings.json")} {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if host, err := requirePortableHost(exe); err != nil || !samePortableHost(host, expected) {
		t.Fatalf("private host validation: %q %v", host, err)
	}
}

func TestColorRefAndCOMABI(t *testing.T) {
	if n := colorRef(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 255}); n != 0x563412 {
		t.Fatalf("%x", n)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && unsafe.Sizeof(variant{}) != 24 {
		t.Fatal("incorrect x64 PROPVARIANT")
	}
	if unsafe.Sizeof(propertyKey{}) != 20 {
		t.Fatal("incorrect PROPERTYKEY")
	}
	if Private() || Foreground() {
		t.Fatal("unmarked window must be ineligible")
	}
}

func TestAuditDesktopRescanForwarded(t *testing.T) {
	args := DesktopArgs(`C:\Marchine\marchine.exe`, `C:\Config\config.toml`, "fixture", false, true)
	if args[len(args)-1] != "--rescan" {
		t.Fatalf("rescan flag lost: %#v", args)
	}
}
