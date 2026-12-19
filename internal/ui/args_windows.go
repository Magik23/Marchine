//go:build windows

package ui

import (
	"fmt"
	"golang.org/x/sys/windows"
	"strings"
)

// Preserve normal Windows backslashes, including inside quoted paths. A dummy
// argv[0] makes CommandLineToArgvW parse every supplied item as a real argument.
func parseGameArguments(raw string) ([]string, error) {
	quoted := false
	backslashes := 0
	for _, r := range raw {
		if r == '\\' {
			backslashes++
			continue
		}
		if r == '"' && backslashes%2 == 0 {
			quoted = !quoted
		}
		backslashes = 0
	}
	if quoted {
		return nil, fmt.Errorf("unclosed double quote")
	}
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	args, err := windows.DecomposeCommandLine("marchine.exe " + raw)
	if err != nil {
		return nil, err
	}
	return args[1:], nil
}
func formatGameArguments(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return strings.TrimPrefix(windows.ComposeCommandLine(append([]string{"marchine.exe"}, args...)), "marchine.exe ")
}
