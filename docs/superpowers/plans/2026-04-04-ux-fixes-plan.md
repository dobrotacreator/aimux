# TUI UX Fixes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fix 8 UX issues: resize rendering, tab navigation, loading states, selection visibility, context-sensitive hints, tag input, filter bar with multi-select, and Cyrillic keyboard support.

**Architecture:** All changes in `internal/tui/` and `internal/db/todos.go`. Keys and styles provide foundation. App-level fixes for resize/navigation. Filter bar is the largest addition — new filter mode in todosModel with multi-select status/tag toggles. DB layer extended with `ListTags()` and multi-status filter.

**Tech Stack:** bubbletea, bubbles/textinput, lipgloss (all already in go.mod)

**Spec:** `docs/superpowers/specs/2026-04-04-ux-fixes-design.md`

---

## File Structure

```
internal/tui/
├── keys.go       # MODIFY: add TabPrev/TabNext, Cyrillic keys, Esc binding
├── styles.go     # MODIFY: add selectedRowStyle
├── app.go        # MODIFY: resize fix, tab nav, context status bar
├── sessions.go   # MODIFY: loading state, selectedRowStyle
├── todos.go      # MODIFY: loading, selectedRowStyle, tag input, filter bar, quick clear
├── projects.go   # MODIFY: loading state, selectedRowStyle

internal/db/
├── todos.go      # MODIFY: ListTags(), TodoFilter Statuses/Tags, query builder
└── todos_test.go # MODIFY: tests for ListTags, multi-status, tag filter
```

---

### Task 1: Keys + Styles Foundation

**Files:**
- Modify: `internal/tui/keys.go`
- Modify: `internal/tui/styles.go`

- [ ] **Step 1: Add TabPrev/TabNext and Cyrillic keys to keys.go**

Replace the entire keys.go:

```go
// internal/tui/keys.go
package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up      key.Binding
	Down    key.Binding
	Tab     key.Binding
	TabNext key.Binding
	TabPrev key.Binding
	Enter   key.Binding
	Add     key.Binding
	Edit    key.Binding
	Delete  key.Binding
	Filter  key.Binding
	Search  key.Binding
	Refresh key.Binding
	Setup   key.Binding
	Help    key.Binding
	Quit    key.Binding
	Esc     key.Binding
	Space   key.Binding
}

var keys = keyMap{
	Up:      key.NewBinding(key.WithKeys("up", "k", "л"), key.WithHelp("↑/k", "up")),
	Down:    key.NewBinding(key.WithKeys("down", "j", "о"), key.WithHelp("↓/j", "down")),
	Tab:     key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch tab")),
	TabNext: key.NewBinding(key.WithKeys("right", "l", "д"), key.WithHelp("→/l", "next tab")),
	TabPrev: key.NewBinding(key.WithKeys("left", "h", "р"), key.WithHelp("←/h", "prev tab")),
	Enter:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	Add:     key.NewBinding(key.WithKeys("a", "ф"), key.WithHelp("a", "add")),
	Edit:    key.NewBinding(key.WithKeys("e", "у"), key.WithHelp("e", "edit")),
	Delete:  key.NewBinding(key.WithKeys("d", "в"), key.WithHelp("d", "delete")),
	Filter:  key.NewBinding(key.WithKeys("f", "а"), key.WithHelp("f", "filter")),
	Search:  key.NewBinding(key.WithKeys("/", "."), key.WithHelp("/", "search")),
	Refresh: key.NewBinding(key.WithKeys("r", "к"), key.WithHelp("r", "refresh")),
	Setup:   key.NewBinding(key.WithKeys("s", "ы"), key.WithHelp("s", "setup")),
	Help:    key.NewBinding(key.WithKeys("?", ","), key.WithHelp("?", "help")),
	Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c", "й"), key.WithHelp("q", "quit")),
	Esc:     key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel/clear")),
	Space:   key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "toggle")),
}
```

- [ ] **Step 2: Add selectedRowStyle to styles.go**

Add after the priority styles:

```go
// Selected row
selectedRowStyle = lipgloss.NewStyle().
    Background(lipgloss.Color("62")).
    Bold(true)
```

- [ ] **Step 3: Verify it compiles**

Run: `go build ./...`

- [ ] **Step 4: Commit**

```bash
git add internal/tui/keys.go internal/tui/styles.go
git commit -m "feat: Cyrillic keybindings, tab nav keys, selectedRowStyle"
```

