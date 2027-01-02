//go:build windows

package winhost

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

const launchProbeEnv = "MARCHINE_TEST_PROCESS_CHILD"

func launchProbeArgs() []string {
	return []string{"", "level one", "雪", "a\"b", "space and slash\\"}
}

func TestNativeLaunchProbe(t *testing.T) {
	if os.Getenv(launchProbeEnv) != "probe" {
		t.Skip("only runs in the test child")
	}
	// This child runs with NUL stdio. Distinct exit codes identify failures.
	var si windows.StartupInfo
	const forceOnFeedback = 0x40
	if windows.GetStartupInfo(&si) != nil || si.Flags&0x80 == 0 || si.Flags&(forceOnFeedback|windows.STARTF_USESHOWWINDOW) != 0 {
		os.Exit(11)
	}
	if !slices.Equal(flag.Args(), launchProbeArgs()) {
		os.Exit(12)
	}
	if os.Getenv("WT_SESSION") != "inherited" {
		os.Exit(13)
	}
	if _, err := os.Stat("working-dir-marker"); err != nil {
		os.Exit(14)
	}
	os.Exit(23)
}

func TestNativeLaunchContract(t *testing.T) {
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "game folder 雪")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "working-dir-marker"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(launchProbeEnv, "probe")
	t.Setenv("WT_SESSION", "inherited")
	argv := append([]string{path, "-test.run=^TestNativeLaunchProbe$", "--"}, launchProbeArgs()...)
	if err := RunGame(path, argv, dir); err == nil || err.Error() != "exit status 23" {
		t.Fatalf("child startup flags (11), argv (12), env (13), cwd (14) or wait failed: %v", err)
	}
	if err := RunGame(filepath.Join(dir, "missing.exe"), argv, dir); err == nil {
		t.Fatal("missing application unexpectedly launched")
	}
	if err := RunGame(path, append(argv, "bad\x00arg"), dir); err == nil {
		t.Fatal("embedded NUL accepted")
	}
}

func TestPortableEnvironmentIsolation(t *testing.T) {
	t.Setenv("WT_SESSION", "private-test")
	t.Setenv("WT_PROFILE_ID", "private-test")
	t.Setenv("WT_SETTINGS_DIR", "private-test")
	t.Setenv("WT_SESSION_EXTRA", "keep=雪")
	block, err := portableEnvironment()
	if err != nil || len(block) < 2 || block[len(block)-1] != 0 || block[len(block)-2] != 0 {
		t.Fatalf("invalid environment block: %v", err)
	}
	found := false
	for len(block) > 1 {
		entry := windows.UTF16ToString(block)
		key, value, _ := strings.Cut(entry, "=")
		switch strings.ToUpper(key) {
		case "WT_SESSION", "WT_PROFILE_ID", "WT_SETTINGS_DIR":
			t.Fatal("leaked Terminal environment", key)
		case "WT_SESSION_EXTRA":
			found = value == "keep=雪"
		}
		block = block[slices.Index(block, 0)+1:]
	}
	if !found {
		t.Fatal("lost unrelated environment entry")
	}
}
