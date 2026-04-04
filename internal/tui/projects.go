// internal/tui/projects.go
package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"aimux/internal/db"
	"aimux/internal/session"
	"aimux/internal/status"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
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

const (
	formName = iota
	formType
	formContainer
	formWorkDir
	formStatusDir
	formFieldCount
)

type projectsModel struct {
	store       *db.Store
	projects    []db.Project
	cursor      int
	width       int
	height      int
	mode        projectMode
	confirmName string
	form        [formFieldCount]textinput.Model
	focusIndex  int
	formErr     string
	newProject  *db.Project
	loading     bool
}

func newProjectsModel(store *db.Store) projectsModel {
	return projectsModel{store: store, loading: true}
}

func (m *projectsModel) initForm() {
	for i := range m.form {
		m.form[i] = textinput.New()
		m.form[i].CharLimit = 200
	}
	m.form[formName].Placeholder = "Project name (required)"
	m.form[formType].Placeholder = "docker"
	m.form[formType].SetValue("docker")
	m.form[formContainer].Placeholder = "Container name or ID"
	m.form[formWorkDir].Placeholder = "/workspace"
	m.form[formWorkDir].SetValue("/workspace")
	m.form[formStatusDir].Placeholder = status.DefaultStatusDir
	m.form[formStatusDir].SetValue(status.DefaultStatusDir)
	m.focusIndex = 0
	m.form[formName].Focus()
	m.formErr = ""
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
		m.loading = false
		m.projects = []db.Project(msg)
		if m.cursor >= len(m.projects) {
			m.cursor = max(0, len(m.projects)-1)
		}
		return m, nil

	case tea.KeyMsg:
		if m.mode == projectConfirming {
			return m.handleConfirm(msg)
		}
		if m.mode == projectAdding {
			return m.handleForm(msg)
		}
		if m.mode == projectSetupPrompt {
			return m.handleSetupPrompt(msg)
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
			m.mode = projectAdding
			m.initForm()
			return m, textinput.Blink
		case key.Matches(msg, keys.Delete):
			if m.cursor < len(m.projects) {
				m.confirmName = m.projects[m.cursor].Name
				m.mode = projectConfirming
			}
		case key.Matches(msg, keys.Setup):
			if m.cursor < len(m.projects) {
				return m.runSetup()
			}
		case key.Matches(msg, keys.NewSession):
			if m.cursor < len(m.projects) {
				return m.startSession()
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

func (m projectsModel) handleForm(msg tea.KeyMsg) (projectsModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = projectNormal
		m.formErr = ""
		return m, nil

	case "tab", "shift+tab":
		// Toggle type value when leaving the Type field
		if m.focusIndex == formType {
			if m.form[formType].Value() == "docker" {
				m.form[formType].SetValue("local")
			} else {
				m.form[formType].SetValue("docker")
			}
		}

		// Advance focus
		if msg.String() == "tab" {
			m.focusIndex = (m.focusIndex + 1) % formFieldCount
		} else {
			m.focusIndex = (m.focusIndex - 1 + formFieldCount) % formFieldCount
		}

		// Skip Container when type is local
		if m.focusIndex == formContainer && m.form[formType].Value() == "local" {
			if msg.String() == "tab" {
				m.focusIndex = formWorkDir
			} else {
				m.focusIndex = formType
			}
		}

		// Update focus state
		for i := range m.form {
			if i == m.focusIndex {
				m.form[i].Focus()
			} else {
				m.form[i].Blur()
			}
		}
		return m, textinput.Blink

	case "enter":
		return m.submitForm()
	}

	var cmd tea.Cmd
	m.form[m.focusIndex], cmd = m.form[m.focusIndex].Update(msg)
	return m, cmd
}

func (m projectsModel) submitForm() (projectsModel, tea.Cmd) {
	name := strings.TrimSpace(m.form[formName].Value())
	ptype := strings.TrimSpace(m.form[formType].Value())
	container := strings.TrimSpace(m.form[formContainer].Value())
	workDir := strings.TrimSpace(m.form[formWorkDir].Value())
	statusDir := strings.TrimSpace(m.form[formStatusDir].Value())

	if name == "" {
		m.formErr = "Name is required"
		return m, nil
	}
	if ptype != "docker" && ptype != "local" {
		m.formErr = "Type must be docker or local"
		return m, nil
	}
	if ptype == "docker" && container == "" {
		m.formErr = "Container is required for docker projects"
		return m, nil
	}
	if workDir == "" {
		workDir = "/workspace"
	}
	if statusDir == "" {
		statusDir = status.DefaultStatusDir
	}

	p := db.Project{
		Name:      name,
		Type:      ptype,
		WorkDir:   workDir,
		StatusDir: statusDir,
	}
	if container != "" {
		p.ContainerID = &container
	}

	created, err := m.store.CreateProject(p)
	if err != nil {
		m.formErr = err.Error()
		return m, nil
	}

	m.formErr = ""

	if created.Type == "docker" && created.ContainerID != nil {
		m.mode = projectSetupPrompt
		m.newProject = &created
		return m, nil
	}

	m.mode = projectNormal
	return m, m.loadProjects
}

func (m projectsModel) handleSetupPrompt(msg tea.KeyMsg) (projectsModel, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		m.mode = projectNormal
		if m.newProject == nil || m.newProject.ContainerID == nil {
			return m, m.loadProjects
		}
		container := *m.newProject.ContainerID
		workDir := m.newProject.WorkDir
		m.newProject = nil
		exe, err := os.Executable()
		if err != nil {
			return m, func() tea.Msg { return errMsg{err} }
		}
		c := exec.Command(exe, "setup", "--work-dir", workDir, container)
		return m, tea.ExecProcess(c, func(err error) tea.Msg {
			if err != nil {
				return errMsg{fmt.Errorf("setup failed: %w", err)}
			}
			return tickMsg{}
		})
	case "n", "N", "esc":
		m.mode = projectNormal
		m.newProject = nil
		return m, m.loadProjects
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
	c := exec.Command(exe, "setup", "--work-dir", p.WorkDir, *p.ContainerID)
	return m, tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return errMsg{err}
		}
		return tickMsg{}
	})
}

