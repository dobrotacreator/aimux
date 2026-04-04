// internal/tui/projects.go
package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"aimux/internal/db"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type projectsMsg []db.Project

type projectMode int

const (
	projectNormal projectMode = iota
	projectAdding
	projectConfirming
	projectSetupPrompt
)

type projectsModel struct {
	store       *db.Store
	projects    []db.Project
	cursor      int
	width       int
	height      int
	mode        projectMode
	confirmName string
}

func newProjectsModel(store *db.Store) projectsModel {
	return projectsModel{store: store}
}

func (m projectsModel) isInputMode() bool {
	return m.mode != projectNormal
}

func (m projectsModel) loadProjects() tea.Msg {
	projects, err := m.store.ListProjects()
	if err != nil {
		return errMsg{err}
	}
	return projectsMsg(projects)
}

func (m projectsModel) Update(msg tea.Msg) (projectsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case projectsMsg:
		m.projects = []db.Project(msg)
		if m.cursor >= len(m.projects) {
			m.cursor = max(0, len(m.projects)-1)
		}
		return m, nil

	case tea.KeyMsg:
		if m.mode == projectConfirming {
			return m.handleConfirm(msg)
		}

		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.projects)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Add):
			// Form implementation in Task 3
		case key.Matches(msg, keys.Delete):
			if m.cursor < len(m.projects) {
				m.confirmName = m.projects[m.cursor].Name
				m.mode = projectConfirming
			}
		case key.Matches(msg, keys.Setup):
			if m.cursor < len(m.projects) {
				return m.runSetup()
			}
		}
	}
	return m, nil
}

func (m projectsModel) handleConfirm(msg tea.KeyMsg) (projectsModel, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		name := m.confirmName
		m.mode = projectNormal
		m.confirmName = ""
		if err := m.store.RemoveProject(name); err != nil {
			return m, func() tea.Msg { return errMsg{err} }
		}
		return m, m.loadProjects
	case "n", "N", "esc":
		m.mode = projectNormal
		m.confirmName = ""
	}
	return m, nil
}

func (m projectsModel) runSetup() (projectsModel, tea.Cmd) {
	if m.cursor >= len(m.projects) {
		return m, nil
	}
	p := m.projects[m.cursor]
	if p.Type != "docker" || p.ContainerID == nil {
		return m, func() tea.Msg {
			return errMsg{fmt.Errorf("setup is only available for docker projects")}
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return m, func() tea.Msg { return errMsg{err} }
	}
	c := exec.Command(exe, "setup", *p.ContainerID)
	return m, tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return errMsg{err}
		}
		return tickMsg{}
	})
}

func (m projectsModel) View() string {
	var b strings.Builder

	// Calculate column widths proportionally
	nameW := max(8, m.width*20/100)
	typeW := max(6, m.width*8/100)
	contW := max(12, m.width*18/100)
	workW := max(10, m.width*22/100)
	statW := max(10, m.width*18/100)

	// Header
	header := fmt.Sprintf("  %-*s %-*s %-*s %-*s %s",
		nameW, "NAME",
		typeW, "TYPE",
		contW, "CONTAINER",
		workW, "WORK DIR",
		"STATUS DIR")
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252")).Render(header))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")

	// Confirmation prompt
	if m.mode == projectConfirming {
		prompt := fmt.Sprintf("  Delete project %q? [y/N] ", m.confirmName)
		b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render(prompt))
		b.WriteString("\n\n")
	}

	if len(m.projects) == 0 {
		b.WriteString("\n  No projects registered. Use 'aimux project add' to add one.\n")
		return b.String()
	}

	visible := m.height - 4
	if m.mode == projectConfirming {
		visible -= 3
	}
	if visible < 1 {
		visible = 1
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.projects) && i < start+visible; i++ {
		p := m.projects[i]

		containerID := "—"
		if p.ContainerID != nil {
			containerID = *p.ContainerID
		}

		line := fmt.Sprintf("  %-*s %-*s %-*s %-*s %-*s",
			nameW, truncate(p.Name, nameW),
			typeW, truncate(p.Type, typeW),
			contW, truncate(containerID, contW),
			workW, truncate(p.WorkDir, workW),
			statW, truncate(p.StatusDir, statW),
		)

		if i == m.cursor {
			line = lipgloss.NewStyle().Background(lipgloss.Color("237")).Width(m.width).Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}
