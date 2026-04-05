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

type filterLevel int

const (
	filterLevelCategory filterLevel = iota
	filterLevelValues
)

type filterCategory int

const (
	filterCatStatus filterCategory = iota
	filterCatPriority
	filterCatTags
	filterCatClear
)

type filterBarState struct {
	level      filterLevel
	category   filterCategory
	cursor     int
	categories []filterCategory
	values     []string
	statuses   map[string]bool
	priorities map[string]bool
	tags       map[string]bool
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
	statuses := make(map[string]bool)
	for _, s := range m.filter.Statuses {
		statuses[s] = true
	}
	priorities := make(map[string]bool)
	if m.filter.Priority != nil {
		priorities[*m.filter.Priority] = true
	}
	tags := make(map[string]bool)
	for _, t := range m.filter.Tags {
		tags[t] = true
	}
	m.filterBar = filterBarState{
		level:      filterLevelCategory,
		cursor:     0,
		categories: []filterCategory{filterCatStatus, filterCatPriority, filterCatTags, filterCatClear},
		statuses:   statuses,
		priorities: priorities,
		tags:       tags,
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
				m.filter.Priority = nil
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
	if m.filterBar.level == filterLevelCategory {
		return m.handleFilterCategory(msg)
	}
	return m.handleFilterValues(msg)
}

func (m todosModel) handleFilterCategory(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Esc):
		m.mode = todoNormal
		return m, nil

	case key.Matches(msg, keys.Up):
		if m.filterBar.cursor > 0 {
			m.filterBar.cursor--
		}

	case key.Matches(msg, keys.Down):
		if m.filterBar.cursor < len(m.filterBar.categories)-1 {
			m.filterBar.cursor++
		}

	case key.Matches(msg, keys.Enter):
		cat := m.filterBar.categories[m.filterBar.cursor]
		if cat == filterCatClear {
			m.filterBar.statuses = make(map[string]bool)
			m.filterBar.priorities = make(map[string]bool)
			m.filterBar.tags = make(map[string]bool)
			m.filter.Statuses = nil
			m.filter.Priority = nil
			m.filter.Tags = nil
			m.mode = todoNormal
			m.cursor = 0
			return m, m.loadTodos
		}
		m.filterBar.level = filterLevelValues
		m.filterBar.category = cat
		switch cat {
		case filterCatStatus:
			m.filterBar.values = []string{"todo", "in_progress", "done"}
		case filterCatPriority:
			m.filterBar.values = []string{"high", "medium", "low"}
		case filterCatTags:
			allTags, _ := m.store.ListTags()
			m.filterBar.values = allTags
		}
		m.filterBar.cursor = 0
	}
	return m, nil
}

