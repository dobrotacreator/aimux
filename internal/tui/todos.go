// internal/tui/todos.go
package tui

import (
	"fmt"
	"strings"

	"aimux/internal/db"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type todosMsg []db.Todo

type todoMode int

const (
	todoNormal todoMode = iota
	todoAdding
	todoAddingTags
	todoEditing
	todoSearching
)

type todosModel struct {
	store       *db.Store
	todos       []db.Todo
	cursor      int
	width       int
	height      int
	mode        todoMode
	input       textinput.Model
	editID      int64 // ID of todo being edited
	pendingText string
	filter      db.TodoFilter
	loading     bool
}

func newTodosModel(store *db.Store) todosModel {
	ti := textinput.New()
	ti.CharLimit = 200
	return todosModel{
		store:   store,
		input:   ti,
		loading: true,
	}
}

func (m todosModel) isInputMode() bool {
	return m.mode != todoNormal
}

func (m todosModel) loadTodos() tea.Msg {
	todos, err := m.store.ListTodos(m.filter)
	if err != nil {
		return errMsg{err}
	}
	return todosMsg(todos)
}

func (m todosModel) Update(msg tea.Msg) (todosModel, tea.Cmd) {
	switch msg := msg.(type) {
	case todosMsg:
		m.loading = false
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
		m.editID = 0 // reset
		m.pendingText = ""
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
			if value == "" {
				m.mode = todoNormal
				return m, nil
			}
			m.pendingText = value
			m.mode = todoAddingTags
			m.input.SetValue("")
			m.input.Placeholder = "Tags (comma-separated, empty to skip)"
			m.input.Focus()
			return m, textinput.Blink

		case todoAddingTags:
			m.mode = todoNormal
			var tags []string
			if value != "" {
				for _, t := range strings.Split(value, ",") {
					t = strings.TrimSpace(t)
					if t != "" {
						tags = append(tags, t)
					}
				}
			}
			if _, err := m.store.CreateTodo(db.Todo{
				Text:     m.pendingText,
				Priority: "medium",
				Tags:     tags,
			}); err != nil {
				return m, func() tea.Msg { return errMsg{err} }
			}
			m.pendingText = ""
			return m, m.loadTodos

		case todoEditing:
			m.mode = todoNormal
			m.editID = 0 // reset
			if value == "" {
				return m, nil
			}
			if m.editID > 0 {
				for _, t := range m.todos {
					if t.ID == m.editID {
						t.Text = value
						if _, err := m.store.UpdateTodo(t); err != nil {
							return m, func() tea.Msg { return errMsg{err} }
						}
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
	if _, err := m.store.CycleTodoStatus(m.todos[m.cursor].ID); err != nil {
		return m, func() tea.Msg { return errMsg{err} }
	}
	return m, m.loadTodos
}

func (m todosModel) deleteCurrent() (todosModel, tea.Cmd) {
	if m.cursor >= len(m.todos) {
		return m, nil
	}
	if err := m.store.DeleteTodo(m.todos[m.cursor].ID); err != nil {
		return m, func() tea.Msg { return errMsg{err} }
	}
	return m, m.loadTodos
}

func (m todosModel) cycleFilter() (todosModel, tea.Cmd) {
	// Cycle: all -> todo -> in_progress -> done -> all
	if len(m.filter.Statuses) == 0 {
		m.filter.Statuses = []string{"todo"}
	} else {
		switch m.filter.Statuses[0] {
		case "todo":
			m.filter.Statuses = []string{"in_progress"}
		case "in_progress":
			m.filter.Statuses = []string{"done"}
		default:
			m.filter.Statuses = nil
		}
	}
	m.cursor = 0
	return m, m.loadTodos
}

func (m todosModel) StatusHint() string {
	if m.hasActiveFilters() {
		return "↑↓ navigate | Esc clear filters | f filter | ? help"
	}
	return "↑↓ navigate | a add | e edit | d delete | f filter | / search | ? help"
}

func (m todosModel) hasActiveFilters() bool {
	return len(m.filter.Statuses) > 0 || m.filter.Search != nil
}

func (m todosModel) View() string {
	if m.loading && len(m.todos) == 0 {
		return "\n  Loading...\n"
	}

	var b strings.Builder

	// Filter indicator
	filterText := "all"
	if len(m.filter.Statuses) > 0 {
		filterText = strings.Join(m.filter.Statuses, ", ")
	}
	if m.filter.Search != nil {
		filterText += fmt.Sprintf(" | search: %q", *m.filter.Search)
	}
	fmt.Fprintf(&b, "  Filter: %s\n", helpStyle.Render(filterText))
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
	if m.mode != todoNormal {
		visible -= 2 // account for input field + blank line
	}
	if visible < 1 {
		visible = 1
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	// Calculate column widths based on terminal width
	prioW := max(6, m.width*8/100)
	statusW := max(12, m.width*14/100)
	textW := max(10, m.width*36/100)
	projW := max(8, m.width*14/100)

	for i := start; i < len(m.todos) && i < start+visible; i++ {
		t := m.todos[i]

		prio := priorityStyle(t.Priority).Render(fmt.Sprintf("%-*s", prioW, strings.ToUpper(t.Priority)))

		statusText := fmt.Sprintf("[%-*s]", statusW-2, t.Status)

		project := "—"
		if t.ProjectName != "" {
			project = t.ProjectName
		}

		tags := ""
		if len(t.Tags) > 0 {
			tags = "#" + strings.Join(t.Tags, " #")
		}

		line := fmt.Sprintf("  %s %s %-*s %-*s %s",
			prio, statusText, textW, truncate(t.Text, textW), projW, project, tags)

		if i == m.cursor {
			line = selectedRowStyle.Width(m.width).Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 3 {
		return string(runes[:n])
	}
	return string(runes[:n-3]) + "..."
}
