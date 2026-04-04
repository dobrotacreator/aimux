// internal/tui/chrome.go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// sessionCounts holds session state totals for the header display.
type sessionCounts struct {
	active  int
	waiting int
	stopped int
}

// renderHeader renders the top header bar.
// Left: logo + separator + session counters. Right: uptime.
// Counters hidden at width < 80, uptime hidden at width < 90.
func renderHeader(width int, counts sessionCounts, uptime string) string {
	logo := primaryStyle.Bold(true).Render("◈ aimux")
	sep := textDimStyle.Render(" │ ")

	left := logo

	if width >= 80 {
		var counters []string
		if counts.active > 0 {
			counters = append(counters, successStyle.Render(fmt.Sprintf("● %d", counts.active)))
		}
		if counts.waiting > 0 {
			counters = append(counters, warningStyle.Render(fmt.Sprintf("● %d", counts.waiting)))
		}
		if counts.stopped > 0 {
			counters = append(counters, textDimStyle.Render(fmt.Sprintf("● %d", counts.stopped)))
		}
		if len(counters) > 0 {
			left = logo + sep + strings.Join(counters, " ")
		}
	}

	right := ""
	if width >= 90 {
		right = textDimStyle.Render("⏱ " + uptime)
	}

	leftW := lipgloss.Width(left)
	rightW := lipgloss.Width(right)
	gap := width - leftW - rightW
	if gap < 0 {
		gap = 0
	}

	return left + strings.Repeat(" ", gap) + right
}

// renderTabBar renders browser-style tabs with an active indicator.
// Active tab: top+left+right border, raised background, primary text.
// Inactive tabs: bottom border only, muted text.
// Tab counts shown as accent numbers (hidden at width < 90).
func renderTabBar(width int, activeIdx int, counts []int) string { //nolint:unused // used in Task 4 (app.go)
	tabNames := []string{"Sessions", "TODO", "Projects"}
	border := lipgloss.NormalBorder()

	var tabs []string
	for i, name := range tabNames {
		label := name
		if width >= 90 && i < len(counts) {
			label = name + " " + accentStyle.Render(fmt.Sprintf("%d", counts[i]))
		}

		if i == activeIdx {
			// Active tab: top, left, right borders — no bottom.
			tab := lipgloss.NewStyle().
				BorderStyle(border).
				BorderTop(true).
				BorderLeft(true).
				BorderRight(true).
				BorderBottom(false).
				BorderForeground(colorBorder).
				Background(colorBgRaised).
				Foreground(colorPrimary).
				Bold(true).
				Padding(0, 2).
				Render(label)
			tabs = append(tabs, tab)
		} else {
			// Inactive tab: bottom border only.
			tab := lipgloss.NewStyle().
				BorderStyle(border).
				BorderTop(false).
				BorderLeft(false).
				BorderRight(false).
				BorderBottom(true).
				BorderForeground(colorBorder).
				Foreground(colorTextMuted).
				Padding(0, 2).
				Render(label)
			tabs = append(tabs, tab)
		}
	}

	joined := lipgloss.JoinHorizontal(lipgloss.Bottom, tabs...)

	// Fill remaining width with bottom border line.
	joinedW := lipgloss.Width(joined)
	remaining := width - joinedW
	if remaining > 0 {
		borderLine := lipgloss.NewStyle().
			BorderStyle(border).
			BorderBottom(true).
			BorderTop(false).
			BorderLeft(false).
			BorderRight(false).
			BorderForeground(colorBorder).
			Width(remaining).
			Render("")
		joined = lipgloss.JoinHorizontal(lipgloss.Bottom, joined, borderLine)
	}

	return joined
}

// wrapContentPanel wraps content with left, right, and bottom borders (no top).
// The tab bar provides the top edge.
func wrapContentPanel(width int, content string) string { //nolint:unused // used in Task 4 (app.go)
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderLeft(true).
		BorderRight(true).
		BorderBottom(true).
		BorderTop(false).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(width).
		Render(content)
}

// renderStatusBar renders the bottom status bar with a hint and help toggle.
func renderStatusBar(width int, hint string, showHelpToggle bool) string {
	left := textDimStyle.Render(hint)

	right := ""
	if showHelpToggle {
		right = primaryStyle.Render("? help")
	} else {
		right = primaryStyle.Render("? close help")
	}

	leftW := lipgloss.Width(left)
	rightW := lipgloss.Width(right)
	gap := width - leftW - rightW - 2 // -2 for padding
	if gap < 0 {
		gap = 0
	}

	inner := left + strings.Repeat(" ", gap) + right

	return lipgloss.NewStyle().
		Background(colorBgRaised).
		Padding(0, 1).
		Width(width).
		Render(inner)
}
