// internal/tui/sessions.go
package tui

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"aimux/internal/db"
	"aimux/internal/monitor"
	"aimux/internal/tmux"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type sessionsModel struct {
	store        *db.Store
	sessions     []monitor.SessionStatus
	cursor       int
	width        int
	height       int
	loading      bool
	spinnerFrame string
}

func newSessionsModel(store *db.Store) sessionsModel {
	return sessionsModel{store: store, loading: true}
}

type sessionsWithErrMsg struct {
	sessions []monitor.SessionStatus
	err      error
}

func (m sessionsModel) loadSessions() tea.Msg {
	projects, err := m.store.ListProjects()
	if err != nil {
		return errMsg{err}
	}
	statuses, err := monitor.PollAll(context.Background(), projects)
	return sessionsWithErrMsg{sessions: statuses, err: err}
}

func (m sessionsModel) Update(msg tea.Msg) (sessionsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case sessionsWithErrMsg:
		m.loading = false
		// Remember selected session name
		var selectedName string
		if m.cursor < len(m.sessions) {
			selectedName = m.sessions[m.cursor].SessionName
		}
		m.sessions = msg.sessions
		// Restore cursor to same session
		if selectedName != "" {
			for i, s := range m.sessions {
				if s.SessionName == selectedName {
					m.cursor = i
					break
				}
			}
		}
		if m.cursor >= len(m.sessions) {
			m.cursor = max(0, len(m.sessions)-1)
		}
		if msg.err != nil {
			return m, func() tea.Msg { return errMsg{msg.err} }
		}
		return m, nil

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.sessions)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Enter):
			return m, m.attachSelected()
		case key.Matches(msg, keys.Stop):
			return m, m.stopSelected()
		}
	}
	return m, nil
}

func (m sessionsModel) attachSelected() tea.Cmd {
	if m.cursor >= len(m.sessions) {
		return nil
	}

	s := m.sessions[m.cursor]
	var args []string

	if s.ProjectType == "docker" {
		projects, err := m.store.ListProjects()
		if err != nil {
			return func() tea.Msg { return errMsg{err} }
		}
		for _, p := range projects {
			if p.Name == s.ProjectName && p.ContainerID != nil {
				args = tmux.DockerAttachArgs(*p.ContainerID, s.SessionName)
				break
			}
		}
	} else {
		args = tmux.AttachArgs(s.SessionName)
	}

	if len(args) == 0 {
		return nil
	}

	c := exec.Command(args[0], args[1:]...)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		// After returning from tmux, refresh sessions
		return tickMsg{}
	})
}

func (m sessionsModel) stopSelected() tea.Cmd {
	if m.cursor >= len(m.sessions) {
		return nil
	}

	s := m.sessions[m.cursor]
	var killCmd *exec.Cmd

	if s.ProjectType == "docker" {
		projects, err := m.store.ListProjects()
		if err != nil {
			return func() tea.Msg { return errMsg{err} }
		}
		for _, p := range projects {
			if p.Name == s.ProjectName && p.ContainerID != nil {
				killCmd = exec.Command("docker", "exec", *p.ContainerID, "tmux", "kill-session", "-t", s.SessionName)
				break
			}
		}
	} else {
		killCmd = exec.Command("tmux", "kill-session", "-t", s.SessionName)
	}

	if killCmd == nil {
		return nil
	}

	return func() tea.Msg {
		if err := killCmd.Run(); err != nil {
			return errMsg{fmt.Errorf("stop session: %w", err)}
		}
		return infoMsg{text: fmt.Sprintf("Session %q stopped", s.SessionName)}
	}
}

func (m sessionsModel) StatusHint() string {
	return "↑↓ navigate · ⏎ attach · x stop · r refresh"
}

