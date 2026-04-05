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
			counters = append(counters, successStyle.Render("●")+textMutedStyle.Render(fmt.Sprintf(" %d active", counts.active)))
		}
		if counts.waiting > 0 {
			counters = append(counters, warningStyle.Render("●")+textMutedStyle.Render(fmt.Sprintf(" %d waiting", counts.waiting)))
		}
		if counts.stopped > 0 {
			counters = append(counters, textDimStyle.Render("○")+textDimStyle.Render(fmt.Sprintf(" %d stopped", counts.stopped)))
		}
		if len(counters) > 0 {
			left = logo + sep + strings.Join(counters, "  ")
		}
	}

	right := ""
	if width >= 90 {
		right = textDimStyle.Render("⏱ uptime " + uptime)
	}

	leftW := lipgloss.Width(left)
	rightW := lipgloss.Width(right)
	gap := width - leftW - rightW
	if gap < 0 {
		gap = 0
	}

	return left + strings.Repeat(" ", gap) + right
}

// renderTabBar renders browser-style tabs with a separator that merges into
// the content panel below. Returns 3 lines:
//
//	Line 1: top border of the active tab
//	Line 2: tab labels (active bordered, inactive plain)
//	Line 3: separator with gap for active tab (serves as content panel top border)
func renderTabBar(width int, activeIdx int, counts []int) string {
	nb := lipgloss.NormalBorder()
	bdrStyle := lipgloss.NewStyle().Foreground(colorBorder)
	bdr := func(s string) string { return bdrStyle.Render(s) }

	const (
		padActive   = 2
		padInactive = 1
		tabMargin   = 2
		tabGap      = 1
	)

	type tabMeta struct {
		name     string
		countStr string
		labelW   int // visual width of name (+ " N" if count shown)
		innerW   int // padded content width (between borders)
		totalW   int // total visual width including border chars
	}

	var metas []tabMeta
	for i, name := range tabNames {
		cs := ""
		lw := len(name)
		if width >= 90 && i < len(counts) {
			cs = fmt.Sprintf("%d", counts[i])
			lw += 1 + len(cs)
		}
		var iw, tw int
		if i == activeIdx {
			iw = padActive + lw + padActive
			tw = 1 + iw + 1 // │ + inner + │
		} else {
			iw = padInactive + lw + padInactive
			tw = iw
		}
		metas = append(metas, tabMeta{name: name, countStr: cs, labelW: lw, innerW: iw, totalW: tw})
	}

	// Compute active tab x position
	activeX1 := tabMargin
	for i := 0; i < activeIdx; i++ {
		activeX1 += metas[i].totalW + tabGap
	}
	activeInnerW := metas[activeIdx].innerW

	// === Line 1: top border of active tab ===
	var l1 strings.Builder
	l1.WriteString(strings.Repeat(" ", activeX1))
	l1.WriteString(bdr(nb.TopLeft + strings.Repeat(nb.Top, activeInnerW) + nb.TopRight))
	vis1 := activeX1 + 1 + activeInnerW + 1
	if vis1 < width {
		l1.WriteString(strings.Repeat(" ", width-vis1))
	}

	// === Line 2: tab labels ===
	var l2 strings.Builder
	l2.WriteString(strings.Repeat(" ", tabMargin))
	for i, m := range metas {
		if i > 0 {
			l2.WriteString(strings.Repeat(" ", tabGap))
		}
		if i == activeIdx {
			l2.WriteString(bdr(nb.Left))
			l2.WriteString(strings.Repeat(" ", padActive))
			l2.WriteString(primaryStyle.Bold(true).Render(m.name))
			if m.countStr != "" {
				l2.WriteString(" ")
				l2.WriteString(accentStyle.Bold(true).Render(m.countStr))
			}
			l2.WriteString(strings.Repeat(" ", padActive))
			l2.WriteString(bdr(nb.Right))
		} else {
			l2.WriteString(strings.Repeat(" ", padInactive))
			l2.WriteString(textMutedStyle.Render(m.name))
			if m.countStr != "" {
				l2.WriteString(" ")
				l2.WriteString(textDimStyle.Render(m.countStr))
			}
			l2.WriteString(strings.Repeat(" ", padInactive))
		}
	}
	// Tab switching hint on the right
	hint := ""
	if width >= 70 {
		hint = textDimStyle.Render("tab ←→")
	}
	hintW := lipgloss.Width(hint)
	l2VisW := lipgloss.Width(l2.String())
	gap2 := width - l2VisW
	if hintW > 0 && gap2 >= hintW+2 {
		l2.WriteString(strings.Repeat(" ", gap2-hintW))
		l2.WriteString(hint)
	} else if gap2 > 0 {
		l2.WriteString(strings.Repeat(" ", gap2))
	}

	// === Line 3: separator (top border of content frame with gap for active tab) ===
	// Layout: ┌─...─┘  (gap)  └─...─┐
	var l3 strings.Builder
	l3.WriteString(bdr(nb.TopLeft))
	if activeX1 > 1 {
		l3.WriteString(bdr(strings.Repeat(nb.Top, activeX1-1)))
	}
	l3.WriteString(bdr(nb.BottomRight)) // ┘
	l3.WriteString(strings.Repeat(" ", activeInnerW))
	l3.WriteString(bdr(nb.BottomLeft)) // └
	afterGap := activeX1 + activeInnerW + 2
	fillRight := width - 1 - afterGap
	if fillRight > 0 {
		l3.WriteString(bdr(strings.Repeat(nb.Top, fillRight)))
	}
	l3.WriteString(bdr(nb.TopRight)) // ┐

	return l1.String() + "\n" + l2.String() + "\n" + l3.String()
}

// wrapContentPanel wraps content with left, right, and bottom borders (no top).
// The tab bar separator serves as the top border.
func wrapContentPanel(width int, content string) string {
	return lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderLeft(true).
		BorderRight(true).
		BorderBottom(true).
		BorderTop(false).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(width - 2). // exclude left+right border width
		Render(content)
}

// renderStatusBar renders the bottom status bar with a hint and help toggle.
// Hint is truncated if it would cause line wrapping.
func renderStatusBar(width int, hint string, showHelpToggle bool) string {
	right := ""
	if showHelpToggle {
		right = primaryStyle.Render("? help")
	} else {
		right = primaryStyle.Render("? close help")
	}

	rightW := lipgloss.Width(right)
	maxHintW := width - rightW - 4 // -4 for padding + min gap
	if maxHintW < 0 {
		maxHintW = 0
	}

	// Truncate hint to available space
	hintText := hint
	if lipgloss.Width(hintText) > maxHintW {
		hintText = truncate(hintText, maxHintW)
	}
	left := textDimStyle.Render(hintText)

	leftW := lipgloss.Width(left)
	gap := width - leftW - rightW - 2 // -2 for padding
	if gap < 0 {
		gap = 0
	}

	inner := left + strings.Repeat(" ", gap) + right

	return lipgloss.NewStyle().
		Padding(0, 1).
		Width(width).
		Render(inner)
}
