//go:build !windows

package ui

func parseGameArguments(raw string) ([]string, error) { return parsePortableGameArguments(raw) }
func formatGameArguments(args []string) string        { return formatPortableGameArguments(args) }
