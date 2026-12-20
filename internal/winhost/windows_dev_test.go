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
	for _, want := range []string{"--window|new", "--size|124,48", "--profile|" + ProfileID, "--title|" + marker, "--windows-marker|" + marker, "--demo"} {
		if !strings.Contains(a, want) {
			t.Fatal(a)
		}
	}
 expanded := strings.Join(desktopArgsForProfile(`C:\My App\marchine.exe`, "", marker, false, ProfileID, 199, 55), "|")
 if !strings.Contains(expanded, "--size|199,55") { t.Fatal(expanded) }
	compact := strings.Join(desktopArgsForProfile(`C:\My App\marchine.exe`, "", marker, false, launchProfiles[3].ID), "|")
	if !strings.Contains(compact, "--profile|"+launchProfiles[3].ID) || !strings.Contains(compact, "--size|124,48") || strings.Contains(compact, "--fullscreen") || strings.Contains(compact, "--maximized") || strings.Contains(compact, "--pos") {
		t.Fatal(compact)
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
	if err := os.MkdirAll(filepath.Join(root,"host","settings"),0700); err != nil { t.Fatal(err) }
	for _, path := range []string{expected,filepath.Join(root,"host",".portable"),filepath.Join(root,"host","marchine-settings-template.json")} {
		if err := os.WriteFile(path,nil,0600); err != nil { t.Fatal(err) }
	}
	template := filepath.Join(root,"host","marchine-settings-template.json")
	if err := os.WriteFile(template, []byte(`{"defaultProfile":"old","launchMode":"fullscreen","centerOnLaunch":true}`),0600); err != nil { t.Fatal(err) }
	if err := applyPrivateProfile(expected,launchProfiles[2],199,55); err != nil { t.Fatal(err) }
	config, err := os.ReadFile(filepath.Join(root,"host","settings","settings.json"))
	if err != nil || !strings.Contains(string(config),launchProfiles[2].ID) || !strings.Contains(string(config),"fullscreen") || !strings.Contains(string(config),`"initialCols": 199`) || !strings.Contains(string(config),`"initialRows": 55`) {
		t.Fatalf("private settings default profile was not selected: %s %v",config,err)
	}
	if err := applyPrivateProfile(expected,launchProfiles[3]); err != nil { t.Fatal(err) }
	config, err = os.ReadFile(filepath.Join(root,"host","settings","settings.json"))
	if err != nil || !strings.Contains(string(config),launchProfiles[3].ID) {
		t.Fatalf("private settings could not be updated atomically: %s %v",config,err)
	}
	if host, err := requirePortableHost(exe); err != nil || !samePortableHost(host,expected) {
		t.Fatalf("private host validation: %q %v",host,err)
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
