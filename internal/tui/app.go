// internal/tui/app.go
package tui

import (
	"strings"
	"time"

	"aimux/internal/db"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

type tab int

const (
	sessionsTab tab = iota
	todosTab
	projectsTab
)

var tabNames = []string{"Sessions", "TODO", "Projects"}

// tickMsg triggers periodic polling.
type tickMsg time.Time

// errMsg carries a store or background error to display in the status bar.
type errMsg struct{ err error }

// infoMsg carries a success/info message to display in the status bar.
type infoMsg struct{ text string }

// App is the root bubbletea model.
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
	anim      animState
}

func NewApp(store *db.Store) App {
	return App{
		store:    store,
		sessions: newSessionsModel(store),
		todos:    newTodosModel(store),
		projects: newProjectsModel(store),
		anim:     newAnimState(),
	}
}

func (a App) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		animTickCmd(),
		timerTickCmd(),
		a.sessions.loadSessions,
		a.todos.loadTodos,
		a.projects.loadProjects,
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// If the active tab is capturing text input, only allow ctrl+c
		if a.activeTab == todosTab && a.todos.isInputMode() {
			if msg.String() == "ctrl+c" {
				a.quitting = true
				return a, tea.Quit
			}
			// Delegate all other keys to the active tab
			var cmd tea.Cmd
			a.todos, cmd = a.todos.Update(msg)
			return a, cmd
		}
		if a.activeTab == projectsTab && a.projects.isInputMode() {
			if msg.String() == "ctrl+c" {
				a.quitting = true
				return a, tea.Quit
			}
			var cmd tea.Cmd
			a.projects, cmd = a.projects.Update(msg)
			return a, cmd
		}

		// Clear error on any key press
		a.lastErr = ""

		// Global keys (only when not in input mode)
		switch {
		case key.Matches(msg, keys.Quit):
			a.quitting = true
			return a, tea.Quit
		case key.Matches(msg, keys.Tab):
			a.activeTab = (a.activeTab + 1) % tab(len(tabNames))
			return a, nil
		case key.Matches(msg, keys.TabNext):
			a.activeTab = (a.activeTab + 1) % tab(len(tabNames))
			return a, nil
		case key.Matches(msg, keys.TabPrev):
			a.activeTab = (a.activeTab - 1 + tab(len(tabNames))) % tab(len(tabNames))
			return a, nil
		case key.Matches(msg, keys.Refresh):
			return a, tea.Batch(a.sessions.loadSessions, a.todos.loadTodos, a.projects.loadProjects)
		case key.Matches(msg, keys.Help):
			a.showHelp = !a.showHelp
			return a, nil
		}

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		contentHeight := max(1, msg.Height-6)
		subWidth := msg.Width - 4 // border(2) + padding(2) from content panel
		a.sessions.width = subWidth
		a.sessions.height = contentHeight
		a.todos.width = subWidth
		a.todos.height = contentHeight
		a.projects.width = subWidth
		a.projects.height = contentHeight

	case animTickMsg:
		a.anim.tickAnim()
		return a, animTickCmd()

	case timerTickMsg:
		a.anim.tickTimer()
		return a, timerTickCmd()

	case tickMsg:
		return a, tea.Batch(tickCmd(), a.sessions.loadSessions, a.todos.loadTodos, a.projects.loadProjects)

	case errMsg:
		a.lastErr = "ERROR: " + msg.err.Error()
		return a, nil

	case infoMsg:
		a.lastErr = msg.text
		return a, nil

	// Data load messages — handle globally so counts update regardless of active tab
	case sessionsWithErrMsg:
		a.sessions, _ = a.sessions.Update(msg)
		return a, nil
	case todosMsg:
		a.todos, _ = a.todos.Update(msg)
		return a, nil
	case projectsMsg:
		a.projects, _ = a.projects.Update(msg)
		return a, nil
	case containersMsg:
		a.projects, _ = a.projects.Update(msg)
		return a, nil
	}

	// Delegate to active tab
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
}

func (a App) View() string {
	if a.quitting {
		return ""
	}

	var b strings.Builder

	// Header
	b.WriteString(renderHeader(a.width, a.sessionCounts(), a.anim.uptime()))
	b.WriteString("\n\n") // blank line spacing from tabs

	// Tab bar
	b.WriteString(renderTabBar(a.width, int(a.activeTab), a.tabCounts()))
	b.WriteString("\n")

	// Content — always render active tab (help overlays on top)
	a.sessions.spinnerFrame = a.anim.spinner.frame()

	var content string
	switch a.activeTab {
	case sessionsTab:
		content = a.sessions.View()
	case todosTab:
		content = a.todos.View()
	case projectsTab:
		content = a.projects.View()
	}
	b.WriteString(wrapContentPanel(a.width, content))
	b.WriteString("\n")

	// Status bar
	var statusHint string
	switch a.activeTab {
	case sessionsTab:
		statusHint = a.sessions.StatusHint()
	case todosTab:
		statusHint = a.todos.StatusHint()
	case projectsTab:
		statusHint = a.projects.StatusHint()
	}
	if a.lastErr != "" {
		statusHint = a.lastErr
	}
	b.WriteString(renderStatusBar(a.width, statusHint, !a.showHelp))

	// Overlay help panel if active
	output := b.String()
	if a.showHelp {
		helpPanel := renderHelpPanel(a.width, a.activeTab)
		output = overlayHelpPanel(output, helpPanel, a.width)
	}
	return output
}

// sessionCounts counts sessions by state.
func (a App) sessionCounts() sessionCounts {
	var counts sessionCounts
	for _, s := range a.sessions.sessions {
		switch s.State {
		case "active", "tool_executing":
			counts.active++
		case "waiting_for_input":
			counts.waiting++
		default:
			counts.stopped++
		}
	}
	return counts
}

// tabCounts returns item counts for each tab.
func (a App) tabCounts() []int {
	return []int{
		len(a.sessions.sessions),
		len(a.todos.todos),
		len(a.projects.projects),
	}
}

// Run starts the TUI.
func Run(store *db.Store) error {
	p := tea.NewProgram(NewApp(store), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
