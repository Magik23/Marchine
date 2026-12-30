package ui

import (
	_ "embed"
	"regexp"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/magik23/marchine/internal/gamepad"
)

//go:embed USERGUIDE.md
var guideMarkdown string

type guideChapter struct{ title, body string }

var guideBindingPattern = regexp.MustCompile("`([^`]+)`<!--(kb|pad):([a-z_,]+)-->")

// Online Markdown displays the documented defaults; the offline guide
// substitutes the effective action references before wrapping or indexing.
func (m Model) guideChapters() []guideChapter {
	markdown := guideBindingPattern.ReplaceAllStringFunc(guideMarkdown, func(token string) string {
		parts := guideBindingPattern.FindStringSubmatch(token)
		ids := []actionID{}
		for _, id := range strings.Split(parts[3], ",") {
			ids = append(ids, actionID(id))
		}
		var label string
		if parts[2] == "kb" {
			label = m.kRef(ids...)
		} else {
			label = m.pRef(ids...)
		}
		if label == "" {
			return parts[1]
		}
		return label
	})
	var chapters []guideChapter
	for _, line := range strings.Split(markdown, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.HasPrefix(line, "## ") {
			chapters = append(chapters, guideChapter{title: strings.TrimPrefix(line, "## ")})
		} else if len(chapters) > 0 {
			chapters[len(chapters)-1].body += line + "\n"
		}
	}
	return chapters
}

func (m Model) canOpenGuide() bool {
	return !m.confirmationPending() && !m.launching && !m.rotating && !m.virtualSearch && !m.searchMode && !m.infoSearching && (m.canThemeShortcut() || m.contextualHelpActive() || m.canOpenContextualHelp()) && m.activeText() == nil
}

func (m *Model) openGuide() {
	if m.screen == screenInfo {
		m.guideHelpAnchor = m.infoPageAnchor()
	}
	m.openOverlay(screenGuide)
	m.guideChapter, m.guideOffset, m.guideReading = 0, 0, false
}

func (m Model) guideGeometry() (int, int) {
	w, h, top := m.interactionGeometry()
	fw, hint := m.footerGeometry(w, top)
	footer := m.pageFooter(m.renderGuideFooter(), hint, fw)
	return w, availableBodyHeight(h, top, 12, m.renderHeader(w, h), m.renderSourceTabsCount(w, 0), footer)
}

const referenceMaxReadingWidth = 100

func referenceReadingWidth(width int) int {
	return min(referenceMaxReadingWidth, max(1, width))
}

// Index zero is the complete guide; individual chapters start at one.
func (m Model) completeGuideLines(width int) ([]string, []int) {
	width = referenceReadingWidth(width)
	var lines []string
	var starts []int
	for _, c := range m.guideChapters() {
		if len(lines) > 0 {
			lines = append(lines, "", "")
		}
		starts = append(starts, len(lines))
		lines = append(lines, strings.Split(ansi.Wrap(c.title, max(1, width), ""), "\n")...)
		lines = append(lines, "")
		lines = append(lines, strings.Split(ansi.Wrap(strings.TrimSpace(c.body), referenceReadingWidth(width), ""), "\n")...)
	}
	return lines, starts
}

func (m Model) guideLines(width int) []string {
	width = referenceReadingWidth(width)
	chapters := m.guideChapters()
	if !m.guideReading {
		titles := []string{"READ COMPLETE GUIDE"}
		for _, c := range chapters {
			titles = append(titles, c.title)
		}
		for i, title := range titles {
			line := trim(title, max(1, width))
			if i == m.guideChapter {
				line = lipgloss.NewStyle().Foreground(m.theme.SelectText).Background(m.theme.Selection).Render(line)
			}
			titles[i] = line
		}
		return append([]string{titles[0], "", lipgloss.NewStyle().Foreground(m.theme.Accent).Render(trim("CHAPTERS", width)), ""}, titles[1:]...)
	}
	if m.guideChapter == 0 {
		lines, _ := m.completeGuideLines(width)
		return lines
	}
	c := chapters[min(max(0, m.guideChapter-1), len(chapters)-1)]
	return strings.Split(ansi.Wrap(strings.TrimSpace(c.body), referenceReadingWidth(width), ""), "\n")
}

func (m Model) guideReadingAnchor() int {
	w, h := m.guideGeometry()
	lines := m.guideLines(w - 6)
	start := infoPageStart(m.guideOffset, len(lines), max(1, h-9))
	offset := 0
	for _, line := range lines[:start] {
		offset += len(strings.Join(strings.Fields(line), ""))
	}
	return offset
}

func (m Model) guideRestoreOffset(anchor int) int {
	w, h := m.guideGeometry()
	lines := m.guideLines(w - 6)
	if anchor <= 0 {
		return 0
	}
	for i, line := range lines {
		weight := len(strings.Join(strings.Fields(line), ""))
		if anchor < weight {
			return infoPageStart(i, len(lines), max(1, h-9))
		}
		anchor -= weight
	}
	return infoPageStart(len(lines), len(lines), max(1, h-9))
}

