# Projects Tab — TUI Design Spec

## Goal

Add a "Projects" tab to the TUI dashboard for managing registered projects without leaving the interface. Currently projects can only be managed via CLI (`aimux project add/list/remove`).

## Tab Order

**Sessions | TODO | Projects**

Projects tab is last — it's used least frequently (project setup is a one-time operation).

## Table View

Columns: **NAME | TYPE | CONTAINER | WORK DIR | STATUS DIR**

- Proportional column widths (same approach as Sessions/TODO tabs)
- Cursor navigation: `j`/`k` or arrows
- Selected row highlighted with background color
- Empty state: "No projects. Press 'a' to add one."

## Operations

| Key | Action | Notes |
|-----|--------|-------|
| `a` | Add project | Opens multi-field form |
| `d` | Delete project | Confirmation prompt first |
| `s` | Run setup | Docker projects only — runs `setup.Container()` |

### Add Form

Multi-field form replaces the project list while active:

```
  Add Project
  ────────────────────────────────
  Name:       [____________]
  Type:       [docker/local]
  Container:  [____________]
  Work Dir:   [/workspace       ]
  Status Dir: [/tmp/claude-status]

  Tab: next field | Enter: save | Esc: cancel
```

**Behavior:**
- 5 `textinput` fields, `Tab`/`Shift+Tab` to move focus
- Type field: pressing `Tab` on it cycles between "docker" and "local" (not free-text)
- Container field: hidden when type is "local"
- Work Dir default: `/workspace`
- Status Dir default: `status.DefaultStatusDir` (`/tmp/claude-status`)
- Name is required — empty name shows inline error
- Type "docker" requires non-empty Container — validated on submit
- On save: calls `store.CreateProject()`, reloads list
- On save for docker: prompts "Run setup for container X? (y/n)"

### Delete Confirmation

Pressing `d` shows inline prompt:

```
  Delete project "my-api"? (y/n)
```

- `y` → `store.RemoveProject()`, reload list
- `n` or `Esc` → cancel, return to normal mode
- Associated TODOs keep their data (project_id becomes NULL via ON DELETE SET NULL)

### Setup Integration

Pressing `s` on a docker project:
1. Shows "Setting up container X..." in the bottom panel
2. Runs `setup.Container()` — output streamed to bottom panel
3. On success: "Container X is ready."
4. On error: error displayed in status bar
5. On local project: "Setup is for docker projects. Use 'aimux setup --local' in terminal."

Since `setup.Container()` prints to stdout and does blocking I/O, it must run via `tea.ExecProcess` or in a goroutine with message-based progress reporting.

**Practical approach:** Use `tea.Exec` to shell out to `aimux setup <container>` — same UX as attaching to tmux (TUI suspends, setup runs, TUI resumes). Simpler than in-process progress streaming.

## Data Flow

```
projectsModel
  ├── store *db.Store        (shared via App)
  ├── projects []db.Project  (loaded from store)
  ├── cursor int
  ├── mode projectMode       (normal/adding/confirming)
  ├── form [5]textinput.Model
  ├── focusIndex int         (which form field is focused)
  └── confirmName string     (project name pending deletion)

Messages:
  projectsMsg []db.Project   (reload result)
  errMsg { err error }       (reuse existing)
```

## Files to Create/Modify

- Create: `internal/tui/projects.go` — projectsModel, form, view, keybindings
- Modify: `internal/tui/app.go` — add projectsTab, update tab names, tab switching, init/update/view delegation
- Modify: `internal/tui/keys.go` — add Setup key binding (`s`)

## Error Handling

- Form validation errors displayed inline below the form
- Store errors sent via `errMsg` to status bar
- Setup errors displayed in status bar after TUI resumes

## Scope Exclusions

- No project editing (changing fields after creation) — delete and re-add is simpler
- No bulk operations
- No project reordering
