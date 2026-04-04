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
	switch m.mode {
	case todoFiltering:
		// Level detection: cursor==0 means top-level "x clear" item — that's level 1.
		// Once user navigates to status/tag items, they're in level 2 with toggle.
		if m.filterBar.cursor == 0 {
			return "↑↓ select · ⏎ open · esc cancel"
		}
		return "↑↓ select · space toggle · ⏎ apply · esc back"
	case todoAdding:
		return "⏎ next step · esc cancel                                                step 1/2"
	case todoAddingTags:
		return "⏎ save · esc cancel                                                     step 2/2"
	case todoEditing:
		return "⏎ next step · esc cancel                                                step 1/2"
	case todoEditingTags:
		return "⏎ save · esc cancel                                                     step 2/2"
	case todoSearching:
		return "⏎ search · esc cancel"
	default:
		if m.hasActiveFilters() {
			return "↑↓ navigate · esc clear filters · f filter · / search"
		}
		return "↑↓ navigate · a add · e edit · d delete · p priority · f filter · / search"
	}
}

func (m todosModel) hasActiveFilters() bool {
	return len(m.filter.Statuses) > 0 || m.filter.Search != nil || len(m.filter.Tags) > 0
}

func (m todosModel) View() string {
	if m.loading && len(m.todos) == 0 {
		return textMutedStyle.Render("\n  Loading...\n")
	}

	var b strings.Builder

	// --- Filter indicator ---
	filterLabel := textMutedStyle.Render("Filter: ")
	if !m.hasActiveFilters() {
		filterLabel += textMutedStyle.Render("all")
	} else {
		var parts []string
		if len(m.filter.Statuses) > 0 {
			var styled []string
			for _, s := range m.filter.Statuses {
				styled = append(styled, primaryStyle.Render(s))
			}
			parts = append(parts, strings.Join(styled, textMutedStyle.Render(", ")))
		}
		if m.filter.Search != nil {
			parts = append(parts, textMutedStyle.Render(fmt.Sprintf("search: %q", *m.filter.Search)))
		}
		filterLabel += strings.Join(parts, textMutedStyle.Render(" "))
		if len(m.filter.Tags) > 0 {
			tagParts := make([]string, len(m.filter.Tags))
			for i, t := range m.filter.Tags {
				tagParts[i] = accentStyle.Render("#" + t)
			}
			filterLabel += textMutedStyle.Render(" · ") + strings.Join(tagParts, " ")
		}
	}

	countLabel := textDimStyle.Render(fmt.Sprintf("%d items", len(m.todos)))
	filterW := lipgloss.Width(filterLabel)
	countW := lipgloss.Width(countLabel)
	gap := m.width - filterW - countW - 4 // padding
	if gap < 1 {
		gap = 1
	}
	b.WriteString("  " + filterLabel + strings.Repeat(" ", gap) + countLabel)
	b.WriteString("\n")

	// --- Filter bar (kept as-is for Task 8) ---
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
				label = primaryStyle.Bold(true).Render(label)
			}

			b.WriteString(label + " ")

			// Add "Tags:" separator before first tag item
			if item.kind == "status" && i+1 < len(m.filterBar.items) && m.filterBar.items[i+1].kind == "tag" {
				b.WriteString(" Tags: ")
			}
		}
		b.WriteString("\n")
		b.WriteString(textMutedStyle.Render("  ←/→ select | Space toggle | Enter apply | Esc cancel"))
		b.WriteString("\n\n")
	}

	// --- Input card ---
	inInput := m.mode != todoNormal && m.mode != todoFiltering
	if inInput {
		b.WriteString(m.viewInputCard())
		b.WriteString("\n")
	}

	// --- Empty state ---
	if len(m.todos) == 0 {
		icon := textDimStyle.Render("○")
		title := textPrimaryStyle.Render("No TODOs")
		hint := textMutedStyle.Render("Press " + primaryStyle.Render("a") + textMutedStyle.Render(" to add one"))

		content := fmt.Sprintf("\n\n%s\n\n%s\n\n%s\n", icon, title, hint)
		b.WriteString(lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(content))
		return b.String()
	}

	// --- Column headers ---
	prioW := max(4, m.width*6/100)
	statusW := max(12, m.width*14/100)
	textW := max(10, m.width*36/100)
	projW := max(8, m.width*14/100)

	header := fmt.Sprintf("  %-*s %-*s %-*s %-*s %s",
		prioW, "PRI", statusW, "STATUS", textW, "TEXT", projW, "PROJECT", "TAGS")
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	// --- Rows ---
	visible := m.height - 4 // filter line + header + safety margin
	if inInput {
		visible -= 6 // input card takes space
	}
	if m.mode == todoFiltering {
		visible -= 4
	}
	if visible < 1 {
		visible = 1
	}

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.todos) && i < start+visible; i++ {
		t := m.todos[i]

		// Priority: icon colored by priority
		prio := priorityStyle(t.Priority).Render(fmt.Sprintf("%-*s", prioW, priorityIcon(t.Priority)))

		// Status: colored bracket label
		statusLabel := fmt.Sprintf("[%s]", t.Status)
		var styledStatus string
		switch t.Status {
		case "todo":
			styledStatus = textMutedStyle.Render(statusLabel)
		case "in_progress":
			styledStatus = infoStyle.Render(statusLabel)
		case "done":
			styledStatus = successStyle.Render(statusLabel)
		default:
			styledStatus = textDimStyle.Render(statusLabel)
		}
		statusCell := fmt.Sprintf("%-*s", statusW, styledStatus)

		// Text
		textCell := truncate(t.Text, textW)

		// Project
		project := "—"
		if t.ProjectName != "" {
			project = truncate(t.ProjectName, projW)
		}

		// Tags in accent
		tags := ""
		if len(t.Tags) > 0 {
			tagParts := make([]string, len(t.Tags))
			for j, tg := range t.Tags {
				tagParts[j] = "#" + tg
			}
			tags = accentStyle.Render(strings.Join(tagParts, " "))
		}

		line := fmt.Sprintf("  %s %s %-*s %-*s %s",
			prio, statusCell, textW, textCell, projW, project, tags)

		if i == m.cursor && !inInput {
			line = selectedRowStyle.Width(m.width).Render(line)
		} else if inInput {
			line = textDimStyle.Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}

// viewInputCard renders a styled card for add/edit/search input.
func (m todosModel) viewInputCard() string {
	cardW := min(m.width-4, 70)
	if cardW < 30 {
		cardW = 30
	}

	var title string
	switch m.mode {
	case todoAdding:
		title = "NEW TODO"
	case todoAddingTags:
		title = "NEW TODO"
	case todoEditing:
		title = "EDIT TODO"
	case todoEditingTags:
		title = "EDIT TODO"
	case todoSearching:
		title = "SEARCH"
	default:
		title = "INPUT"
	}

	titleRendered := primaryStyle.Bold(true).Render(title)

	var content strings.Builder
	content.WriteString(titleRendered)
	content.WriteString("\n\n")

	isTagStep := m.mode == todoAddingTags || m.mode == todoEditingTags

	if m.mode == todoSearching {
		// Search: single field
		content.WriteString(primaryStyle.Render("▸ ") + m.input.View())
	} else if isTagStep {
		// Step 2: text saved, tags active
		savedText := m.pendingText
		if len(savedText) > cardW-10 {
			savedText = truncate(savedText, cardW-10)
		}
		content.WriteString(textDimStyle.Render("  Text: ") + textMutedStyle.Render(savedText))
		content.WriteString("\n")
		content.WriteString(primaryStyle.Render("▸ Tags: ") + m.input.View())
	} else {
		// Step 1: text active, tags dimmed
		content.WriteString(primaryStyle.Render("▸ Text: ") + m.input.View())
		content.WriteString("\n")
		content.WriteString(textDimStyle.Render("  Tags: ") + textDimStyle.Render("(next step)"))
	}

	card := lipgloss.NewStyle().
		Background(colorBgDetail).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2).
		Width(cardW).
		Render(content.String())

	// Center the card
	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(card)
}
