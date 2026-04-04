// internal/tui/todos.go
package tui

import (
	"fmt"
	"strings"

	"aimux/internal/db"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type todosMsg []db.Todo

type todoMode int

const (
	todoNormal todoMode = iota
	todoAdding
	todoEditing
	todoSearching
)

type todosModel struct {
	store    *db.Store
	todos    []db.Todo
	cursor   int
	width    int
	height   int
	mode     todoMode
	input    textinput.Model
	editID   int64 // ID of todo being edited
	filter   db.TodoFilter
}

func newTodosModel(store *db.Store) todosModel {
	ti := textinput.New()
	ti.CharLimit = 200
	return todosModel{
		store: store,
		input: ti,
	}
}

func (m todosModel) loadTodos() tea.Msg {
	todos, _ := m.store.ListTodos(m.filter)
	return todosMsg(todos)
}

func (m todosModel) Update(msg tea.Msg) (todosModel, tea.Cmd) {
	switch msg := msg.(type) {
	case todosMsg:
		m.todos = []db.Todo(msg)
		if m.cursor >= len(m.todos) {
			m.cursor = max(0, len(m.todos)-1)
		}
		return m, nil

	case tea.KeyMsg:
		// If in input mode, handle text input
		if m.mode != todoNormal {
			return m.handleInputMode(msg)
		}

		switch {
		case key.Matches(msg, keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}
		case key.Matches(msg, keys.Down):
			if m.cursor < len(m.todos)-1 {
				m.cursor++
			}
		case key.Matches(msg, keys.Enter):
			return m.toggleStatus()
		case key.Matches(msg, keys.Add):
			m.mode = todoAdding
			m.input.SetValue("")
			m.input.Placeholder = "New TODO text (enter to save, esc to cancel)"
			m.input.Focus()
			return m, textinput.Blink
		case key.Matches(msg, keys.Edit):
			if m.cursor < len(m.todos) {
				m.mode = todoEditing
				m.editID = m.todos[m.cursor].ID
				m.input.SetValue(m.todos[m.cursor].Text)
				m.input.Focus()
				return m, textinput.Blink
			}
		case key.Matches(msg, keys.Delete):
			return m.deleteCurrent()
		case key.Matches(msg, keys.Search):
			m.mode = todoSearching
			m.input.SetValue("")
			m.input.Placeholder = "Search..."
			m.input.Focus()
			return m, textinput.Blink
		case key.Matches(msg, keys.Filter):
			return m.cycleFilter()
		}
	}
	return m, nil
}

func (m todosModel) handleInputMode(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		wasSearching := m.mode == todoSearching
		m.mode = todoNormal
		m.input.Blur()
		if wasSearching {
			m.filter.Search = nil
			return m, m.loadTodos
		}
		return m, nil
	case "enter":
		value := strings.TrimSpace(m.input.Value())
		m.input.Blur()

		switch m.mode {
		case todoAdding:
			m.mode = todoNormal
			if value == "" {
				return m, nil
			}
			m.store.CreateTodo(db.Todo{Text: value, Priority: "medium"})
			return m, m.loadTodos

		case todoEditing:
			m.mode = todoNormal
			if value == "" {
				return m, nil
			}
			if m.editID > 0 {
				for _, t := range m.todos {
					if t.ID == m.editID {
						t.Text = value
						m.store.UpdateTodo(t)
						break
					}
				}
			}
			return m, m.loadTodos

		case todoSearching:
			m.mode = todoNormal
			if value == "" {
				m.filter.Search = nil
			} else {
				m.filter.Search = &value
			}
			m.cursor = 0
			return m, m.loadTodos
		}
	}

	// Update text input
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m todosModel) toggleStatus() (todosModel, tea.Cmd) {
	if m.cursor >= len(m.todos) {
		return m, nil
	}
	m.store.CycleTodoStatus(m.todos[m.cursor].ID)
	return m, m.loadTodos
}

func (m todosModel) deleteCurrent() (todosModel, tea.Cmd) {
	if m.cursor >= len(m.todos) {
		return m, nil
	}
	m.store.DeleteTodo(m.todos[m.cursor].ID)
	return m, m.loadTodos
}

func (m todosModel) cycleFilter() (todosModel, tea.Cmd) {
	// Cycle: all -> todo -> in_progress -> done -> all
	if m.filter.Status == nil {
		s := "todo"
		m.filter.Status = &s
	} else {
		switch *m.filter.Status {
		case "todo":
			s := "in_progress"
			m.filter.Status = &s
		case "in_progress":
			s := "done"
			m.filter.Status = &s
		default:
			m.filter.Status = nil
		}
	}
	m.cursor = 0
	return m, m.loadTodos
}

func (m todosModel) View() string {
	var b strings.Builder

	// Filter indicator
	filterText := "all"
	if m.filter.Status != nil {
		filterText = *m.filter.Status
	}
	if m.filter.Search != nil {
		filterText += fmt.Sprintf(" | search: %q", *m.filter.Search)
	}
	b.WriteString(fmt.Sprintf("  Filter: %s\n", helpStyle.Render(filterText)))
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")

	if m.mode != todoNormal {
		b.WriteString("  " + m.input.View() + "\n\n")
	}

	if len(m.todos) == 0 {
		b.WriteString("\n  No TODOs. Press 'a' to add one.\n")
		return b.String()
	}

	visible := m.height - 6
	if visible < 1 {
		visible = 10
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.todos) && i < start+visible; i++ {
		t := m.todos[i]

		prio := priorityStyle(t.Priority).Render(fmt.Sprintf("%-6s", strings.ToUpper(t.Priority)))

		statusText := fmt.Sprintf("[%-10s]", t.Status)

		project := "—"
		if t.ProjectName != "" {
			project = t.ProjectName
		}

		tags := ""
		if len(t.Tags) > 0 {
			tags = "#" + strings.Join(t.Tags, " #")
		}

		line := fmt.Sprintf("  %s %s %-30s %-12s %s",
			prio, statusText, truncate(t.Text, 30), project, tags)

		if i == m.cursor {
			line = lipgloss.NewStyle().Background(lipgloss.Color("237")).Width(m.width).Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