func (m sessionsModel) View() string {
	if m.loading && len(m.sessions) == 0 {
		return textMutedStyle.Render("\n  ⠋ Loading sessions...\n")
	}
	if len(m.sessions) == 0 {
		return m.viewEmpty()
	}

	var b strings.Builder

	// Responsive column visibility
	showTasks := m.width >= 80
	showLastAction := m.width >= 100

	// Proportional column widths: base 18% | 16% | 18% | 16% | remaining
	projW := min(28, max(8, m.width*18/100))
	sessW := min(28, max(8, m.width*16/100))
	stateW := min(16, max(8, m.width*18/100))
	tasksW := 0
	if showTasks {
		tasksW = min(16, max(8, m.width*16/100))
	}

	// Redistribute hidden column widths to visible columns
	if !showTasks && !showLastAction {
		// Only PROJECT | SESSION | STATE — give extra width to all three
		extra := m.width - projW - sessW - stateW - 4 // 4 for padding
		if extra > 0 {
			projW += extra * 35 / 100
			sessW += extra * 30 / 100
			stateW += extra * 35 / 100
		}
	} else if !showLastAction {
		// PROJECT | SESSION | STATE | TASKS — give extra to text columns
		extra := m.width - projW - sessW - stateW - tasksW - 5
		if extra > 0 {
			projW += extra / 3
			sessW += extra / 3
		}
	}

	// Column headers
	var header string
	switch {
	case !showTasks:
		header = fmt.Sprintf("  %-*s %-*s %s",
			projW, "PROJECT", sessW, "SESSION", "STATE")
	case !showLastAction:
		header = fmt.Sprintf("  %-*s %-*s %-*s %s",
			projW, "PROJECT", sessW, "SESSION", stateW, "STATE", "TASKS")
	default:
		header = fmt.Sprintf("  %-*s %-*s %-*s %-*s %s",
			projW, "PROJECT", sessW, "SESSION", stateW, "STATE", tasksW, "TASKS", "LAST ACTION")
	}
	b.WriteString(headerStyle.Width(m.width).Render(header))
	b.WriteString("\n\n")

	// Calculate visible rows — reserve space for detail card
	detailRows := 0
	if m.height >= 20 {
		detailRows = 10 // detail card space
	}
	visible := m.height - 2 - detailRows // header + separator row
	if visible < 1 {
		visible = 1
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.sessions) && i < start+visible; i++ {
		s := m.sessions[i]

		// State icon: spinner for active, static for others
		var icon string
		if s.State == "active" {
			icon = m.spinnerFrame
		} else {
			icon = stateIcon(s.State)
		}
		stateText := stateStyle(s.State).Render(fmt.Sprintf("%s %s", icon, stateDisplayName(s.State)))
		stateCell := padRight(stateText, stateW)

		projName := truncate(s.ProjectName, projW)
		sessName := truncate(s.SessionName, sessW)

		var line string
		switch {
		case !showTasks:
			line = fmt.Sprintf("  %-*s %-*s %s",
				projW, projName, sessW, sessName, stateCell)
		case !showLastAction:
			// Tasks: mini-bar + count
			tasksCell := padRight(textDimStyle.Render("\u2014"), tasksW)
			if s.Tasks != nil && s.Tasks.Total > 0 {
				barW := max(3, tasksW-7)
				bar := renderMiniBar(s, barW)
				count := fmt.Sprintf(" %d/%d", s.Tasks.Completed, s.Tasks.Total)
				tasksCell = padRight(bar+textMutedStyle.Render(count), tasksW)
			}
			line = fmt.Sprintf("  %-*s %-*s %s %s",
				projW, projName, sessW, sessName, stateCell, tasksCell)
		default:
			// Tasks: mini-bar + count
			tasksCell := padRight(textDimStyle.Render("\u2014"), tasksW)
			if s.Tasks != nil && s.Tasks.Total > 0 {
				barW := max(3, tasksW-7)
				bar := renderMiniBar(s, barW)
				count := fmt.Sprintf(" %d/%d", s.Tasks.Completed, s.Tasks.Total)
				tasksCell = padRight(bar+textMutedStyle.Render(count), tasksW)
			}

			// Last action
			actionW := max(5, m.width-projW-sessW-stateW-tasksW-6)
			lastAction := s.LastAction
			if lastAction == "" {
				lastAction = "\u2014"
			}
			lastAction = truncate(lastAction, actionW)

			line = fmt.Sprintf("  %-*s %-*s %s %s %s",
				projW, projName, sessW, sessName, stateCell, tasksCell,
				textMutedStyle.Render(lastAction))
		}

		if i == m.cursor {
			line = selectedRowStyle.Width(m.width - 1).Render(line)
		} else {
			line = padRight(line, m.width)
		}

		if i > start {
			b.WriteString("\n")
		}
		b.WriteString(line)
	}

	// Detail card for selected session (when height allows)
	if m.height >= 20 && m.cursor < len(m.sessions) {
		b.WriteString("\n")
		b.WriteString(m.viewDetailCard(m.sessions[m.cursor]))
	}

	return b.String()
}

