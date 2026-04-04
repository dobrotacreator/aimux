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

// errMsg carries a store or background error to display in the status bar.
type errMsg struct{ err error }

// App is the root bubbletea model.
type App struct {
	store     *db.Store
	activeTab tab
	sessions  sessionsModel
	todos     todosModel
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

		// Clear error on any key press
		a.lastErr = ""

		// Global keys (only when not in input mode)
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
		return a, nil

	case tickMsg:
		return a, tea.Batch(tickCmd(), a.sessions.loadSessions, a.todos.loadTodos)

	case errMsg:
		a.lastErr = msg.err.Error()
		return a, nil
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
	if a.showHelp {
		help := `  Keyboard shortcuts:
  ↑/k, ↓/j   Navigate
  Tab         Switch tab
  Enter       Attach to session / Toggle TODO status
  a           Add TODO
  e           Edit TODO
  d           Delete TODO
  f           Cycle filter
  /           Search
  r           Refresh
  ?           Toggle help
  q, Ctrl+C   Quit`
		b.WriteString(help)
	} else {
		switch a.activeTab {
		case sessionsTab:
			b.WriteString(a.sessions.View())
		case todosTab:
			b.WriteString(a.todos.View())
		}
	}

	// Status bar
	statusText := "tab switch | ↑↓ navigate | enter select | a add | q quit | ? help"
	if a.lastErr != "" {
		statusText = "ERROR: " + a.lastErr
	}
	statusBar := statusBarStyle.Width(a.width).Render(helpStyle.Render(statusText))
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
