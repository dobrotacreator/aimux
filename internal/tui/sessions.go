// internal/tui/sessions.go
package tui

import (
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
}

func newSessionsModel(store *db.Store) sessionsModel {
	return sessionsModel{store: store}
}

func (m sessionsModel) loadSessions() tea.Msg {
	projects, _ := m.store.ListProjects()
	statuses, _ := monitor.PollAll(projects)
	return sessionsMsg(statuses)
}

func (m sessionsModel) Update(msg tea.Msg) (sessionsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case sessionsMsg:
		m.sessions = []monitor.SessionStatus(msg)
		if m.cursor >= len(m.sessions) {
			m.cursor = max(0, len(m.sessions)-1)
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

	// Find the project to determine docker vs local
	projects, _ := m.store.ListProjects()
	for _, p := range projects {
		if p.Name == s.ProjectName {
			if p.Type == "docker" && p.ContainerID != nil {
				args = tmux.DockerAttachArgs(*p.ContainerID, s.SessionName)
			} else {
				args = tmux.AttachArgs(s.SessionName)
			}
			break
		}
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

func (m sessionsModel) View() string {
	if len(m.sessions) == 0 {
		return "\n  No active sessions.\n  Register projects: aimux project add --name <name> --type docker --container <id>\n"
	}

	var b strings.Builder

	// Header
	header := fmt.Sprintf("  %-16s %-14s %-18s %s", "PROJECT", "SESSION", "STATE", "LAST ACTION")
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252")).Render(header))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")

	// Rows
	visible := m.height - 4 // header + separator + bottom panel space
	if visible < 1 {
		visible = 10
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.sessions) && i < start+visible; i++ {
		s := m.sessions[i]

		icon := stateIcon(s.State)
		stateText := stateStyle(s.State).Render(fmt.Sprintf("%s %-15s", icon, s.State))

		lastAction := s.LastAction
		if lastAction == "" {
			lastAction = "—"
		}
		if len(lastAction) > 30 {
			lastAction = lastAction[:27] + "..."
		}

		line := fmt.Sprintf("  %-16s %-14s %s  %s",
			s.ProjectName, s.SessionName, stateText, lastAction)

		if i == m.cursor {
			line = lipgloss.NewStyle().Background(lipgloss.Color("237")).Width(m.width).Render(line)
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
					icon = "~"
				default:
					icon = " "
				}
				fmt.Fprintf(&b, "  [%s] %s\n", icon, item.Subject)
				shown++
			}
		} else {
			b.WriteString("  No task info available\n")
		}
	}

	return b.String()
}
