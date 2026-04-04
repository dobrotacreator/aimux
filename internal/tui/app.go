// internal/tui/app.go
package tui

import (
	"fmt"
	"strings"
	"time"

	"aimux/internal/db"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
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
}

func NewApp(store *db.Store) App {
	return App{
		store:    store,
		sessions: newSessionsModel(store),
		todos:    newTodosModel(store),
		projects: newProjectsModel(store),
	}
}

func (a App) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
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
		contentHeight := max(1, msg.Height-4)
		a.sessions.width = msg.Width
		a.sessions.height = contentHeight
		a.todos.width = msg.Width
		a.todos.height = contentHeight
		a.projects.width = msg.Width
		a.projects.height = contentHeight

	case tickMsg:
		return a, tea.Batch(tickCmd(), a.sessions.loadSessions, a.todos.loadTodos, a.projects.loadProjects)

	case errMsg:
		a.lastErr = "ERROR: " + msg.err.Error()
		return a, nil

	case infoMsg:
		a.lastErr = msg.text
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

	// Tab bar
	var tabs []string
	for i, name := range tabNames {
		if tab(i) == a.activeTab {
			tabs = append(tabs, lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).Padding(0, 2).Render(name))
		} else {
			tabs = append(tabs, lipgloss.NewStyle().Foreground(colorTextMuted).Padding(0, 2).Render(name))
		}
	}
	tabBar := lipgloss.NewStyle().BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(colorBorder).Width(a.width).Render(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))
	b.WriteString(tabBar)
	b.WriteString("\n")

	// Active tab content
	if a.showHelp {
		helpLines := []string{
			"  Keyboard shortcuts:",
			fmt.Sprintf("  %-12s %s", keys.Up.Help().Key, keys.Up.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Down.Help().Key, keys.Down.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Tab.Help().Key, keys.Tab.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Enter.Help().Key, keys.Enter.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Add.Help().Key, keys.Add.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Edit.Help().Key, keys.Edit.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Delete.Help().Key, keys.Delete.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Filter.Help().Key, keys.Filter.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Search.Help().Key, keys.Search.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Refresh.Help().Key, keys.Refresh.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Setup.Help().Key, keys.Setup.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.NewSession.Help().Key, keys.NewSession.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Priority.Help().Key, keys.Priority.Help().Desc),
			fmt.Sprintf("  %-12s %s", keys.Help.Help().Key, "toggle help"),
			fmt.Sprintf("  %-12s %s", keys.Quit.Help().Key, keys.Quit.Help().Desc),
		}
		b.WriteString(strings.Join(helpLines, "\n"))
	} else {
		switch a.activeTab {
		case sessionsTab:
			b.WriteString(a.sessions.View())
		case todosTab:
			b.WriteString(a.todos.View())
		case projectsTab:
			b.WriteString(a.projects.View())
		}
	}

	// Status bar
	var statusText string
	switch a.activeTab {
	case sessionsTab:
		statusText = a.sessions.StatusHint()
	case todosTab:
		statusText = a.todos.StatusHint()
	case projectsTab:
		statusText = a.projects.StatusHint()
	}
	if a.lastErr != "" {
		statusText = a.lastErr
	}
	statusBar := lipgloss.NewStyle().Background(colorBgRaised).Foreground(colorTextSecondary).Padding(0, 1).Width(a.width).Render(textMutedStyle.Render(statusText))
	b.WriteString("\n")
	b.WriteString(statusBar)

	return b.String()
}

// Run starts the TUI.
func Run(store *db.Store) error {
	p := tea.NewProgram(NewApp(store), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
