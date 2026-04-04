// internal/tui/styles.go
package tui

import "github.com/charmbracelet/lipgloss"

var (
	activeTabStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			Padding(0, 2)

	inactiveTabStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("243")).
				Padding(0, 2)

	tabBarStyle = lipgloss.NewStyle().
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("240"))

	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	// Session states
	stateActiveStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("214")) // orange
	stateWaitingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))  // green
	stateExecStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))  // blue
	stateStoppedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("245")) // grey

	// Priorities
	priorityHighStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")) // red
	priorityMediumStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214")) // yellow
	priorityLowStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))  // green

	// Selected row
	selectedRowStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("62")).
				Bold(true)
)

func stateStyle(state string) lipgloss.Style {
	switch state {
	case "active":
		return stateActiveStyle
	case "waiting_for_input":
		return stateWaitingStyle
	case "tool_executing":
		return stateExecStyle
	default:
		return stateStoppedStyle
	}
}

func stateIcon(state string) string {
	switch state {
	case "active":
		return "~"
	case "waiting_for_input":
		return "?"
	case "tool_executing":
		return ">"
	case "stopped":
		return "#"
	default:
		return " "
	}
}

func priorityStyle(p string) lipgloss.Style {
	switch p {
	case "high":
		return priorityHighStyle
	case "medium":
		return priorityMediumStyle
	default:
		return priorityLowStyle
	}
}
