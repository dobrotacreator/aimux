# Projects Tab Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a "Projects" tab to the TUI for managing registered projects (add, delete, setup) without leaving the interface.

**Architecture:** New `projectsModel` in `internal/tui/projects.go` following the same pattern as `todosModel`. Multi-field form using `bubbles/textinput`. Delete confirmation and setup integration via `tea.ExecProcess`. Tab order: Sessions | TODO | Projects.

**Tech Stack:** bubbletea, bubbles/textinput, lipgloss (all already in go.mod)

**Spec:** `docs/superpowers/specs/2026-04-04-projects-tab-design.md`

---

## File Structure

```
internal/tui/
├── app.go         # MODIFY: add projectsTab, update tab cycling, init, update, view
├── keys.go        # MODIFY: add Setup key binding
├── projects.go    # CREATE: projectsModel, form, view, all project tab logic
├── sessions.go    # unchanged
├── styles.go      # unchanged
└── todos.go       # unchanged
```

---

### Task 1: Add Setup Key Binding and projectsTab Constant

**Files:**
- Modify: `internal/tui/keys.go`
- Modify: `internal/tui/app.go`

- [ ] **Step 1: Add Setup key binding to keys.go**

Add a `Setup` field to `keyMap` and its binding to `keys`:

```go
// internal/tui/keys.go
type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Tab     key.Binding
	Enter   key.Binding
	Add     key.Binding
	Edit    key.Binding
	Delete  key.Binding
	Filter  key.Binding
	Search  key.Binding
	Refresh key.Binding
	Help    key.Binding
	Setup   key.Binding
	Quit    key.Binding
}

var keys = keyMap{
	Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Tab:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch tab")),
	Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "attach/toggle")),
	Add:     key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
	Edit:    key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit")),
	Delete:  key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
	Filter:  key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "filter")),
	Search:  key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
	Refresh: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
	Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
	Setup:   key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "setup")),
	Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
}
```

- [ ] **Step 2: Add projectsTab constant and update tab names in app.go**

In `internal/tui/app.go`, change:

```go
const (
	sessionsTab tab = iota
	todosTab
	projectsTab
)

var tabNames = []string{"Sessions", "TODO", "Projects"}
```

- [ ] **Step 3: Update tab cycling in app.go**

Replace the current two-tab toggle in `Update`:

```go
case key.Matches(msg, keys.Tab):
	a.activeTab = (a.activeTab + 1) % tab(len(tabNames))
	return a, nil
```

- [ ] **Step 4: Verify it compiles**

Run: `go build ./...`
Expected: Compilation will fail because `projectsModel` doesn't exist yet. That's expected — we'll create it in Task 2.

- [ ] **Step 5: Commit keys.go only (app.go will be committed with Task 2)**

```bash
git add internal/tui/keys.go
git commit -m "feat: add Setup key binding for projects tab"
```

---

### Task 2: Create projectsModel with Table View

**Files:**
- Create: `internal/tui/projects.go`
- Modify: `internal/tui/app.go`

- [ ] **Step 1: Create projects.go with projectsModel, loadProjects, basic Update, and table View**