func (m Model) updateGuide(input keyInput) (tea.Model, tea.Cmd) {
	msg := m.routeKey(input, bindGuide)
	w, h := m.guideGeometry()
	capacity := max(1, h-9)
	if !m.guideReading {
		capacity = max(1, h-7)
	}
	count := len(m.guideChapters()) + 1
	switch msg.id {
	case "back", "open_guide":
		if !msg.Key().IsRepeat {
			m.closeOverlay()
		}
	case "quit":
		return m.requestExit()
	case "confirm":
		if !msg.Key().IsRepeat {
			m.guideReading = !m.guideReading
			m.guideOffset = 0
		}
	case "navigate_left", "navigate_right":
		delta := 1
		if msg.id == "navigate_left" {
			delta = -1
		}
		if m.guideReading && m.guideChapter == 0 {
			lines, starts := m.completeGuideLines(w - 6)
			current := infoPageStart(m.guideOffset, len(lines), capacity)
			target := current
			if delta > 0 {
				for _, start := range starts {
					if start > current {
						target = start
						break
					}
				}
			} else {
				for _, start := range starts {
					if start >= current {
						break
					}
					target = start
				}
			}
			m.guideOffset = infoPageStart(target, len(lines), capacity)
		} else {
			lower := 0
			if m.guideReading {
				lower = 1
			}
			m.guideChapter = min(max(lower, m.guideChapter+delta), count-1)
			m.guideOffset = 0
		}
	case "navigate_up", "navigate_down", "page_up", "page_down", "first", "last":
		delta := 1
		switch msg.id {
		case "navigate_up":
			delta = -1
		case "page_up":
			delta = -capacity
		case "page_down":
			delta = capacity
		case "first":
			delta = -1000000
		case "last":
			delta = 1000000
		}
		if m.guideReading {
			m.guideOffset = infoPageStart(m.guideOffset+delta, len(m.guideLines(w-6)), capacity)
		} else {
			m.guideChapter = min(max(0, m.guideChapter+delta), count-1)
		}
	}
	return m, nil
}

func (m Model) updateGuideController(action gamepad.Action) (tea.Model, tea.Cmd) {
	switch action {
	case gamepad.ActionGuide, gamepad.ActionBack:
		return m.updateGuide(actionKey("back"))
	case gamepad.ActionConfirm:
		return m.updateGuide(actionKey("confirm"))
	case gamepad.ActionUp:
		return m.updateGuide(actionKey("navigate_up"))
	case gamepad.ActionDown:
		return m.updateGuide(actionKey("navigate_down"))
	case gamepad.ActionLeft, gamepad.ActionPreviousLetter:
		return m.updateGuide(actionKey("navigate_left"))
	case gamepad.ActionRight, gamepad.ActionNextLetter:
		return m.updateGuide(actionKey("navigate_right"))
	}
	return m, nil
}

func (m Model) renderGuideFooter() string {
	action := "READ"
	if m.guideReading {
		action = "CHAPTERS"
	}
	if !m.guideReading {
		return m.pickHints([]shortcutHint{{m.directionLabel(false), "SELECT"}, {m.acceptLabel(), action}, {m.backLabel(), "BACK"}}, []shortcutHint{{m.directionLabel(false), "SELECT"}, {m.pLabel("confirm"), action}, {m.pLabel("back"), "BACK"}})
	}
	return m.pickHints([]shortcutHint{{m.directionLabel(false), "SCROLL"}, {m.directionLabel(true), "CHAPTER"}, {m.acceptLabel(), action}, {m.backLabel(), "BACK"}}, []shortcutHint{{m.directionLabel(false), "SCROLL"}, {m.directionLabel(true), "CHAPTER"}, {m.pLabel("confirm"), action}, {m.pLabel("back"), "BACK"}})
}

func (m Model) renderGuide(width, height int) string {
	lines := m.guideLines(width - 6)
	capacity := max(1, height-9)
	start := infoPageStart(m.guideOffset, len(lines), capacity)
	title := ""
	if m.guideReading {
		title = "READ COMPLETE GUIDE"
		if m.guideChapter > 0 {
			title = m.guideChapters()[m.guideChapter-1].title
		}
	} else {
		capacity = max(1, height-7)
		selectedRow := m.guideChapter
		if selectedRow > 0 {
			selectedRow += 3
		}
		start = infoPageStart(selectedRow-capacity+1, len(lines), capacity)
	}
	body := []string{lipgloss.NewStyle().Foreground(m.theme.Accent).Bold(true).Render("USER GUIDE"), ""}
	if m.guideReading {
		body = append(body, trim(title, referenceReadingWidth(width-6)), "")
	}
	body = append(body, lines[start:min(len(lines), start+capacity)]...)
	return lipgloss.NewStyle().Border(lipgloss.NormalBorder()).BorderForeground(m.theme.Border).Width(width).Height(height).Padding(1, 2).Render(strings.Join(body, "\n"))
}
