# TUI UX Fixes — Design Spec

## Goal

Fix 8 UX issues in the aimux TUI: resize rendering, tab navigation, loading states, selection visibility, status bar hints, tag input/filtering, filter bar, and Cyrillic keyboard support.

## Fixes

### 1. Window Resize

**Problem:** Resizing terminal breaks UI until tab switch.

**Cause:** `app.go` Update handles `WindowSizeMsg` with early `return a, nil`, preventing the message from reaching the active tab's Update.

**Fix:** Remove the early return. Let `WindowSizeMsg` fall through to the delegation switch so submodels also receive it. Each submodel's Update should handle `tea.WindowSizeMsg` to update its own width/height (remove the direct field setting from app.go).

### 2. Tab Navigation with h/l and Arrows

**Problem:** Only `Tab` key cycles tabs.

**Fix:** Add `TabPrev`/`TabNext` bindings:
- `TabNext`: `right`, `l` — next tab
- `TabPrev`: `left`, `h` — previous tab

In app.go, handle alongside existing `Tab`:
```
TabNext → activeTab = (activeTab + 1) % len(tabNames)
TabPrev → activeTab = (activeTab - 1 + len(tabNames)) % len(tabNames)
```

Input mode guard blocks these during text input (same as q/r/Tab).

### 3. Loading State

**Problem:** TODO tab shows empty list for several seconds on first load.

**Fix:** Add `loading bool` to todosModel, sessionsModel, projectsModel. Set `true` on init. In View, when `loading && len(items) == 0`, show "Loading...". Set `false` when first data message arrives.

### 4. Selected Row Visibility

**Problem:** `Background("237")` is nearly invisible on dark terminals.

**Fix:** Define a shared style in `styles.go`:
```go
var selectedRowStyle = lipgloss.NewStyle().
    Background(lipgloss.Color("62")).
    Bold(true)
```

Use in all three tabs instead of inline `lipgloss.NewStyle().Background(...)`.

### 5. Context-Sensitive Status Bar

**Problem:** Status bar shows same generic hints for all tabs.

**Fix:** Each tab provides its own hint string via a `StatusHint() string` method:
- Sessions: `↑↓ navigate | Enter attach | r refresh | ? help`
- TODO: `↑↓ navigate | a add | e edit | d delete | f filter | / search | ? help`
- TODO (filter active): `↑↓ navigate | Esc clear filters | f filter | ? help`
- Projects: `↑↓ navigate | a add | d delete | s setup | ? help`

app.go calls the active tab's StatusHint() and renders it.

### 6. Tag Input in TUI

**Problem:** TUI creates TODOs without tags.

**Fix:** Two-step add in TODO tab:
1. Press `a` → prompt "New TODO text:"
2. After Enter → prompt "Tags (comma-separated, empty to skip):"
3. After Enter → create todo with text + parsed tags

New mode `todoAddingTags` between `todoAdding` and normal. If user presses Enter on empty tags input, skip tags.

### 7. Filter Bar

**Problem:** Cycling through statuses via `f` is slow and doesn't support tags.

**Fix:** Replace status cycle with a filter bar UI.

#### Behavior

Pressing `f` in TODO normal mode enters `todoFiltering` mode. A filter bar appears below the filter indicator line:

```
  Filters: [x clear] [*todo] [*in_progress] [ done]  Tags: [*backend] [ urgent]
           ←/→ move | Space toggle | Enter apply | Esc cancel
```

- Items prefixed with `*` are active (included in filter)
- `[x clear]` is always the first element — Space on it clears all filters
- `←/→` or `h/l` move between items
- `Space` toggles the item
- `Enter` applies current selection and returns to normal mode
- `Esc` cancels changes and returns to normal mode
- By default, all statuses are OFF (= show all). Turning on one or more statuses filters to only those.

#### Quick Clear

In normal mode (not filter bar), pressing `Esc` clears all active filters and reloads. Only works when filters are actually active.

#### Tag Discovery

Tags are collected from all existing TODOs via a new DB method:
```go
func (s *Store) ListTags() ([]string, error)
```

This queries `SELECT DISTINCT tags FROM todos` and extracts unique tag strings from the JSON arrays.

#### Filter Data

Extend `TodoFilter`:
```go
type TodoFilter struct {
    ProjectID *int64
    Statuses  []string  // empty = all, non-empty = only these
    Priority  *string
    Search    *string
    Tags      []string  // empty = all, non-empty = must have ALL these tags
}
```

Note: `Status *string` changes to `Statuses []string` to support multi-select. Update `ListTodos` query builder accordingly.

#### Filter Bar State

```go
type filterBarState struct {
    items       []filterItem  // all items in the bar
    cursor      int           // which item is focused
    statuses    map[string]bool
    tags        map[string]bool
}

type filterItem struct {
    label    string
    kind     string  // "clear", "status", "tag"
    key      string  // status value or tag name
}
```

### 8. Cyrillic Keyboard Support

**Problem:** Switching to Russian layout breaks all keybindings.

**Fix:** Add Cyrillic equivalents matching QWERTY physical positions:

| Latin | Cyrillic | Key |
|-------|----------|-----|
| q | й | Quit |
| k | л | Up |
| j | о | Down |
| h | р | TabPrev |
| l | д | TabNext |
| a | ф | Add |
| e | у | Edit |
| d | в | Delete |
| f | а | Filter |
| s | ы | Setup |
| r | к | Refresh |
| / | . | Search |

In keys.go, add Cyrillic keys to each binding:
```go
Quit: key.NewBinding(key.WithKeys("q", "ctrl+c", "й")),
```

## Files to Modify

- `internal/tui/keys.go` — new bindings (TabPrev/TabNext), Cyrillic keys
- `internal/tui/styles.go` — selectedRowStyle
- `internal/tui/app.go` — resize fix, tab nav, context-sensitive status bar
- `internal/tui/todos.go` — loading state, tag input, filter bar, filter data model
- `internal/tui/sessions.go` — loading state, selectedRowStyle
- `internal/tui/projects.go` — loading state, selectedRowStyle
- `internal/db/todos.go` — ListTags(), Statuses []string in filter, Tags filter in query
- `internal/db/todos_test.go` — tests for ListTags, multi-status filter, tag filter

## Scope Exclusions

- No mouse support (preserve native select+copy)
- No priority filtering in filter bar (status + tags cover the main use cases)
- j/k already works — no change needed
