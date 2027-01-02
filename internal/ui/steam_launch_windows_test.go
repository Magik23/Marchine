//go:build windows

package ui

import (
	"slices"
	"testing"
)

func TestRegisteredSteamHandoff(t *testing.T) {
	const root = `C:\Games Folder\Steam`
	const exe = root + `\Steam.exe`
	const quoted = `"` + exe + `"`
	const uri = "steam://rungameid/123"
	for _, tc := range []struct {
		cmd  string
		want []string
	}{
		{quoted + ` -- "%1"`, []string{exe, "--", uri}},
		{quoted + ` "%1"`, []string{exe, uri}},
		{`"C:\Other\steam.exe" "%1"`, nil},
		{quoted + ` -other "%1"`, nil},
		{quoted + ` -- "%1" extra`, nil},
		{quoted + ` -- "%2"`, nil},
		{"", nil},
	} {
		if got := steamLaunchArgs(root, tc.cmd, "steam://run/123"); !slices.Equal(got, tc.want) {
			t.Errorf("handler %q produced %q", tc.cmd, got)
		}
	}
	if steamLaunchArgs(root, quoted+` "%1"`, "https://example.org") != nil {
		t.Fatal("non-game URI accepted")
	}
}
