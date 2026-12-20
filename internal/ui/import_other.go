//go:build !windows

package ui

import "fmt"

func importPathKey(path string) string                                 { return path }
func platformSteamImport(string) ([]importCandidate, int, bool, error) { return nil, 0, false, nil }
func platformImportCandidate(string) (importCandidate, bool)           { return importCandidate{}, false }
func platformLaunchHandoff(string) bool                                { return false }
func launchPlatformHandoff(string, []string, string) error {
	return fmt.Errorf("unsupported launch target")
}