func (m todosModel) handleFilterValues(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Esc):
		// Go back to category level, restore cursor to current category index
		m.filterBar.level = filterLevelCategory
		for i, c := range m.filterBar.categories {
			if c == m.filterBar.category {
				m.filterBar.cursor = i
				break
			}
		}
		return m, nil

	case key.Matches(msg, keys.Up):
		if m.filterBar.cursor > 0 {
			m.filterBar.cursor--
		}

	case key.Matches(msg, keys.Down):
		if m.filterBar.cursor < len(m.filterBar.values)-1 {
			m.filterBar.cursor++
		}

	case key.Matches(msg, keys.Space):
		if m.filterBar.cursor < len(m.filterBar.values) {
			val := m.filterBar.values[m.filterBar.cursor]
			switch m.filterBar.category {
			case filterCatStatus:
				m.filterBar.statuses[val] = !m.filterBar.statuses[val]
			case filterCatPriority:
				m.filterBar.priorities[val] = !m.filterBar.priorities[val]
			case filterCatTags:
				m.filterBar.tags[val] = !m.filterBar.tags[val]
			}
		}

	case key.Matches(msg, keys.Enter):
		// Apply filters from filterBar maps to m.filter
		m.filter.Statuses = nil
		for s, active := range m.filterBar.statuses {
			if active {
				m.filter.Statuses = append(m.filter.Statuses, s)
			}
		}
		m.filter.Priority = nil
		for p, active := range m.filterBar.priorities {
			if active {
				m.filter.Priority = &p
				break // DB only supports single priority
			}
		}
		m.filter.Tags = nil
		for t, active := range m.filterBar.tags {
			if active {
				m.filter.Tags = append(m.filter.Tags, t)
			}
		}
		m.mode = todoNormal
		m.cursor = 0
		return m, m.loadTodos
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
		if m.filterBar.level == filterLevelCategory {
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
	return len(m.filter.Statuses) > 0 || m.filter.Priority != nil || m.filter.Search != nil || len(m.filter.Tags) > 0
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
		if m.filter.Priority != nil {
			parts = append(parts, warningStyle.Render(*m.filter.Priority))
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

	// --- Cascading filter bar ---
	if m.mode == todoFiltering {
		b.WriteString(m.viewFilterBar())
		b.WriteString("\n")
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

	// --- Responsive column visibility ---
	showProject := m.width >= 100
	showTags := m.width >= 120

	// --- Column widths ---
	prioW := min(6, max(4, m.width*6/100))
	statusW := min(15, max(12, m.width*14/100))
	textW := max(10, m.width*36/100)
	projW := 0
	if showProject {
		projW = min(18, max(8, m.width*14/100))
	}

	// Redistribute hidden column widths to TEXT
	if !showProject && !showTags {
		// Only PRI | STATUS | TEXT — give all extra to TEXT
		textW = m.width - prioW - statusW - 5 // 5 for padding/gaps
		if textW < 10 {
			textW = 10
		}
	} else if !showTags {
		// PRI | STATUS | TEXT | PROJECT — give tag space to TEXT
		textW = m.width - prioW - statusW - projW - 6
		if textW < 10 {
			textW = 10
		}
	}

	// --- Column headers ---
	var header string
	switch {
	case !showProject:
		header = fmt.Sprintf("  %-*s %-*s %s",
			prioW, "PRI", statusW, "STATUS", "TEXT")
	case !showTags:
		header = fmt.Sprintf("  %-*s %-*s %-*s %s",
			prioW, "PRI", statusW, "STATUS", textW, "TEXT", "PROJECT")
	default:
		header = fmt.Sprintf("  %-*s %-*s %-*s %-*s %s",
			prioW, "PRI", statusW, "STATUS", textW, "TEXT", projW, "PROJECT", "TAGS")
	}
	b.WriteString(headerStyle.Width(m.width).Render(header))
	b.WriteString("\n\n")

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
		statusCell := padRight(styledStatus, statusW)

		// Text
		selected := i == m.cursor && !inInput
		textCell := truncate(t.Text, textW)
		if selected {
			textCell = textPrimaryStyle.Bold(true).Render(textCell)
		}

		var line string
		switch {
		case !showProject:
			line = fmt.Sprintf("  %s %s %s",
				prio, statusCell, padRight(textCell, textW))
		case !showTags:
			project := "\u2014"
			if t.ProjectName != "" {
				project = truncate(t.ProjectName, projW)
			}
			if selected {
				project = textPrimaryStyle.Bold(true).Render(project)
			}
			line = fmt.Sprintf("  %s %s %s %s",
				prio, statusCell, padRight(textCell, textW), padRight(project, projW))
		default:
			project := "\u2014"
			if t.ProjectName != "" {
				project = truncate(t.ProjectName, projW)
			}
			if selected {
				project = textPrimaryStyle.Bold(true).Render(project)
			}
			tags := ""
			if len(t.Tags) > 0 {
				tagParts := make([]string, len(t.Tags))
				for j, tg := range t.Tags {
					tagParts[j] = "#" + tg
				}
				tags = accentStyle.Render(strings.Join(tagParts, " "))
			}
			line = fmt.Sprintf("  %s %s %s %s %s",
				prio, statusCell, padRight(textCell, textW), padRight(project, projW), tags)
		}

		if i == m.cursor && !inInput {
			line = selectedRowStyle.Width(m.width - 1).Render(line)
		} else if inInput {
			line = textDimStyle.Width(m.width).Render(line)
		} else {
			line = padRight(line, m.width)
		}

		if i > start {
			b.WriteString("\n")
		}
		b.WriteString(line)
	}

	return b.String()
}

// filterCategoryName returns the display name for a filter category.
func filterCategoryName(c filterCategory) string {
	switch c {
	case filterCatStatus:
		return "Status"
	case filterCatPriority:
		return "Priority"
	case filterCatTags:
		return "Tags"
	case filterCatClear:
		return "Clear all filters"
	default:
		return ""
	}
}

// filterCategoryPreview returns a short preview of active values for a category.
func (m todosModel) filterCategoryPreview(c filterCategory) string {
	switch c {
	case filterCatStatus:
		var active []string
		for _, s := range []string{"todo", "in_progress", "done"} {
			if m.filterBar.statuses[s] {
				active = append(active, s)
			}
		}
		if len(active) == 0 {
			return "all"
		}
		return strings.Join(active, ", ")
	case filterCatPriority:
		var active []string
		for _, p := range []string{"high", "medium", "low"} {
			if m.filterBar.priorities[p] {
				active = append(active, p)
			}
		}
		if len(active) == 0 {
			return "all"
		}
		return strings.Join(active, ", ")
	case filterCatTags:
		count := 0
		for _, active := range m.filterBar.tags {
			if active {
				count++
			}
		}
		if count == 0 {
			return "all"
		}
		return fmt.Sprintf("%d selected", count)
	default:
		return ""
	}
}

// viewFilterBar renders the cascading filter card.
func (m todosModel) viewFilterBar() string {
	cardW := min(m.width-4, 50)
	if cardW < 30 {
		cardW = 30
	}

	var content strings.Builder

	if m.filterBar.level == filterLevelCategory {
		content.WriteString(textDimStyle.Render("FILTER BY"))
		content.WriteString("\n")

		for i, cat := range m.filterBar.categories {
			name := filterCategoryName(cat)
			preview := m.filterCategoryPreview(cat)

			var line string
			if cat == filterCatClear {
				line = "  \u2715 " + errorStyle.Render(name)
			} else {
				nameW := 12
				label := fmt.Sprintf("%-*s", nameW, name)
				line = "  " + label + textDimStyle.Render(truncate(preview, cardW-nameW-6))
			}

			if i == m.filterBar.cursor {
				// Replace leading spaces with pointer
				line = selectedRowStyle.Width(cardW - 4).Render("\u25b8" + line[1:])
			}

			content.WriteString(line)
			if i < len(m.filterBar.categories)-1 {
				content.WriteString("\n")
			}
		}
	} else {
		// Values level — breadcrumb header
		catName := filterCategoryName(m.filterBar.category)
		var catStyle lipgloss.Style
		if m.filterBar.category == filterCatTags {
			catStyle = accentStyle
		} else {
			catStyle = primaryStyle
		}
		content.WriteString(textDimStyle.Render("FILTER BY") + textDimStyle.Render(" \u203a ") + catStyle.Render(catName))
		content.WriteString("\n")

		toggleMap := m.filterBar.statuses
		switch m.filterBar.category {
		case filterCatPriority:
			toggleMap = m.filterBar.priorities
		case filterCatTags:
			toggleMap = m.filterBar.tags
		}

		for i, val := range m.filterBar.values {
			active := toggleMap[val]

			var icon, label string
			if active {
				icon = catStyle.Render("\u25cf")
				label = textSecondaryStyle.Render(val)
			} else {
				icon = textDimStyle.Render("\u25cb")
				label = textMutedStyle.Render(val)
			}

			line := fmt.Sprintf("  %s %s", icon, label)
			if i == m.filterBar.cursor {
				line = selectedRowStyle.Width(cardW - 4).Render(line)
			}

			content.WriteString(line)
			if i < len(m.filterBar.values)-1 {
				content.WriteString("\n")
			}
		}

		// Result count line
		var activeVals []string
		for _, v := range m.filterBar.values {
			if toggleMap[v] {
				activeVals = append(activeVals, v)
			}
		}
		if len(activeVals) > 0 {
			content.WriteString("\n\n")
			summary := textDimStyle.Render("Filter: ") +
				textMutedStyle.Render(strings.Join(activeVals, ", ")) +
				textDimStyle.Render(fmt.Sprintf(" · %d results", len(m.todos)))
			content.WriteString(summary)
		}
	}

	card := lipgloss.NewStyle().
		Background(colorBgDetail).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(colorBorder).
		Padding(1, 2).
		Width(cardW).
		Render(content.String())

	return lipgloss.NewStyle().Width(m.width).Align(lipgloss.Center).Render(card)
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
		content.WriteString(textDimStyle.Render("  Text  ") + textMutedStyle.Render(savedText))
		content.WriteString("\n")
		content.WriteString(primaryStyle.Render("▸ Tags  ") + m.input.View())
	} else {
		// Step 1: text active, tags dimmed
		content.WriteString(primaryStyle.Render("▸ Text  ") + m.input.View())
		content.WriteString("\n")
		content.WriteString(textDimStyle.Render("  Tags  ") + textDimStyle.Render("(next step)"))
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
