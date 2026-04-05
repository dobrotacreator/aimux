// internal/tui/theme.go
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// --- Color Palette (ANSI 256) ---

const (
	colorPrimary    = lipgloss.Color("218") // #f9a8d4 — soft pink
	colorPrimaryDim = lipgloss.Color("175") // #d4789c //nolint:unused // design system
	colorAccent     = lipgloss.Color("141") // #818cf8 — indigo

	colorBgBase   = lipgloss.Color("234") // #121218 //nolint:unused // design system
	colorBgRaised = lipgloss.Color("236") // #1c1c24
	colorBgDetail = lipgloss.Color("235") // #16161e
	colorBorder   = lipgloss.Color("237") // #2a2a35

	colorTextPrimary   = lipgloss.Color("254") // #e4e4e7
	colorTextSecondary = lipgloss.Color("248") // #a1a1aa
	colorTextMuted     = lipgloss.Color("243") // #71717a
	colorTextDim       = lipgloss.Color("240") // #52525b

	colorSuccess = lipgloss.Color("79")  // #34d399
	colorWarning = lipgloss.Color("220") // #fbbf24
	colorError   = lipgloss.Color("210") // #f87171
	colorInfo    = lipgloss.Color("117") // #38bdf8
)

// --- Reusable Styles ---

var (
	selectedRowStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorTextPrimary).
				Background(colorBgDetail).
				BorderLeft(true).
				BorderStyle(lipgloss.ThickBorder()).
				BorderForeground(colorPrimary)

	headerStyle = lipgloss.NewStyle().
			Foreground(colorTextDim)

	textPrimaryStyle   = lipgloss.NewStyle().Foreground(colorTextPrimary)
	textSecondaryStyle = lipgloss.NewStyle().Foreground(colorTextSecondary) //nolint:unused // design system
	textMutedStyle     = lipgloss.NewStyle().Foreground(colorTextMuted)
	textDimStyle       = lipgloss.NewStyle().Foreground(colorTextDim)

	successStyle = lipgloss.NewStyle().Foreground(colorSuccess)
	warningStyle = lipgloss.NewStyle().Foreground(colorWarning)
	errorStyle   = lipgloss.NewStyle().Foreground(colorError)
	infoStyle    = lipgloss.NewStyle().Foreground(colorInfo)

	accentStyle  = lipgloss.NewStyle().Foreground(colorAccent) //nolint:unused // design system
	primaryStyle = lipgloss.NewStyle().Foreground(colorPrimary)
)

// --- Session State ---

func stateStyle(state string) lipgloss.Style {
	switch state {
	case "active":
		return successStyle
	case "waiting_for_input":
		return warningStyle
	case "tool_executing":
		return infoStyle
	default:
		return textDimStyle
	}
}

func stateIcon(state string) string {
	switch state {
	case "active":
		return "\u280b"
	case "waiting_for_input":
		return "\u25cf"
	case "tool_executing":
		return "\u25c6"
	default:
		return "\u25cb"
	}
}

// --- Priority ---

func priorityStyle(p string) lipgloss.Style {
	switch p {
	case "high":
		return errorStyle
	case "medium":
		return warningStyle
	default:
		return successStyle
	}
}

func priorityIcon(p string) string {
	switch p {
	case "high":
		return "\u25b2"
	case "medium":
		return "\u25a0"
	default:
		return "\u25bd"
	}
}

// --- Task Status ---

func taskIcon(status string) string {
	switch status {
	case "completed":
		return "\u2713"
	case "in_progress":
		return "\u25b8"
	default:
		return "\u25cb"
	}
}

func taskStyle(status string) lipgloss.Style { //nolint:unused // design system
	switch status {
	case "completed":
		return successStyle
	case "in_progress":
		return primaryStyle
	default:
		return textDimStyle
	}
}

// --- Helpers ---

// padRight pads a (potentially ANSI-styled) string to the given visible width.
// Unlike fmt.Sprintf("%-*s"), this correctly handles ANSI escape codes.
func padRight(s string, width int) string {
	vw := lipgloss.Width(s)
	if vw >= width {
		return s
	}
	return s + strings.Repeat(" ", width-vw)
}

// stateDisplayName returns a short display name for session states.
func stateDisplayName(state string) string {
	switch state {
	case "waiting_for_input":
		return "waiting"
	case "tool_executing":
		return "executing"
	default:
		return state
	}
}

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 3 {
		return string(runes[:n])
	}
	return string(runes[:n-3]) + "..."
}
