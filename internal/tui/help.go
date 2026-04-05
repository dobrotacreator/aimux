// internal/tui/help.go
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type helpBinding struct {
	key  string
	desc string
}

type helpGroup struct {
	title    string
	bindings []helpBinding
}

// helpForTab returns contextual keybinding groups for the given tab.
func helpForTab(t tab) []helpGroup {
	general := helpGroup{
		title: "GENERAL",
		bindings: []helpBinding{
			{key: "?", desc: "close help"},
			{key: "r", desc: "refresh"},
			{key: "q", desc: "quit"},
		},
	}

	switch t {
	case sessionsTab:
		return []helpGroup{
			{
				title: "NAVIGATION",
				bindings: []helpBinding{
					{key: "\u2191\u2193 jk", desc: "navigate"},
					{key: "Tab", desc: "switch tab"},
					{key: "\u2190\u2192 hl", desc: "prev/next tab"},
					{key: "\u23ce", desc: "attach"},
				},
			},
			{
				title: "ACTIONS",
				bindings: []helpBinding{
					{key: "x", desc: "stop session"},
				},
			},
			general,
		}
	case todosTab:
		return []helpGroup{
			{
				title: "NAVIGATION",
				bindings: []helpBinding{
					{key: "\u2191\u2193 jk", desc: "navigate"},
					{key: "\u23ce", desc: "cycle status"},
					{key: "Tab", desc: "switch tab"},
				},
			},
			{
				title: "ACTIONS",
				bindings: []helpBinding{
					{key: "a", desc: "add todo"},
					{key: "e", desc: "edit"},
					{key: "d", desc: "delete"},
					{key: "p", desc: "cycle priority"},
				},
			},
			{
				title: "MODES",
				bindings: []helpBinding{
					{key: "f", desc: "filter"},
					{key: "/", desc: "search"},
					{key: "esc", desc: "cancel / clear"},
				},
			},
			general,
		}
	case projectsTab:
		return []helpGroup{
			{
				title: "NAVIGATION",
				bindings: []helpBinding{
					{key: "\u2191\u2193 jk", desc: "navigate"},
					{key: "Tab", desc: "switch tab"},
					{key: "\u2190\u2192 hl", desc: "prev/next tab"},
					{key: "\u23ce", desc: "attach"},
				},
			},
			{
				title: "ACTIONS",
				bindings: []helpBinding{
					{key: "a", desc: "add project"},
					{key: "n", desc: "new session"},
					{key: "d", desc: "delete"},
					{key: "s", desc: "setup"},
				},
			},
			general,
		}
	default:
		return []helpGroup{general}
	}
}

// renderHelpPanel renders a bordered floating help panel for the given tab.
func renderHelpPanel(width int, t tab) string {
	panelW := 28
	if width < 80 {
		panelW = 22
	}
	innerW := panelW - 4 // account for border + padding

	groups := helpForTab(t)

	var lines []string

	// Header
	title := primaryStyle.Bold(true).Render("Shortcuts")
	tabLabel := textDimStyle.Render(" " + tabNames[int(t)])
	lines = append(lines, title+tabLabel)
	lines = append(lines, "")

	for gi, g := range groups {
		// Group header
		lines = append(lines, textDimStyle.Render(g.title))

		for _, b := range g.bindings {
			k := primaryStyle.Render(b.key)
			d := textSecondaryStyle.Render(b.desc)
			kw := lipgloss.Width(k)
			dw := lipgloss.Width(d)

			gap := innerW - kw - dw
			if gap < 1 {
				gap = 1
			}
			lines = append(lines, k+strings.Repeat(" ", gap)+d)
		}

		// Blank line between groups (not after last)
		if gi < len(groups)-1 {
			lines = append(lines, "")
		}
	}

	body := strings.Join(lines, "\n")

	return lipgloss.NewStyle().
		Background(colorBgRaised).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(colorTextDim).
		BorderTop(true).
		BorderBottom(true).
		BorderLeft(true).
		BorderRight(true).
		Padding(0, 1).
		Width(panelW).
		Render(body)
}

// overlayHelpPanel overlays the help panel on the bottom-right of the main output,
// positioned just above the status bar.
func overlayHelpPanel(main string, helpPanel string, width int) string {
	mainLines := strings.Split(main, "\n")
	helpLines := strings.Split(helpPanel, "\n")

	// Ensure enough lines for help overlay
	minLines := len(helpLines) + 5 // help panel + margin above + status bar below
	for len(mainLines) < minLines {
		mainLines = append(mainLines, strings.Repeat(" ", width))
	}

	// Position: above the status bar (last line)
	startLine := len(mainLines) - len(helpLines) - 2
	if startLine < 3 {
		startLine = 3
	}

	for i, helpLine := range helpLines {
		row := startLine + i
		if row < 0 || row >= len(mainLines) {
			continue
		}

		helpW := lipgloss.Width(helpLine)
		mainLine := mainLines[row]
		mainW := lipgloss.Width(mainLine)

		// Position panel at the right edge with 1 char margin
		leftKeep := width - helpW - 1
		if leftKeep < 0 {
			leftKeep = 0
		}

		// Build the left portion by truncating the main line
		if mainW <= leftKeep {
			// Main line is shorter than where help starts; pad with spaces
			mainLines[row] = mainLine + strings.Repeat(" ", leftKeep-mainW) + helpLine
		} else {
			// Truncate the main line (ANSI-aware) and append help
			truncated := ansiTruncate(mainLine, leftKeep)
			mainLines[row] = truncated + helpLine
		}
	}

	return strings.Join(mainLines, "\n")
}

// ansiTruncate truncates an ANSI-styled string to the given visible width.
// It uses lipgloss.Width for measurement, then trims runes from the end
// until the visible width fits.
func ansiTruncate(s string, maxWidth int) string {
	if lipgloss.Width(s) <= maxWidth {
		return s
	}

	runes := []rune(s)
	for i := len(runes); i >= 0; i-- {
		candidate := string(runes[:i])
		if lipgloss.Width(candidate) <= maxWidth {
			return candidate
		}
	}
	return ""
}