---

### Task 2: App-Level Fixes (Resize, Tab Nav, Status Bar, Loading)

**Files:**
- Modify: `internal/tui/app.go`
- Modify: `internal/tui/sessions.go`
- Modify: `internal/tui/todos.go`
- Modify: `internal/tui/projects.go`

- [ ] **Step 1: Fix resize — remove early return in WindowSizeMsg handler**

In `app.go`, change the `tea.WindowSizeMsg` handler. Remove the early `return a, nil`. Instead, let it fall through to the delegation switch:

```go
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
	// Don't return — let msg propagate to active tab
```

Remove the `return a, nil` line after setting dimensions.

- [ ] **Step 2: Add TabNext/TabPrev handling in app.go**

In the global keys switch, after the `keys.Tab` case, add:

```go
case key.Matches(msg, keys.TabNext):
	a.activeTab = (a.activeTab + 1) % tab(len(tabNames))
	return a, nil
case key.Matches(msg, keys.TabPrev):
	a.activeTab = (a.activeTab - 1 + tab(len(tabNames))) % tab(len(tabNames))
	return a, nil
```

- [ ] **Step 3: Add StatusHint method to each tab model**

In `sessions.go`, add:
```go
func (m sessionsModel) StatusHint() string {
	return "↑↓ navigate | Enter attach | r refresh | ? help"
}
```

In `todos.go`, add:
```go
func (m todosModel) StatusHint() string {
	if m.hasActiveFilters() {
		return "↑↓ navigate | Esc clear filters | f filter | ? help"
	}
	return "↑↓ navigate | a add | e edit | d delete | f filter | / search | ? help"
}

func (m todosModel) hasActiveFilters() bool {
	return m.filter.Status != nil || m.filter.Search != nil
}
```

In `projects.go`, add:
```go
func (m projectsModel) StatusHint() string {
	return "↑↓ navigate | a add | d delete | s setup | ? help"
}
```

- [ ] **Step 4: Use StatusHint in app.go View**

Replace the hardcoded status bar text:

```go
// Status bar
var statusText string
if a.lastErr != "" {
	statusText = "ERROR: " + a.lastErr
} else {
	switch a.activeTab {
	case sessionsTab:
		statusText = a.sessions.StatusHint()
	case todosTab:
		statusText = a.todos.StatusHint()
	case projectsTab:
		statusText = a.projects.StatusHint()
	}
}
statusBar := statusBarStyle.Width(a.width).Render(helpStyle.Render(statusText))
```

- [ ] **Step 5: Add loading state to all three tabs**

In `sessions.go`, add `loading bool` to struct, set `true` in constructor, `false` on data arrival:

```go
type sessionsModel struct {
	store    *db.Store
	sessions []monitor.SessionStatus
	cursor   int
	width    int
	height   int
	loading  bool
}

func newSessionsModel(store *db.Store) sessionsModel {
	return sessionsModel{store: store, loading: true}
}
```

In `sessionsModel.Update`, in `sessionsWithErrMsg` handler:
```go
case sessionsWithErrMsg:
	m.loading = false
	m.sessions = msg.sessions
	// ... rest unchanged
```

In `sessionsModel.View`, at the top:
```go
if m.loading && len(m.sessions) == 0 {
	return "\n  Loading sessions...\n"
}
```

Apply the same pattern to `todosModel` and `projectsModel`:
- Add `loading bool` field
- Set `true` in constructor
- Set `false` when first data message arrives (`todosMsg` / `projectsMsg`)
- Show "Loading..." in View when loading and empty

- [ ] **Step 6: Replace inline selected row styles with selectedRowStyle**

In `sessions.go`, find:
```go
line = lipgloss.NewStyle().Background(lipgloss.Color("237")).Width(m.width).Render(line)
```
Replace with:
```go
line = selectedRowStyle.Width(m.width).Render(line)
```

Same replacement in `todos.go` and `projects.go`.

- [ ] **Step 7: Also add TabPrev/TabNext to input mode guard**

In `app.go`, the input mode guard currently blocks on `todosTab` and `projectsTab`. The new `TabNext`/`TabPrev` keys (`h`, `l`, arrows) must also be blocked during text input. This is already handled since the input mode guard catches ALL keys except ctrl+c. No change needed.

- [ ] **Step 8: Build and test**

Run: `go build ./...`
Run: `go test ./...`

