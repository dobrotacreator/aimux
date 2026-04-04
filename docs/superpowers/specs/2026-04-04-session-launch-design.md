# Session Launch UX Design

## Problem

Starting Claude Code sessions requires manual tmux commands with specific naming conventions (`tmux new -s claude-<name>`). Users must remember the `claude-` prefix and create sessions manually. This friction scales with the number of projects/sessions.

## Solution

Two entry points for creating sessions, both backed by the same logic:

1. **CLI**: `aimux start <project-name>` command
2. **TUI**: `n` hotkey on the Projects tab

Sessions are always created as detached tmux sessions with `claude` running inside. Auto-naming with incrementing suffix eliminates manual naming.

## Architecture

### New package: `internal/session`

Responsible for creating tmux sessions. Two exported functions:

```go
// Create creates a new detached tmux session running claude.
// If customName is empty, auto-generates name via NextName.
// Returns the created session name.
func Create(project db.Project, customName string) (string, error)

// NextName returns the next available session name for a project.
// Lists existing tmux sessions, filters by claude-<project>- prefix,
// finds max numeric suffix, returns max+1. Starts at 1 if none exist.
func NextName(project db.Project) (string, error)
```

### Session naming

Format: `claude-<project-name>-<N>`

- `N` is auto-incremented by scanning existing tmux sessions
- No persistent storage needed — derived from `tmux list-sessions` at creation time
- Optional `--name` flag overrides `<N>` with a custom suffix

Example:
```
claude-alpha-1
claude-alpha-2
claude-beta-1
```

### Auto-increment logic

1. List tmux sessions (local: `tmux list-sessions`, docker: `docker exec <container> tmux list-sessions`)
2. Filter names matching `claude-<project>-` prefix
3. Parse numeric suffixes, find max
4. Return `claude-<project>-<max+1>` (or `claude-<project>-1` if none)

### Create flow

1. Compute session name (NextName or `claude-<project>-<customName>`)
2. Create detached tmux session:
   - Local: `tmux new -d -s <name> -c <workDir>`
   - Docker: `docker exec <container> tmux new -d -s <name> -c <workDir>`
3. Send claude command:
   - Local: `tmux send-keys -t <name> "claude" Enter`
   - Docker: `docker exec <container> tmux send-keys -t <name> "claude" Enter`
4. Return session name

## CLI: `aimux start`

```
aimux start <project-name> [--name custom-suffix] [--attach]
```

- Looks up project by name in DB
- Calls `session.Create(project, customName)`
- Prints created session name
- `--attach`: after creation, runs `tmux attach -t <name>` (or docker equivalent). Default is detached.

## TUI: `n` on Projects tab

- Creates session for the project under cursor
- Always detached (TUI stays active)
- Shows "Session claude-project-N started" in status bar
- Triggers `tickMsg` to refresh Sessions tab

### Status bar message

Use existing `errMsg` pattern but for success — a `statusMsg` or reuse the status bar line to show a transient message.

For simplicity: use `errMsg` with a non-error message, or add a `infoMsg` type. Either works — keep it minimal.

## Error handling

- Project not found in DB: error
- Docker container not available: error  
- tmux not installed: error
- Session name already taken (race condition with `--name`): tmux returns error, propagate it
- Local project with no workDir: use current directory as default

## Testing

- `NextName` parsing: unit test with mock tmux output (reuse existing `ParseListSessions`)
- `Create`: requires tmux, not unit-testable — covered by manual testing
- CLI flags/validation: standard cobra testing
