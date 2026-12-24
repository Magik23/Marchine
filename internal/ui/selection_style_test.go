package ui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestCompactSelectionExcludesLayoutPadding(t *testing.T) {
	theme := ThemeByName("signal-midnight-violet")
	label := "> 日本語"
	got := compactSelection(theme, label+strings.Repeat(" ", 40))
	want := lipgloss.NewStyle().Foreground(theme.Text).Reverse(true).Render(label)
	if got != want || ansi.Strip(got) != label {
		t.Fatalf("selection includes layout padding: %q", got)
	}
	if padded := pad(got, 50); padded != got+strings.Repeat(" ", 50-ansi.StringWidth(label)) {
		t.Fatalf("alignment padding must remain outside selection: %q", padded)
	}
}