// viewEmpty renders the empty state with a centered message.
func (m sessionsModel) viewEmpty() string {
	icon := textDimStyle.Render("○")
	title := textMutedStyle.Render("No active sessions")
	hint := textMutedStyle.Render("Go to ") + primaryStyle.Render("Projects") +
		textMutedStyle.Render(" tab and press ") + textSecondaryStyle.Render("n") +
		textMutedStyle.Render(" to start one")

	content := fmt.Sprintf("\n\n\n%s\n\n%s\n\n%s\n", icon, title, hint)

	return lipgloss.NewStyle().
		Width(m.width).
		Align(lipgloss.Center).
		Render(content)
}

// renderMiniBar renders a proportional bar of block characters for task progress.
func renderMiniBar(s monitor.SessionStatus, maxW int) string {
	if s.Tasks == nil || s.Tasks.Total == 0 || maxW <= 0 {
		return ""
	}

	total := s.Tasks.Total
	doneW := s.Tasks.Completed * maxW / total
	progW := s.Tasks.InProgress * maxW / total
	pendW := maxW - doneW - progW

	if pendW < 0 {
		pendW = 0
	}

	var b strings.Builder
	if doneW > 0 {
		b.WriteString(successStyle.Render(strings.Repeat("█", doneW)))
	}
	if progW > 0 {
		b.WriteString(primaryStyle.Render(strings.Repeat("█", progW)))
	}
	if pendW > 0 {
		b.WriteString(textDimStyle.Render(strings.Repeat("░", pendW)))
	}
	return b.String()
}

// viewDetailCard renders a detail panel for the selected session.
func (m sessionsModel) viewDetailCard(s monitor.SessionStatus) string {
	cardW := m.width - 2
	if cardW < 20 {
		cardW = 20
	}

	var b strings.Builder

	// Header: "project / session" + state icon
	var icon string
	if s.State == "active" {
		icon = m.spinnerFrame
	} else {
		icon = stateIcon(s.State)
	}
	var timer string
	if !s.Timestamp.IsZero() {
		ago := time.Since(s.Timestamp)
		timer = "  " + textDimStyle.Render(fmt.Sprintf("⏱ %dm ago", int(ago.Minutes())))
	}
	headerText := primaryStyle.Bold(true).Render(s.ProjectName+" / "+s.SessionName) +
		"  " + stateStyle(s.State).Render(icon+" "+s.State) + timer
	b.WriteString("  " + headerText + "\n")

	if s.Tasks != nil && s.Tasks.Total > 0 {
		// Progress bar
		barW := max(10, cardW-20)
		doneW := s.Tasks.Completed * barW / s.Tasks.Total
		emptyW := barW - doneW
		if emptyW < 0 {
			emptyW = 0
		}
		bar := primaryStyle.Render(strings.Repeat("█", doneW)) +
			textDimStyle.Render(strings.Repeat("░", emptyW))
		progress := textMutedStyle.Render(fmt.Sprintf(" %d/%d done", s.Tasks.Completed, s.Tasks.Total))
		b.WriteString("  " + textMutedStyle.Render("Progress ") + bar + progress + "\n")

		// Task list only when height >= 30
		if m.height >= 30 {
			b.WriteString("\n")
			shown := 0
			subjectW := max(10, cardW-8)
			for _, item := range s.Tasks.Items {
				if shown >= 5 {
					break
				}
				icon := taskIcon(item.Status)
				var line string
				switch item.Status {
				case "completed":
					line = "  " + successStyle.Render(icon) + " " +
						textMutedStyle.Render(truncate(item.Subject, subjectW))
				case "in_progress":
					line = "  " + primaryStyle.Render(icon) + " " +
						textPrimaryStyle.Render(truncate(item.Subject, subjectW))
				default:
					line = "  " + textDimStyle.Render(icon) + " " +
						textDimStyle.Render(truncate(item.Subject, subjectW))
				}
				b.WriteString(line + "\n")
				shown++
			}
		}
	} else {
		b.WriteString("  " + textMutedStyle.Render("No task info available") + "\n")
	}

	return lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Width(cardW).
		Padding(1, 0).
		Render(b.String())
}