```go
// internal/tui/projects.go
package tui

import (
	"fmt"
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
	confirmName string // project name pending deletion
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
		if m.mode == projectAdding || m.mode == projectSetupPrompt {
			// handled by form (Task 3)
			return m, nil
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
			// will be implemented in Task 3
		case key.Matches(msg, keys.Delete):
			if m.cursor < len(m.projects) {
				m.mode = projectConfirming
				m.confirmName = m.projects[m.cursor].Name
			}
		case key.Matches(msg, keys.Setup):
			return m.runSetup()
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
			return errMsg{fmt.Errorf("setup is for docker projects only")}
		}
	}

	// Shell out to aimux setup — TUI suspends, setup runs, TUI resumes
	exe, err := os.Executable()
	if err != nil {
		return m, func() tea.Msg { return errMsg{err} }
	}
	c := exec.Command(exe, "setup", *p.ContainerID)
	return m, tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return errMsg{fmt.Errorf("setup failed: %w", err)}
		}
		return projectsMsg(nil) // trigger reload
	})
}

func (m projectsModel) View() string {
	if len(m.projects) == 0 && m.mode == projectNormal {
		return "\n  No projects. Press 'a' to add one.\n"
	}

	var b strings.Builder

	// Confirmation prompt
	if m.mode == projectConfirming {
		fmt.Fprintf(&b, "\n  Delete project %q? (y/n)\n", m.confirmName)
		return b.String()
	}

	// Header
	nameW := max(8, m.width*20/100)
	typeW := max(6, m.width*10/100)
	ctrW := max(8, m.width*20/100)
	wdW := max(8, m.width*25/100)

	header := fmt.Sprintf("  %-*s %-*s %-*s %-*s %s",
		nameW, "NAME", typeW, "TYPE", ctrW, "CONTAINER", wdW, "WORK DIR", "STATUS DIR")
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252")).Render(header))
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")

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

		ctr := "—"
		if p.ContainerID != nil {
			ctr = *p.ContainerID
		}

		line := fmt.Sprintf("  %-*s %-*s %-*s %-*s %s",
			nameW, truncate(p.Name, nameW),
			typeW, p.Type,
			ctrW, truncate(ctr, ctrW),
			wdW, truncate(p.WorkDir, wdW),
			truncate(p.StatusDir, 20))

		if i == m.cursor {
			line = lipgloss.NewStyle().Background(lipgloss.Color("237")).Width(m.width).Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}
```

Note: `runSetup` uses `os.Executable()` and `exec.Command` — add `"os"` and `"os/exec"` to imports.

- [ ] **Step 2: Wire projectsModel into app.go**

Add `projects` field to App struct:

```go
type App struct {
	store     *db.Store
	activeTab tab
	sessions  sessionsModel
	todos     todosModel
	projects  projectsModel
	width     int
	height    int
	quitting  bool
	lastErr   string
	showHelp  bool
}
```

Update `NewApp`:

```go
func NewApp(store *db.Store) App {
	return App{
		store:    store,
		sessions: newSessionsModel(store),
		todos:    newTodosModel(store),
		projects: newProjectsModel(store),
	}
}
```

Update `Init` to load projects:

```go
func (a App) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		a.sessions.loadSessions,
		a.todos.loadTodos,
		a.projects.loadProjects,
	)
}
```

Update `Update` — input mode guard for projects tab:

```go
// After the todosTab input mode guard:
if a.activeTab == projectsTab && a.projects.isInputMode() {
	if msg.String() == "ctrl+c" {
		a.quitting = true
		return a, tea.Quit
	}
	var cmd tea.Cmd
	a.projects, cmd = a.projects.Update(msg)
	return a, cmd
}
```

Update `WindowSizeMsg` handler:

```go
case tea.WindowSizeMsg:
	a.width = msg.Width
	a.height = msg.Height
	contentHeight := max(1, msg.Height-4)
	a.sessions.width = msg.Width
	a.sessions.height = contentHeight
	a.todos.width = msg.Width
	a.todos.height = contentHeight
	a.projects.width = msg.Width
	a.projects.height = contentHeight
	return a, nil
```

Update `tickMsg` to also reload projects:

```go
case tickMsg:
	return a, tea.Batch(tickCmd(), a.sessions.loadSessions, a.todos.loadTodos, a.projects.loadProjects)
```

Update delegation in `Update`:

```go
var cmd tea.Cmd
switch a.activeTab {
case sessionsTab:
	a.sessions, cmd = a.sessions.Update(msg)
case todosTab:
	a.todos, cmd = a.todos.Update(msg)
case projectsTab:
	a.projects, cmd = a.projects.Update(msg)
}
return a, cmd
```

