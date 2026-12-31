package ui

import (
	"strings"
	"unicode"
)

// displayText is for untrusted, unstyled text at a terminal rendering boundary.
// It never changes the configured command, argument, path, or persisted name.
// Preserve emoji joiners; replace control and other format characters with a
// visible single rune so the text editor's insertion index stays consistent.
func displayText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || (unicode.Is(unicode.Cf, r) && r != '\u200d' && r != '\u200c') || r == '\u2028' || r == '\u2029' {
			return '�'
		}
		return r
	}, value)
}
