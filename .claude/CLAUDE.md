# aimux — Developer Guide

## Build & Test

```bash
task build          # build for current platform
task test           # run all tests
task lint           # golangci-lint run ./...
task fmt            # format code
```

Pre-commit hooks (lefthook): golangci-lint auto-runs on staged .go files.

## Project Structure

- `cmd/` — Cobra CLI commands. `root.go` has `PersistentPreRunE` that opens the DB store for all subcommands except `version`, `report`, `setup`.
- `internal/db/` — SQLite via `modernc.org/sqlite` (pure Go, no CGO). `SetMaxOpenConns(1)`. Schema: `projects`, `todos`, `tags`, `todo_tags`. All DB access through `*Store`.
- `internal/tui/` — Bubbletea TUI. 3 tabs: Sessions, TODO, Projects. `app.go` is the root model. Each tab is a separate model in its own file.
- `internal/status/` — Shared types (`SessionStatus`, `TasksInfo`) used by both `report` and `monitor` packages. Also `DefaultStatusDir` constant.
- `internal/docker/` — Docker CLI wrapper. All exec calls have 10s timeout (`ExecContext`). Container names validated against Docker regex. `ExecStdin` for safe data piping.
- `internal/monitor/` — Polls session status files. `PollAll(ctx, projects)` accepts context for cancellation.
- `internal/report/` — Atomic write of session status JSON (write → fsync → rename). Session names sanitized against path traversal.
- `internal/setup/` — Container/local provisioning. Detects `$HOME` inside container. Uses `docker exec -i ... tee` for safe file writing (no shell injection).

## Code Conventions

- Error wrapping: `fmt.Errorf("operation: %w", err)` consistently. Use `db.ErrNotFound` sentinel for not-found cases.
- TUI errors: return `func() tea.Msg { return errMsg{err} }` — displayed in status bar.
- Input mode guard: `app.go` checks `isInputMode()` before processing global hotkeys. Prevents `q`/`r`/`Tab` etc. from firing during text input.
- Tags: normalized tables (`tags` + `todo_tags`), not JSON. Loaded via `GROUP_CONCAT` subquery.
- Cyrillic keys: all bindings in `keys.go` include Russian QWERTY equivalents.
- Filter bar: `todoFiltering` mode with `filterBarState` — multi-select toggles for statuses and tags.

## Testing

42 tests across 10 packages. Run with `task test` or `go test ./...`.

No TUI tests (bubbletea models are hard to unit test). DB layer has full coverage including `ErrNotFound` sentinel checks.

## Gotchas

- `todos.tags` column still exists in the schema (legacy, kept for `json_each` migration). Don't read from it — use `todo_tags` junction table.
- `WindowSizeMsg` must NOT have an early return in `app.go` — it needs to propagate to the active tab.
- `editID` must be reset AFTER the check, not before (was a bug — the two-step edit flow depends on it).
- Docker `Exec` has 10s timeout. For long operations (apt-get), use `ExecLong` (5 min).
