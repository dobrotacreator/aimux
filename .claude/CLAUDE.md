# aimux — Developer Guide

## Build & Test

```bash
task build          # build for current platform
task build-all      # build for all platforms (darwin-arm64, linux-amd64, linux-arm64)
task test           # run all tests
task lint           # golangci-lint run ./...
task fmt            # golangci-lint fmt
task clean          # remove build artifacts
task init           # install git hooks (lefthook)
```

Pre-commit hooks (lefthook): golangci-lint auto-runs on staged .go files.

## CLI Commands

```bash
aimux                              # launch TUI (default)
aimux start <project>              # create detached tmux session with claude
aimux start <project> --attach     # create and attach
aimux start <project> --name fix1  # custom session name suffix
aimux project {add,list,remove}    # manage registered projects
aimux todo {add,list,done,delete}  # CLI todo management
aimux setup [container-name]       # provision container or local env
aimux report                       # write session status (called by Claude Code hooks, hidden)
```

Sessions are named `claude-<project>-<N>` (auto-incremented). TUI: `n` on Projects tab creates a session.

## Project Structure

- `cmd/` — Cobra CLI commands. `root.go` `PersistentPreRunE` opens DB store for all subcommands except `version`, `report`, `setup`.
- `internal/db/` — SQLite via `modernc.org/sqlite` (pure Go, no CGO). `SetMaxOpenConns(1)`. Schema: `projects`, `todos`, `tags`, `todo_tags`. All DB access through `*Store`.
- `internal/tui/` — Bubbletea TUI. 3 tabs: Sessions, TODO, Projects. `app.go` is the root model; each tab in its own file. Also: `keys.go` (bindings), `chrome.go` (panel rendering), `help.go`, `theme.go`, `anim.go`.
- `internal/session/` — Session lifecycle: `Create()` spawns tmux+claude, `NextName()` auto-increments session names. Supports both docker and local projects.
- `internal/tmux/` — Tmux helpers: `ListLocal()`/`ListInContainer()`, `ParseListSessions()`, `AttachArgs()`/`DockerAttachArgs()`, `CurrentSession()`. Prefix constant: `claude-`.
- `internal/status/` — Shared types (`SessionStatus`, `TasksInfo`, `TaskItem`) used by `report` and `monitor`. `DefaultStatusDir = "/tmp/claude-status"`.
- `internal/docker/` — Docker CLI wrapper. `Exec` (10s timeout), `ExecLong` (5min), `ExecStdin` for safe data piping. Container names validated against Docker regex.
- `internal/monitor/` — Polls session status files. `PollAll(ctx, projects)` reads status + discovers tmux sessions, deduplicates, infers `"active"` state if `tool_executing` is >2s stale.
- `internal/report/` — Atomic write of session status JSON (temp file → fsync → rename). Session names sanitized against path traversal (`/`, `\`, `..`).
- `internal/setup/` — Container/local provisioning. Writes hooks to project-level `<workDir>/.claude/settings.local.json` (not global). Uses `docker exec -i ... tee` for safe file writing.

## Code Conventions

- Error wrapping: `fmt.Errorf("operation: %w", err)`. Sentinel: `db.ErrNotFound`.
- TUI errors: return `func() tea.Msg { return errMsg{err} }` — displayed in status bar.
- Input mode guard: `app.go` `isInputMode()` blocks global hotkeys (`q`/`r`/`Tab` etc.) during text input.
- Tags: normalized tables (`tags` + `todo_tags`), loaded via `GROUP_CONCAT` subquery.
- Cyrillic keys: `keys.go` includes Russian ЙЦУКЕН equivalents for all bindings.
- TODO modes (7): `todoNormal`, `todoAdding`, `todoAddingTags`, `todoEditing`, `todoEditingTags`, `todoSearching`, `todoFiltering`.
- Filter bar: `filterBarState` with 4 categories: status, priority, tags, clear.

## Testing

66 tests across 11 packages. No TUI tests. DB layer has full coverage including `ErrNotFound` sentinel checks.

## Gotchas

- `WindowSizeMsg` must NOT have an early return in `app.go` — it must propagate to all tab models.
- `editID` must be reset AFTER the check, not before (two-step edit flow depends on it).
- Docker `Exec` = 10s timeout. For long operations (apt-get), use `ExecLong` (5min).
