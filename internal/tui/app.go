// internal/tui/app.go
package tui

import (
	"strings"
	"time"

	"aimux/internal/db"
	"aimux/internal/monitor"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tab int

const (
	sessionsTab tab = iota
	todosTab
)

var tabNames = []string{"Sessions", "TODO"}

// tickMsg triggers periodic polling.
type tickMsg time.Time

// sessionsMsg carries updated session data.
type sessionsMsg []monitor.SessionStatus

// App is the root bubbletea model.
type App struct {
	store     *db.Store
	activeTab tab
	sessions  sessionsModel
	todos     todosModel
	width     int
	height    int
	quitting  bool
}

func NewApp(store *db.Store) App {
	return App{
		store:    store,
		sessions: newSessionsModel(store),
		todos:    newTodosModel(store),
	}
}

func (a App) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		a.sessions.loadSessions,
		a.todos.loadTodos,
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
		// Global keys
		switch {
		case key.Matches(msg, keys.Quit):
			a.quitting = true
			return a, tea.Quit
		case key.Matches(msg, keys.Tab):
			if a.activeTab == sessionsTab {
				a.activeTab = todosTab
			} else {
				a.activeTab = sessionsTab
			}
			return a, nil
		case key.Matches(msg, keys.Refresh):
			return a, tea.Batch(a.sessions.loadSessions, a.todos.loadTodos)
		}

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.sessions.width = msg.Width
		a.sessions.height = msg.Height - 4 // account for tab bar + status bar
		a.todos.width = msg.Width
		a.todos.height = msg.Height - 4
		return a, nil

	case tickMsg:
		return a, tea.Batch(tickCmd(), a.sessions.loadSessions)
	}

	// Delegate to active tab
	var cmd tea.Cmd
	switch a.activeTab {
	case sessionsTab:
		a.sessions, cmd = a.sessions.Update(msg)
	case todosTab:
		a.todos, cmd = a.todos.Update(msg)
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
			tabs = append(tabs, activeTabStyle.Render(name))
		} else {
			tabs = append(tabs, inactiveTabStyle.Render(name))
		}
	}
	tabBar := tabBarStyle.Width(a.width).Render(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))
	b.WriteString(tabBar)
	b.WriteString("\n")

	// Active tab content
	switch a.activeTab {
	case sessionsTab:
		b.WriteString(a.sessions.View())
	case todosTab:
		b.WriteString(a.todos.View())
	}

	// Status bar
	help := helpStyle.Render("tab switch | ↑↓ navigate | enter select | a add | q quit | ? help")
	statusBar := statusBarStyle.Width(a.width).Render(help)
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
