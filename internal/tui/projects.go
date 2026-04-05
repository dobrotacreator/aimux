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

type containerInfo struct {
	name   string
	status string
}

type containersMsg []containerInfo

type projectsModel struct {
	store           *db.Store
	projects        []db.Project
	cursor          int
	width           int
	height          int
	mode            projectMode
	confirmName     string
	form            [formFieldCount]textinput.Model
	focusIndex      int
	formErr         string
	newProject      *db.Project
	loading         bool
	containers      []containerInfo
	containerCursor int
	showContainerDD bool
}

func newProjectsModel(store *db.Store) projectsModel {
	return projectsModel{store: store, loading: true}
}

func loadContainers() tea.Msg {
	out, err := exec.Command("docker", "ps", "--format", "{{.Names}}\t{{.Status}}").Output()
	if err != nil {
		return containersMsg(nil)
	}
	var containers []containerInfo
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) >= 1 && parts[0] != "" {
			st := "running"
			if len(parts) >= 2 {
				st = parts[1]
			}
			containers = append(containers, containerInfo{name: parts[0], status: st})
		}
	}
	return containersMsg(containers)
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
	m.containerCursor = 0
	m.showContainerDD = false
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

func (m projectsModel) filteredContainers() []containerInfo {
	query := strings.ToLower(strings.TrimSpace(m.form[formContainer].Value()))
	if query == "" {
		return m.containers
	}
	var result []containerInfo
	for _, c := range m.containers {
		if strings.Contains(strings.ToLower(c.name), query) {
			result = append(result, c)
		}
	}
	return result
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

	case containersMsg:
		m.containers = []containerInfo(msg)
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
			return m, tea.Batch(textinput.Blink, loadContainers)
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
	k := msg.String()

	// Global form keys
	switch k {
	case "esc":
		if m.showContainerDD {
			m.showContainerDD = false
			return m, nil
		}
		m.mode = projectNormal
		m.formErr = ""
		return m, nil
	}

	// Type field: toggle behavior (no text editing)
	if m.focusIndex == formType {
		switch k {
		case " ", "left", "right":
			if m.form[formType].Value() == "docker" {
				m.form[formType].SetValue("local")
				m.form[formContainer].SetValue("")
				m.form[formWorkDir].SetValue("~/")
			} else {
				m.form[formType].SetValue("docker")
				m.form[formWorkDir].SetValue("/workspace")
			}
			return m, nil
		case "tab":
			return m.advanceFocus(true)
		case "shift+tab":
			return m.advanceFocus(false)
		case "enter":
			return m.submitForm()
		}
		return m, nil
	}

	// Container field: dropdown behavior
	if m.focusIndex == formContainer && m.showContainerDD {
		filtered := m.filteredContainers()
		switch k {
		case "up":
			if m.containerCursor > 0 {
				m.containerCursor--
			}
			return m, nil
		case "down":
			if m.containerCursor < len(filtered)-1 {
				m.containerCursor++
			}
			return m, nil
		case "enter":
			if m.containerCursor < len(filtered) {
				m.form[formContainer].SetValue(filtered[m.containerCursor].name)
			}
			m.showContainerDD = false
			return m, nil
		case "tab":
			m.showContainerDD = false
			return m.advanceFocus(true)
		case "shift+tab":
			m.showContainerDD = false
			return m.advanceFocus(false)
		}
	}

	// Standard field keys
	switch k {
	case "tab":
		if m.focusIndex == formContainer {
			m.showContainerDD = false
		}
		return m.advanceFocus(true)
	case "shift+tab":
		if m.focusIndex == formContainer {
			m.showContainerDD = false
		}
		return m.advanceFocus(false)
	case "enter":
		if m.focusIndex == formContainer {
			m.showContainerDD = false
		}
		return m.submitForm()
	}

	// Text input handling
	var cmd tea.Cmd
	m.form[m.focusIndex], cmd = m.form[m.focusIndex].Update(msg)

	// Show dropdown as user types in container field
	if m.focusIndex == formContainer {
		m.showContainerDD = true
		m.containerCursor = 0
	}

	return m, cmd
}