- [ ] **Step 9: Commit**

```bash
git add internal/tui/
git commit -m "fix: resize propagation, tab nav h/l/arrows, context status bar, loading states, selected row style"
```

---

### Task 3: DB Layer — ListTags, Multi-Status Filter, Tag Filter

**Files:**
- Modify: `internal/db/todos.go`
- Modify: `internal/db/todos_test.go`

- [ ] **Step 1: Write failing tests for ListTags**

Add to `internal/db/todos_test.go`:

```go
func TestListTags(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low", Tags: []string{"backend", "urgent"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "b", Priority: "low", Tags: []string{"frontend", "urgent"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "c", Priority: "low"}); err != nil {
		t.Fatal(err)
	}

	tags, err := store.ListTags()
	if err != nil {
		t.Fatal(err)
	}
	// Should have 3 unique tags: backend, frontend, urgent
	if len(tags) != 3 {
		t.Fatalf("expected 3 tags, got %d: %v", len(tags), tags)
	}
}

func TestListTodosFilterByStatuses(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low", Status: "todo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "b", Priority: "low", Status: "in_progress"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "c", Priority: "low", Status: "done"}); err != nil {
		t.Fatal(err)
	}

	todos, err := store.ListTodos(TodoFilter{Statuses: []string{"todo", "in_progress"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 2 {
		t.Fatalf("expected 2 todos, got %d", len(todos))
	}
}

func TestListTodosFilterByTags(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low", Tags: []string{"backend", "urgent"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "b", Priority: "low", Tags: []string{"frontend"}}); err != nil {
		t.Fatal(err)
	}

	todos, err := store.ListTodos(TodoFilter{Tags: []string{"backend"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || todos[0].Text != "a" {
		t.Fatalf("expected 1 todo with tag 'backend', got %d", len(todos))
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `go test ./internal/db/ -v -run "TestListTags|TestListTodosFilterByStatuses|TestListTodosFilterByTags"`
Expected: FAIL — `ListTags` not defined, `Statuses` field not found

- [ ] **Step 3: Change TodoFilter — replace Status with Statuses, add Tags**

In `internal/db/todos.go`, change `TodoFilter`:

```go
type TodoFilter struct {
	ProjectID *int64
	Statuses  []string // empty = all, non-empty = only these statuses
	Priority  *string
	Search    *string
	Tags      []string // empty = all, non-empty = must have ALL these tags
}
```

- [ ] **Step 4: Update ListTodos query builder for Statuses and Tags**

Replace the old `f.Status` block in `ListTodos`:

```go
if len(f.Statuses) > 0 {
	placeholders := make([]string, len(f.Statuses))
	for i, s := range f.Statuses {
		placeholders[i] = "?"
		args = append(args, s)
	}
	conditions = append(conditions, "t.status IN ("+strings.Join(placeholders, ",")+")") 
}
```

Add Tags filter after the Search block:

```go
if len(f.Tags) > 0 {
	for _, tag := range f.Tags {
		// JSON array contains check: tags LIKE '%"tagname"%'
		conditions = append(conditions, `t.tags LIKE ?`)
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(tag)
		args = append(args, `%"`+escaped+`"%`)
	}
}
```

- [ ] **Step 5: Implement ListTags**

```go
// ListTags returns all unique tags across all todos.
func (s *Store) ListTags() ([]string, error) {
	rows, err := s.db.Query(`SELECT tags FROM todos WHERE tags != '[]'`)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer func() { _ = rows.Close() }()

	seen := make(map[string]bool)
	for rows.Next() {
		var tagsJSON string
		if err := rows.Scan(&tagsJSON); err != nil {
			continue
		}
		var tags []string
		if err := json.Unmarshal([]byte(tagsJSON), &tags); err != nil {
			continue
		}
		for _, t := range tags {
			seen[t] = true
		}
	}

	result := make([]string, 0, len(seen))
	for t := range seen {
		result = append(result, t)
	}
	sort.Strings(result)
	return result, rows.Err()
}
```

Add `"sort"` to imports.

- [ ] **Step 6: Update all callers of TodoFilter.Status to use Statuses**

In `internal/tui/todos.go`, find all `m.filter.Status` references:
- `cycleFilter()` uses `m.filter.Status` — this entire function will be replaced by filter bar in Task 5. For now, update it to use `Statuses`:

```go
func (m todosModel) cycleFilter() (todosModel, tea.Cmd) {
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
```

Update `hasActiveFilters`:
```go
func (m todosModel) hasActiveFilters() bool {
	return len(m.filter.Statuses) > 0 || m.filter.Search != nil || len(m.filter.Tags) > 0
}
```

Update `StatusHint` to also check Tags.

Update the filter indicator in `View()`:
```go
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
```

In `cmd/todo.go`, the `todoListCmd` uses `filter.Status = &status`. Update to:
```go
if status != "" {
	switch status {
	case "todo", "in_progress", "done":
		filter.Statuses = []string{status}
	default:
		return fmt.Errorf("invalid status %q: must be todo, in_progress, or done", status)
	}
}
```

- [ ] **Step 7: Run tests**

Run: `go test ./internal/db/ -v`
Expected: all pass including new tests

Run: `go build ./...`
Expected: no errors

- [ ] **Step 8: Commit**

```bash
git add internal/db/todos.go internal/db/todos_test.go internal/tui/todos.go cmd/todo.go
git commit -m "feat: ListTags, multi-status filter, tag filter in TodoFilter"
```

---

### Task 4: Tag Input in TODO Add

**Files:**
- Modify: `internal/tui/todos.go`

- [ ] **Step 1: Add todoAddingTags mode**

Add new mode constant:
```go
const (
	todoNormal todoMode = iota
	todoAdding
	todoAddingTags
	todoEditing
	todoSearching
	todoFiltering
)
```

Add `pendingText string` to todosModel to hold the text between add steps.

- [ ] **Step 2: Update handleInputMode for two-step add**

In the `todoAdding` case of the `enter` handler:

```go
case todoAdding:
	if value == "" {
		m.mode = todoNormal
		return m, nil
	}
	// Move to tag input step
	m.pendingText = value
	m.mode = todoAddingTags
	m.input.SetValue("")
	m.input.Placeholder = "Tags (comma-separated, empty to skip)"
	m.input.Focus()
	return m, textinput.Blink
```

Add a new case for `todoAddingTags`:

```go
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
```

- [ ] **Step 3: Update isInputMode to include new modes**

```go
func (m todosModel) isInputMode() bool {
	return m.mode != todoNormal
}
```

This already covers all non-normal modes. No change needed.

- [ ] **Step 4: Build and test**

Run: `go build ./...`
Run: `go test ./...`

- [ ] **Step 5: Commit**

```bash
git add internal/tui/todos.go
git commit -m "feat: two-step TODO add with tag input"
```

---

### Task 5: Filter Bar

**Files:**
- Modify: `internal/tui/todos.go`

- [ ] **Step 1: Add filter bar types and state to todosModel**

```go
type filterItem struct {
	label string
	kind  string // "clear", "status", "tag"
	key   string // status value or tag name
}

type filterBarState struct {
	items    []filterItem
	cursor   int
	statuses map[string]bool
	tags     map[string]bool
}
```

Add to todosModel:
```go
type todosModel struct {
	// ... existing fields ...
	filterBar   filterBarState
	pendingText string
}
```

- [ ] **Step 2: Implement initFilterBar**

```go
func (m *todosModel) initFilterBar() {
	// Collect available tags
	allTags, _ := m.store.ListTags()

	items := []filterItem{{label: "x clear", kind: "clear"}}
	for _, s := range []string{"todo", "in_progress", "done"} {
		items = append(items, filterItem{label: s, kind: "status", key: s})
	}
	for _, t := range allTags {
		items = append(items, filterItem{label: t, kind: "tag", key: t})
	}

	// Initialize toggle state from current filter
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
```

- [ ] **Step 3: Update Filter key handler**

Replace the `cycleFilter` call in the normal mode key handler:

```go
case key.Matches(msg, keys.Filter):
	m.mode = todoFiltering
	m.initFilterBar()
	return m, nil
```

- [ ] **Step 4: Add Esc handler for quick clear in normal mode**

In the normal mode key handler, add:

```go
case key.Matches(msg, keys.Esc):
	if m.hasActiveFilters() {
		m.filter.Statuses = nil
		m.filter.Tags = nil
		m.filter.Search = nil
		m.cursor = 0
		return m, m.loadTodos
	}
```

- [ ] **Step 5: Implement handleFilterBar**

```go
func (m todosModel) handleFilterBar(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Esc):
		m.mode = todoNormal
		return m, nil

	case key.Matches(msg, keys.Enter):
		// Apply filters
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

	case key.Matches(msg, keys.TabNext) || msg.String() == "right" || msg.String() == "l" || msg.String() == "д":
		if m.filterBar.cursor < len(m.filterBar.items)-1 {
			m.filterBar.cursor++
		}

	case key.Matches(msg, keys.TabPrev) || msg.String() == "left" || msg.String() == "h" || msg.String() == "р":
		if m.filterBar.cursor > 0 {
			m.filterBar.cursor--
		}

	case key.Matches(msg, keys.Space):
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
	return m, nil
}
```

Note: use raw key string matching for arrows in filter mode since `key.Matches` with `keys.TabNext` also matches `l` which we want for movement in filter bar. Actually, `keys.TabNext` binds to "right", "l", "д" — which is exactly what we want. So just use `key.Matches(msg, keys.TabNext)` and `key.Matches(msg, keys.TabPrev)`.

Simplify:
```go
case key.Matches(msg, keys.TabNext):
	if m.filterBar.cursor < len(m.filterBar.items)-1 {
		m.filterBar.cursor++
	}
case key.Matches(msg, keys.TabPrev):
	if m.filterBar.cursor > 0 {
		m.filterBar.cursor--
	}
```

- [ ] **Step 6: Route filter mode in Update**

In the `tea.KeyMsg` handler, add before the normal mode handling:

```go
if m.mode == todoFiltering {
	return m.handleFilterBar(msg)
}
```

- [ ] **Step 7: Render filter bar in View**

In the View function, after the filter indicator and separator, before the input mode check:

```go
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

		// Add "Tags:" separator before tag items
		if item.kind == "status" && i+1 < len(m.filterBar.items) && m.filterBar.items[i+1].kind == "tag" {
			b.WriteString(" Tags: ")
		}
	}
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  ←/→ select | Space toggle | Enter apply | Esc cancel"))
	b.WriteString("\n\n")
}
```

- [ ] **Step 8: Remove cycleFilter (no longer needed)**

Delete the `cycleFilter` method entirely.

- [ ] **Step 9: Update StatusHint for filter mode**

```go
func (m todosModel) StatusHint() string {
	if m.mode == todoFiltering {
		return "←/→ select | Space toggle | Enter apply | Esc cancel"
	}
	if m.hasActiveFilters() {
		return "↑↓ navigate | Esc clear filters | f filter | / search | ? help"
	}
	return "↑↓ navigate | a add | e edit | d delete | f filter | / search | ? help"
}
```

- [ ] **Step 10: Build and test**

Run: `go build ./...`
Run: `go test ./...`

- [ ] **Step 11: Commit**

```bash
git add internal/tui/todos.go
git commit -m "feat: filter bar with multi-select statuses and tags, quick clear"
```

---

### Task 6: Final Verification

**Files:** none (manual testing)

- [ ] **Step 1: Full build and test**

Run: `go build ./...`
Run: `go test ./...`

- [ ] **Step 2: Manual TUI test**

Run: `go run main.go`

Test checklist:
1. Resize terminal window — UI adapts immediately, no broken rendering
2. `l`/`→` switches to next tab, `h`/`←` to previous
3. Switch to Russian keyboard — `й` quits, `о`/`л` navigate, `ф` adds, `а` opens filter
4. TODO tab: press `a`, type text, Enter → tag prompt appears, type "backend,urgent", Enter → todo created with tags
5. Press `f` — filter bar appears with statuses + tags
6. `→`/`←` navigate filter items, Space toggles, Enter applies
7. `Esc` in normal mode clears all filters
8. Selected row is clearly visible (purple background)
9. Status bar shows context-sensitive hints per tab
10. "Loading..." shown briefly on first tab visit

- [ ] **Step 3: Final commit if any fixes needed**

```bash
git add -A
git commit -m "fix: final UX polish"
```

---

## Summary

| Task | What it delivers |
|------|-----------------|
| 1 | Cyrillic keybindings, TabPrev/TabNext, Esc/Space bindings, selectedRowStyle |
| 2 | Resize fix, h/l/arrow tab nav, context status bar, loading states, selected row style |
| 3 | DB: ListTags(), multi-status filter, tag filter, tests |
| 4 | Two-step TODO add with tag input |
| 5 | Filter bar with multi-select statuses/tags, quick clear |
| 6 | Final verification and polish |