func (m projectsModel) startSession() (projectsModel, tea.Cmd) {
	if m.cursor >= len(m.projects) {
		return m, nil
	}
	p := m.projects[m.cursor]
	return m, func() tea.Msg {
		name, err := session.Create(p, "")
		if err != nil {
			return errMsg{err}
		}
		return infoMsg{text: fmt.Sprintf("Session %q started", name)}
	}
}

func (m projectsModel) StatusHint() string {
	return "↑↓ navigate | a add | n new session | d delete | s setup | ? help"
}

func (m projectsModel) View() string {
	if m.loading && len(m.projects) == 0 {
		return "\n  Loading projects...\n"
	}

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

	// Add form
	if m.mode == projectAdding {
		b.WriteString("\n  Add Project\n")
		b.WriteString("  " + strings.Repeat("─", max(1, m.width-4)) + "\n")
		labels := []string{"Name:", "Type:", "Container:", "Work Dir:", "Status Dir:"}
		for i, label := range labels {
			if i == formContainer && m.form[formType].Value() == "local" {
				continue
			}
			prefix := "  "
			if i == m.focusIndex {
				prefix = "> "
			}
			fmt.Fprintf(&b, "  %s%-12s %s\n", prefix, label, m.form[i].View())
		}
		if m.formErr != "" {
			fmt.Fprintf(&b, "\n  %s\n", lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Render(m.formErr))
		}
		b.WriteString("\n  Tab: next field | Enter: save | Esc: cancel\n")
		return b.String()
	}

	// Setup prompt after creation
	if m.mode == projectSetupPrompt && m.newProject != nil {
		ctr := ""
		if m.newProject.ContainerID != nil {
			ctr = *m.newProject.ContainerID
		}
		fmt.Fprintf(&b, "\n  Project %q created. Run setup for container %q? (y/n)\n", m.newProject.Name, ctr)
		return b.String()
	}

	if len(m.projects) == 0 {
		b.WriteString("\n  No projects. Press 'a' to add one.\n")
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
			line = selectedRowStyle.Width(m.width).Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}