func (m projectsModel) advanceFocus(forward bool) (projectsModel, tea.Cmd) {
	if forward {
		m.focusIndex = (m.focusIndex + 1) % formFieldCount
	} else {
		m.focusIndex = (m.focusIndex - 1 + formFieldCount) % formFieldCount
	}

	// Skip Container when type is local
	if m.focusIndex == formContainer && m.form[formType].Value() == "local" {
		if forward {
			m.focusIndex = formWorkDir
		} else {
			m.focusIndex = formType
		}
	}

	// Show dropdown when entering container field
	if m.focusIndex == formContainer {
		m.showContainerDD = true
		m.containerCursor = 0
	} else {
		m.showContainerDD = false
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
	switch m.mode {
	case projectAdding:
		return fmt.Sprintf("tab next field \u00b7 \u23ce save \u00b7 esc cancel    field %d/5", m.focusIndex+1)
	case projectConfirming:
		return "y confirm \u00b7 n/esc cancel"
	case projectSetupPrompt:
		return "y run setup \u00b7 n skip"
	default:
		return "\u2191\u2193 navigate \u00b7 a add \u00b7 n new session \u00b7 d delete \u00b7 s setup"
	}
}

func (m projectsModel) View() string {
	if m.loading && len(m.projects) == 0 {
		return textMutedStyle.Render("\n  Loading...\n")
	}

	var b strings.Builder

	// Form card (replaces normal view)
	if m.mode == projectAdding {
		b.WriteString(m.viewFormCard())
		b.WriteString("\n")

		// Dimmed list behind
		if len(m.projects) > 0 {
			b.WriteString(m.viewDimmedList())
		}
		return b.String()
	}

	// Delete confirmation card
	if m.mode == projectConfirming {
		b.WriteString(m.viewConfirmCard())
		b.WriteString("\n")

		// Dimmed list behind
		if len(m.projects) > 0 {
			b.WriteString(m.viewDimmedList())
		}
		return b.String()
	}

	// Setup prompt card
	if m.mode == projectSetupPrompt && m.newProject != nil {
		b.WriteString(m.viewSetupCard())
		b.WriteString("\n")

		// Dimmed list behind
		if len(m.projects) > 0 {
			b.WriteString(m.viewDimmedList())
		}
		return b.String()
	}

	// Empty state
	if len(m.projects) == 0 {
		icon := textDimStyle.Render("\u25cb")
		title := textPrimaryStyle.Render("No projects")
		hint := textMutedStyle.Render("Press " + primaryStyle.Render("a") + textMutedStyle.Render(" to add one"))

		content := fmt.Sprintf("\n\n%s\n\n%s\n\n%s\n", icon, title, hint)
		b.WriteString(lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(content))
		return b.String()
	}

	// Normal list view
	b.WriteString(m.viewProjectList(false))
	return b.String()
}

func (m projectsModel) viewProjectList(dimmed bool) string {
	var b strings.Builder

	// Responsive column visibility
	showWorkDir := m.width >= 100
	showStatusDir := m.width >= 120

	// Column widths
	nameW := min(24, max(8, m.width*20/100))
	typeW := min(8, max(6, m.width*8/100))
	contW := min(22, max(12, m.width*18/100))
	workW := 0
	if showWorkDir {
		workW = min(32, max(10, m.width*22/100))
	}
	statW := 0
	if showStatusDir {
		statW = min(28, max(10, m.width*18/100))
	}

	// Redistribute hidden column widths
	if !showWorkDir && !showStatusDir {
		// Only NAME | TYPE | CONTAINER — give extra to NAME and CONTAINER
		extra := m.width - nameW - typeW - contW - 4
		if extra > 0 {
			nameW += extra * 40 / 100
			contW += extra * 60 / 100
		}
	} else if !showStatusDir {
		// NAME | TYPE | CONTAINER | WORK DIR — give extra to WORK DIR and CONTAINER
		extra := m.width - nameW - typeW - contW - workW - 5
		if extra > 0 {
			contW += extra / 2
			workW += extra / 2
		}
	}

	// Header
	var header string
	switch {
	case !showWorkDir:
		header = fmt.Sprintf("  %-*s %-*s %s",
			nameW, "NAME",
			typeW, "TYPE",
			"CONTAINER")
	case !showStatusDir:
		header = fmt.Sprintf("  %-*s %-*s %-*s %s",
			nameW, "NAME",
			typeW, "TYPE",
			contW, "CONTAINER",
			"WORK DIR")
	default:
		header = fmt.Sprintf("  %-*s %-*s %-*s %-*s %s",
			nameW, "NAME",
			typeW, "TYPE",
			contW, "CONTAINER",
			workW, "WORK DIR",
			"STATUS DIR")
	}
	b.WriteString(headerStyle.Width(m.width).Render(header))
	b.WriteString("\n\n")

	visible := m.height - 4
	if visible < 1 {
		visible = 1
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.projects) && i < start+visible; i++ {
		p := m.projects[i]

		containerID := "\u2014"
		if p.ContainerID != nil {
			containerID = *p.ContainerID
		}

		// Colored type
		var typeStr string
		switch p.Type {
		case "docker":
			typeStr = infoStyle.Render(truncate(p.Type, typeW))
		case "local":
			typeStr = successStyle.Render(truncate(p.Type, typeW))
		default:
			typeStr = truncate(p.Type, typeW)
		}

		var line string
		switch {
		case !showWorkDir:
			line = fmt.Sprintf("  %-*s %s %s",
				nameW, truncate(p.Name, nameW),
				padRight(typeStr, typeW),
				truncate(containerID, contW))
		case !showStatusDir:
			line = fmt.Sprintf("  %-*s %s %-*s %s",
				nameW, truncate(p.Name, nameW),
				padRight(typeStr, typeW),
				contW, truncate(containerID, contW),
				truncate(p.WorkDir, workW))
		default:
			line = fmt.Sprintf("  %-*s %s %-*s %-*s %-*s",
				nameW, truncate(p.Name, nameW),
				padRight(typeStr, typeW),
				contW, truncate(containerID, contW),
				workW, truncate(p.WorkDir, workW),
				statW, truncate(p.StatusDir, statW),
			)
		}

		if dimmed {
			line = textDimStyle.Width(m.width).Render(line)
		} else if i == m.cursor {
			line = selectedRowStyle.Width(m.width - 1).Render(line)
		} else {
			line = padRight(line, m.width)
		}

		if i > start {
			b.WriteString("\n")
		}
		b.WriteString(line)
	}

	return b.String()
}

func (m projectsModel) viewDimmedList() string {
	return m.viewProjectList(true)
}

func (m projectsModel) viewFormCard() string {
	cardW := min(m.width-4, 60)
	if cardW < 36 {
		cardW = 36
	}

	var content strings.Builder

	// Title
	content.WriteString(primaryStyle.Bold(true).Render("NEW PROJECT"))
	content.WriteString("\n\n")

	labels := []string{"Name:", "Type:", "Container:", "Work Dir:", "Status Dir:"}
	labelW := 12

	for i, label := range labels {
		// Skip container for local
		if i == formContainer && m.form[formType].Value() == "local" {
			continue
		}

		active := i == m.focusIndex

		// Prefix
		var prefix string
		if active {
			prefix = primaryStyle.Render("\u25b8 ")
		} else {
			prefix = "  "
		}

		// Label
		var styledLabel string
		if active {
			styledLabel = textPrimaryStyle.Render(fmt.Sprintf("%-*s", labelW, label))
		} else {
			styledLabel = textDimStyle.Render(fmt.Sprintf("%-*s", labelW, label))
		}

		// Field content
		var fieldContent string
		if i == formType {
			// Toggle display
			fieldContent = m.renderTypeToggle()
		} else {
			fieldContent = m.form[i].View()
			// Show default hint for workDir and statusDir
			if i == formWorkDir && m.form[i].Value() == "/workspace" && !active {
				fieldContent += textDimStyle.Render(" (default)")
			}
			if i == formStatusDir && m.form[i].Value() == status.DefaultStatusDir && !active {
				fieldContent += textDimStyle.Render(" (default)")
			}
		}

		content.WriteString(prefix + styledLabel + fieldContent)
		content.WriteString("\n")

		// Dropdown below container field
		if i == formContainer && m.showContainerDD && active {
			content.WriteString(m.renderContainerDropdown(cardW - 4))
		}
	}

	if m.formErr != "" {
		content.WriteString("\n")
		content.WriteString(errorStyle.Render(m.formErr))
	}

	borderColor := colorBorder
	if m.formErr != "" {
		borderColor = colorError
	}

	card := lipgloss.NewStyle().
		Background(colorBgDetail).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(1, 2).
		Width(cardW).
		Render(content.String())

	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(card)
}

func (m projectsModel) renderTypeToggle() string {
	isDocker := m.form[formType].Value() == "docker"
	active := m.focusIndex == formType

	var dockerLabel, localLabel string
	if isDocker {
		dockerLabel = primaryStyle.Bold(true).Render("docker")
		localLabel = textDimStyle.Render("local")
	} else {
		dockerLabel = textDimStyle.Render("docker")
		localLabel = primaryStyle.Bold(true).Render("local")
	}

	sep := textDimStyle.Render(" | ")
	result := dockerLabel + sep + localLabel

	if active {
		result += textMutedStyle.Render("  \u2190\u2192/space")
	}

	return result
}

func (m projectsModel) renderContainerDropdown(maxW int) string {
	filtered := m.filteredContainers()
	if len(filtered) == 0 {
		return textDimStyle.Render("    (no containers found)\n")
	}

	query := strings.ToLower(strings.TrimSpace(m.form[formContainer].Value()))

	var b strings.Builder
	visible := min(len(filtered), 5) // show max 5 items
	for i := 0; i < visible; i++ {
		c := filtered[i]
		nameStr := truncate(c.name, maxW-20)

		// Highlight matching substring
		highlightedName := m.highlightMatch(nameStr, query)

		var line string
		if i == m.containerCursor {
			line = primaryStyle.Render("  \u25b8 ") + highlightedName
			line += textMutedStyle.Render("  " + truncate(c.status, 14))
		} else {
			line = "    " + highlightedName
			line += textDimStyle.Render("  " + truncate(c.status, 14))
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	if len(filtered) > visible {
		b.WriteString(textDimStyle.Render(fmt.Sprintf("    ... +%d more", len(filtered)-visible)))
		b.WriteString("\n")
	}
	return b.String()
}

// highlightMatch renders a container name with the matching query substring highlighted.
func (m projectsModel) highlightMatch(name, query string) string {
	if query == "" {
		return textSecondaryStyle.Render(name)
	}
	idx := strings.Index(strings.ToLower(name), query)
	if idx < 0 {
		return textSecondaryStyle.Render(name)
	}
	before := name[:idx]
	match := name[idx : idx+len(query)]
	after := name[idx+len(query):]
	return textSecondaryStyle.Render(before) + primaryStyle.Render(match) + textSecondaryStyle.Render(after)
}

func (m projectsModel) viewConfirmCard() string {
	cardW := min(m.width-4, 50)
	if cardW < 30 {
		cardW = 30
	}

	var content strings.Builder

	content.WriteString(errorStyle.Bold(true).Render(fmt.Sprintf("Delete project %q?", m.confirmName)))
	content.WriteString("\n\n")
	content.WriteString(textDimStyle.Render("This will not remove the container or files."))
	content.WriteString("\n\n")
	content.WriteString("Press " + errorStyle.Render("y") + textMutedStyle.Render(" to confirm") +
		textMutedStyle.Render(" · ") +
		textSecondaryStyle.Render("n") + textMutedStyle.Render(" / esc to cancel"))

	card := lipgloss.NewStyle().
		Background(colorBgDetail).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(colorError).
		Padding(1, 2).
		Width(cardW).
		Render(content.String())

	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(card)
}

func (m projectsModel) viewSetupCard() string {
	cardW := min(m.width-4, 55)
	if cardW < 30 {
		cardW = 30
	}

	var content strings.Builder

	name := ""
	if m.newProject != nil {
		name = m.newProject.Name
	}
	content.WriteString(successStyle.Bold(true).Render(fmt.Sprintf("\u2713 Project %q created", name)))
	content.WriteString("\n\n")
	content.WriteString(textSecondaryStyle.Render("Run setup to install hooks and configure the container?"))
	content.WriteString("\n\n")
	content.WriteString("Press " + successStyle.Render("y") + textMutedStyle.Render(" to setup") +
		textMutedStyle.Render(" · ") +
		textSecondaryStyle.Render("n") + textMutedStyle.Render(" to skip"))

	card := lipgloss.NewStyle().
		Background(colorBgDetail).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(colorSuccess).
		Padding(1, 2).
		Width(cardW).
		Render(content.String())

	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(card)
}