Update `View` to render projects tab:

```go
switch a.activeTab {
case sessionsTab:
	b.WriteString(a.sessions.View())
case todosTab:
	b.WriteString(a.todos.View())
case projectsTab:
	b.WriteString(a.projects.View())
}
```

Add Setup to help overlay:

```go
fmt.Sprintf("  %-12s %s", keys.Setup.Help().Key, keys.Setup.Help().Desc),
```

Add it after the Refresh line in the helpLines slice.

- [ ] **Step 3: Verify it compiles and the tab renders**

Run: `go build ./...`
Expected: no errors

Run: `go test ./...`
Expected: all existing tests pass

- [ ] **Step 4: Commit**

```bash
git add internal/tui/projects.go internal/tui/app.go
git commit -m "feat: Projects tab with table view, delete confirmation, setup integration"
```

---

### Task 3: Add Multi-Field Form for Project Creation

**Files:**
- Modify: `internal/tui/projects.go`

- [ ] **Step 1: Add form fields and constants to projectsModel**

Add to the top of projects.go (imports):

```go
import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"aimux/internal/db"
	"aimux/internal/status"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)
```

Add form field index constants:

```go
const (
	formName = iota
	formType
	formContainer
	formWorkDir
	formStatusDir
	formFieldCount
)
```

Add form fields to projectsModel:

```go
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
	formErr     string        // inline validation error
	newProject  *db.Project   // just-created project, for setup prompt
}
```

- [ ] **Step 2: Add initForm method**

```go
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
```

- [ ] **Step 3: Update the Add key handler in Update**

Replace the `// will be implemented in Task 3` comment:

```go
case key.Matches(msg, keys.Add):
	m.mode = projectAdding
	m.initForm()
	return m, textinput.Blink
```

- [ ] **Step 4: Add form input handling**

Add to the top of the `tea.KeyMsg` handler in Update, after the confirm handler:

```go
if m.mode == projectAdding {
	return m.handleForm(msg)
}
if m.mode == projectSetupPrompt {
	return m.handleSetupPrompt(msg)
}
```

Remove the old placeholder:
```go
// Remove these lines:
if m.mode == projectAdding || m.mode == projectSetupPrompt {
	return m, nil
}
```

Implement `handleForm`:

```go
func (m projectsModel) handleForm(msg tea.KeyMsg) (projectsModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = projectNormal
		m.formErr = ""
		return m, nil

	case "tab", "shift+tab":
		// Cycle focus
		if msg.String() == "tab" {
			m.focusIndex = (m.focusIndex + 1) % formFieldCount
		} else {
			m.focusIndex = (m.focusIndex - 1 + formFieldCount) % formFieldCount
		}
		// Special: Type field cycles value on Tab
		if m.focusIndex == formType {
			current := m.form[formType].Value()
			if current == "docker" {
				m.form[formType].SetValue("local")
			} else {
				m.form[formType].SetValue("docker")
			}
		}
		// Skip Container field when type is local
		if m.focusIndex == formContainer && m.form[formType].Value() == "local" {
			if msg.String() == "tab" {
				m.focusIndex = formWorkDir
			} else {
				m.focusIndex = formType
			}
		}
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

	// Update the focused field
	var cmd tea.Cmd
	m.form[m.focusIndex], cmd = m.form[m.focusIndex].Update(msg)
	return m, cmd
}
```

- [ ] **Step 5: Implement submitForm**

```go
func (m projectsModel) submitForm() (projectsModel, tea.Cmd) {
	name := strings.TrimSpace(m.form[formName].Value())
	ptype := strings.TrimSpace(m.form[formType].Value())
	container := strings.TrimSpace(m.form[formContainer].Value())
	workDir := strings.TrimSpace(m.form[formWorkDir].Value())
	statusDir := strings.TrimSpace(m.form[formStatusDir].Value())

	// Validation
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

	// For docker projects, prompt to run setup
	if created.Type == "docker" && created.ContainerID != nil {
		m.mode = projectSetupPrompt
		m.newProject = &created
		return m, nil
	}

	m.mode = projectNormal
	return m, m.loadProjects
}
```

