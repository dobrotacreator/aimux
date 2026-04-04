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
	todoAddingTags
	todoEditing
	todoEditingTags
	todoSearching
	todoFiltering
)

type filterItem struct {
	label string
	kind  string // "clear", "status", "tag"
	key   string
}

type filterBarState struct {
	items    []filterItem
	cursor   int
	statuses map[string]bool
	tags     map[string]bool
}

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
	filterBar   filterBarState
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

func (m *todosModel) initFilterBar() {
	allTags, _ := m.store.ListTags()

	items := []filterItem{{label: "x clear", kind: "clear"}}
	for _, s := range []string{"todo", "in_progress", "done"} {
		items = append(items, filterItem{label: s, kind: "status", key: s})
	}
	for _, t := range allTags {
		items = append(items, filterItem{label: t, kind: "tag", key: t})
	}

	statuses := make(map[string]bool)
	for _, s := range m.filter.Statuses {
		statuses[s] = true
	}
	tags := make(map[string]bool)
	for _, t := range m.filter.Tags {
		tags[t] = true
	}

	m.filterBar = filterBarState{
		items:    items,
		cursor:   0,
		statuses: statuses,
		tags:     tags,
	}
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
		if m.mode == todoFiltering {
			return m.handleFilterBar(msg)
		}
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
		case key.Matches(msg, keys.Priority):
			return m.cyclePriority()
		case key.Matches(msg, keys.Filter):
			m.mode = todoFiltering
			m.initFilterBar()
			return m, nil
		case key.Matches(msg, keys.Esc):
			if m.hasActiveFilters() {
				m.filter.Statuses = nil
				m.filter.Tags = nil
				m.filter.Search = nil
				m.cursor = 0
				return m, m.loadTodos
			}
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
			if value == "" {
				m.mode = todoNormal
				m.editID = 0
				return m, nil
			}
			// Save text, move to tag editing step
			m.pendingText = value
			m.mode = todoEditingTags
			// Prefill with current tags
			for _, t := range m.todos {
				if t.ID == m.editID {
					m.input.SetValue(strings.Join(t.Tags, ", "))
					break
				}
			}
			m.input.Placeholder = "Tags (comma-separated, empty to clear)"
			m.input.Focus()
			return m, textinput.Blink

		case todoEditingTags:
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
			if m.editID > 0 {
				for _, t := range m.todos {
					if t.ID == m.editID {
						t.Text = m.pendingText
						t.Tags = tags
						if _, err := m.store.UpdateTodo(t); err != nil {
							return m, func() tea.Msg { return errMsg{err} }
						}
						break
					}
				}
			}
			m.editID = 0
			m.pendingText = ""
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

func (m todosModel) handleFilterBar(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Esc):
		m.mode = todoNormal
		return m, nil

	case key.Matches(msg, keys.Enter):
		m.filter.Statuses = nil
		m.filter.Tags = nil
		for s, active := range m.filterBar.statuses {
			if active {
				m.filter.Statuses = append(m.filter.Statuses, s)
			}
		}
		for t, active := range m.filterBar.tags {
			if active {
				m.filter.Tags = append(m.filter.Tags, t)
			}
		}
		m.mode = todoNormal
		m.cursor = 0
		return m, m.loadTodos

	case key.Matches(msg, keys.TabNext):
		if m.filterBar.cursor < len(m.filterBar.items)-1 {
			m.filterBar.cursor++
		}

	case key.Matches(msg, keys.TabPrev):
		if m.filterBar.cursor > 0 {
			m.filterBar.cursor--
		}

	case key.Matches(msg, keys.Space):
		if m.filterBar.cursor < len(m.filterBar.items) {
			item := m.filterBar.items[m.filterBar.cursor]
			switch item.kind {
			case "clear":
				m.filterBar.statuses = make(map[string]bool)
				m.filterBar.tags = make(map[string]bool)
			case "status":
				m.filterBar.statuses[item.key] = !m.filterBar.statuses[item.key]
			case "tag":
				m.filterBar.tags[item.key] = !m.filterBar.tags[item.key]
			}
		}
	}
	return m, nil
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

func (m todosModel) cyclePriority() (todosModel, tea.Cmd) {
	if m.cursor >= len(m.todos) {
		return m, nil
	}
	if _, err := m.store.CycleTodoPriority(m.todos[m.cursor].ID); err != nil {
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

func (m todosModel) StatusHint() string {
	if m.mode == todoFiltering {
		return "←/→ select | Space toggle | Enter apply | Esc cancel"
	}
	if m.hasActiveFilters() {
		return "↑↓ navigate | Esc clear filters | f filter | / search | ? help"
	}
	return "↑↓ navigate | a add | e edit | d delete | p priority | f filter | / search | ? help"
}

func (m todosModel) hasActiveFilters() bool {
	return len(m.filter.Statuses) > 0 || m.filter.Search != nil || len(m.filter.Tags) > 0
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
	if len(m.filter.Tags) > 0 {
		filterText += " | tags: " + strings.Join(m.filter.Tags, ", ")
	}
	if m.filter.Search != nil {
		filterText += fmt.Sprintf(" | search: %q", *m.filter.Search)
	}
	fmt.Fprintf(&b, "  Filter: %s\n", helpStyle.Render(filterText))
	b.WriteString(strings.Repeat("─", m.width))
	b.WriteString("\n")

	if m.mode == todoFiltering {
		b.WriteString("  ")
		for i, item := range m.filterBar.items {
			active := false
			switch item.kind {
			case "status":
				active = m.filterBar.statuses[item.key]
			case "tag":
				active = m.filterBar.tags[item.key]
			}

			prefix := " "
			if active {
				prefix = "*"
			}
			if item.kind == "clear" {
				prefix = "x"
			}

			label := fmt.Sprintf("[%s %s]", prefix, item.label)

			if i == m.filterBar.cursor {
				label = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Render(label)
			}

			b.WriteString(label + " ")

			// Add "Tags:" separator before first tag item
			if item.kind == "status" && i+1 < len(m.filterBar.items) && m.filterBar.items[i+1].kind == "tag" {
				b.WriteString(" Tags: ")
			}
		}
		b.WriteString("\n")
		b.WriteString(helpStyle.Render("  ←/→ select | Space toggle | Enter apply | Esc cancel"))
		b.WriteString("\n\n")
	}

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
