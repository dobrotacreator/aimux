// internal/tui/sessions.go
package tui

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"aimux/internal/db"
	"aimux/internal/monitor"
	"aimux/internal/tmux"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type sessionsModel struct {
	store    *db.Store
	sessions []monitor.SessionStatus
	cursor   int
	width    int
	height   int
	loading  bool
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
		m.sessions = msg.sessions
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

func (m sessionsModel) StatusHint() string {
	return "↑↓ navigate | Enter attach | r refresh | ? help"
}

func (m sessionsModel) View() string {
	if m.loading && len(m.sessions) == 0 {
		return "\n  Loading sessions...\n"
	}
	if len(m.sessions) == 0 {
		return "\n  No active sessions.\n  Register projects: aimux project add --name <name> --type docker --container <id>\n"
	}

	var b strings.Builder

	// Calculate column widths based on terminal width
	projW := max(8, m.width*20/100)
	sessW := max(8, m.width*18/100)
	stateW := max(10, m.width*22/100)

	// Header
	header := fmt.Sprintf("  %-*s %-*s %-*s %s", projW, "PROJECT", sessW, "SESSION", stateW, "STATE", "LAST ACTION")
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252")).Render(header))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")

	// Rows
	visible := m.height - 4 // header + separator + bottom panel space
	if visible < 1 {
		visible = 1
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.sessions) && i < start+visible; i++ {
		s := m.sessions[i]

		icon := stateIcon(s.State)
		stateText := stateStyle(s.State).Render(fmt.Sprintf("%s %-*s", icon, stateW-2, s.State))

		lastAction := s.LastAction
		if lastAction == "" {
			lastAction = "—"
		}
		lastAction = truncate(lastAction, 30)

		projName := truncate(s.ProjectName, projW)
		sessName := truncate(s.SessionName, sessW)
		line := fmt.Sprintf("  %-*s %-*s %s  %s",
			projW, projName, sessW, sessName, stateText, lastAction)

		if i == m.cursor {
			line = selectedRowStyle.Width(m.width).Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	// Bottom panel: task preview for selected session
	if m.cursor < len(m.sessions) {
		s := m.sessions[m.cursor]
		b.WriteString("\n")
		b.WriteString(strings.Repeat("─", m.width))
		b.WriteString("\n")

		if s.Tasks != nil && s.Tasks.Total > 0 {
			fmt.Fprintf(&b, "  Tasks: %d/%d done\n", s.Tasks.Completed, s.Tasks.Total)
			shown := 0
			for _, item := range s.Tasks.Items {
				if shown >= 3 {
					break
				}
				var icon string
				switch item.Status {
				case "completed":
					icon = "x"
				case "in_progress":
					icon = ">"
				default:
					icon = " "
				}
				subjectWidth := max(10, m.width-8) // account for "  [x] " prefix
				fmt.Fprintf(&b, "  [%s] %s\n", icon, truncate(item.Subject, subjectWidth))
				shown++
			}
		} else {
			b.WriteString("  No task info available\n")
		}
	}

	return b.String()
}
