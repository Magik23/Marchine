package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) requestExit() (tea.Model, tea.Cmd) {
	m.exitPending = true
	m.exitYes = false
	return m, nil
}

func (m Model) updateExit(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindExit)
	switch msg.id {
	case "exit_no":
		m.exitYes = false
	case "exit_yes":
		m.exitYes = true
	case "exit_toggle":
		m.exitYes = !m.exitYes
	case "confirm_no":
		m.exitPending = false
	case "exit_accept":
		if m.exitYes {
			return m, tea.Quit
		}
		m.exitPending = false
	case "confirm_yes":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) renderExit(background string, w, h int) string {
	return m.renderConfirmation(background, w, h, "EXIT MARCHINE?", "", m.exitYes)
}

func (m Model) renderConfirmation(background string, w, h int, heading, detail string, selected bool) string {
	normal := lipgloss.NewStyle().Foreground(m.theme.Text)
	no, yes := normal.Render(" NO "), normal.Render(" YES ")
	if selected {
		yes = " " + compactSelection(m.theme, "YES") + " "
	} else {
		no = " " + compactSelection(m.theme, "NO") + " "
	}
	title := lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true).Render(heading)
	choices := no + "    " + yes
	body := title
	width := min(max(26, lipgloss.Width(title)), max(1, w-6))
	if detail != "" {
		width = min(max(width, min(46, lipgloss.Width(detail))), max(1, w-6))
		body += "\n" + normal.Render(trim(detail, width))
	}
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).
		BorderForeground(m.theme.Border).Width(width + 6).Padding(1, 2).
		Align(lipgloss.Center).Render(body + "\n\n" + choices)
	if lipgloss.Width(box) > w || lipgloss.Height(box) > h {
		// Keep confirmation usable even when the terminal is below its minimum.
		if h < 3 {
			return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, trim(choices, w))
		}
		return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, trim(title, w)+"\n"+trim(choices, w))
	}
	return centerOverlay(background, box, w, h)
}

// centerOverlay composes an opaque modal over a framed terminal viewport.
func centerOverlay(background, box string, w, h int) string {
	return overlayBelow(background, box, w, h, 0)
}

func overlayBelow(background, box string, w, h, minY int) string {
	// Compose in terminal cells, preserving ANSI styling and wide characters.
	return overlayAt(background, box, w, h, max(minY, (h-lipgloss.Height(box))/2))
}

func overlayAt(background, box string, w, h, y int) string {
	return overlayAtXY(background, box, w, h, (w-lipgloss.Width(box))/2, y)
}

func overlayAtXY(background, box string, w, h, x, y int) string {
	base := lipgloss.NewLayer(background)
	dialog := lipgloss.NewLayer(box).X(x).Y(y).Z(1)
	canvas := lipgloss.NewCanvas(w, h)
	content := canvas.Compose(lipgloss.NewCompositor(base, dialog)).Render()
	// Canvas.Render trims trailing whitespace; restore the viewport dimensions.
	lines := strings.Split(content, "\n")
	for len(lines) < h {
		lines = append(lines, "")
	}
	for i := range lines {
		lines[i] += strings.Repeat(" ", max(0, w-lipgloss.Width(lines[i])))
	}
	return strings.Join(lines, "\n")
}