- [ ] **Step 6: Implement handleSetupPrompt**

```go
func (m projectsModel) handleSetupPrompt(msg tea.KeyMsg) (projectsModel, tea.Cmd) {
	switch msg.String() {
	case "y", "Y":
		m.mode = projectNormal
		if m.newProject == nil || m.newProject.ContainerID == nil {
			return m, m.loadProjects
		}
		container := *m.newProject.ContainerID
		m.newProject = nil

		exe, err := os.Executable()
		if err != nil {
			return m, func() tea.Msg { return errMsg{err} }
		}
		c := exec.Command(exe, "setup", container)
		return m, tea.ExecProcess(c, func(err error) tea.Msg {
			if err != nil {
				return errMsg{fmt.Errorf("setup failed: %w", err)}
			}
			return projectsMsg(nil)
		})

	case "n", "N", "esc":
		m.mode = projectNormal
		m.newProject = nil
		return m, m.loadProjects
	}
	return m, nil
}
```

- [ ] **Step 7: Update View to render the form**

Add form rendering in `View`, after the confirming block and before the table header:

```go
// Add form
if m.mode == projectAdding {
	b.WriteString("\n  Add Project\n")
	b.WriteString("  " + strings.Repeat("─", max(1, m.width-4)) + "\n")

	labels := []string{"Name:", "Type:", "Container:", "Work Dir:", "Status Dir:"}
	for i, label := range labels {
		// Skip container field for local type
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

// Setup prompt
if m.mode == projectSetupPrompt && m.newProject != nil {
	ctr := ""
	if m.newProject.ContainerID != nil {
		ctr = *m.newProject.ContainerID
	}
	fmt.Fprintf(&b, "\n  Project %q created. Run setup for container %q? (y/n)\n", m.newProject.Name, ctr)
	return b.String()
}
```

- [ ] **Step 8: Update newProjectsModel to not call initForm (lazy init)**

The form is initialized when `a` is pressed, not on construction. No change needed — `initForm` is only called from the Add key handler. Verify `newProjectsModel` is clean:

```go
func newProjectsModel(store *db.Store) projectsModel {
	return projectsModel{store: store}
}
```

- [ ] **Step 9: Verify it compiles and works**

Run: `go build ./...`
Expected: no errors

Run: `go test ./...`
Expected: all tests pass

- [ ] **Step 10: Commit**

```bash
git add internal/tui/projects.go
git commit -m "feat: Projects tab add form with multi-field input, validation, setup prompt"
```

---

### Task 4: Final Wiring and Polish

**Files:**
- Modify: `internal/tui/app.go` (help text update)

- [ ] **Step 1: Run full build and test**

Run: `go build ./...`
Run: `go test ./...`
Expected: all pass

- [ ] **Step 2: Run the TUI and manually test**

Run: `go run main.go`

Test flow:
1. Press `Tab` twice to reach Projects tab
2. See "No projects. Press 'a' to add one."
3. Press `a` — form appears with 5 fields
4. Type project name, Tab to cycle type to "local", Tab skips container
5. Press Enter — project created, appears in table
6. Press `d` — confirmation prompt
7. Press `y` — project deleted
8. Press `q` to quit

- [ ] **Step 3: Final commit**

```bash
git add -A
git commit -m "feat: Projects tab complete — add, delete, setup integration"
```

---

## Summary

| Task | What it delivers |
|------|-----------------|
| 1 | Setup key binding, projectsTab constant, 3-tab cycling |
| 2 | projectsModel with table view, delete confirmation, setup via tea.ExecProcess |
| 3 | Multi-field add form with validation, type toggle, setup prompt |
| 4 | Final wiring, manual testing, polish |
