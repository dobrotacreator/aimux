// internal/tui/sessions.go
package tui

import (
	"fmt"

	"aimux/internal/db"
	"aimux/internal/monitor"

	tea "github.com/charmbracelet/bubbletea"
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
	return sessionsMsg(monitor.PollAll(projects))
}

func (m sessionsModel) Update(msg tea.Msg) (sessionsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case sessionsMsg:
		m.sessions = []monitor.SessionStatus(msg)
	}
	return m, nil
}

func (m sessionsModel) View() string {
	if len(m.sessions) == 0 {
		return fmt.Sprintf("\n  No sessions found. Register projects with 'aimux project add'.\n")
	}
	return fmt.Sprintf("\n  %d sessions (full view coming soon)\n", len(m.sessions))
}
