# aimux

AI Session Multiplexer — TUI dashboard for monitoring Claude Code sessions across Docker containers and local environments.

## Features

- Monitor multiple Claude Code sessions in real-time
- Attach to any session via tmux (local or Docker)
- Manage TODO lists with priorities, tags, and per-project filtering
- Manage projects directly from the TUI (add, delete, setup)
- Filter bar with multi-select statuses and tags
- Cyrillic keyboard layout support
- Set up new containers with a single command
- SQLite-backed persistence (pure Go, no CGO)

## Install

Requires Go 1.21+ and [Task](https://taskfile.dev).

```bash
git clone <repo> && cd aimux
task build
```

Cross-compile for containers:

```bash
task build-all    # darwin/arm64 + linux/amd64 + linux/arm64
task build-linux  # linux amd64 + arm64
```

## Quick Start

### 1. Launch the TUI

```bash
aimux
```

### 2. Add a project (from TUI or CLI)

In the TUI, navigate to the **Projects** tab and press `a` to fill out the form.

Or via CLI:

```bash
# Docker container
aimux project add --name my-api --type docker --container my-api-container

# Local environment
aimux project add --name local-dev --type local --work-dir ~/projects/myapp
```

### 3. Set up hooks

```bash
# Inside a Docker container (or press `s` in the Projects tab)
aimux setup my-api-container

# Local machine
aimux setup --local
```

This installs tmux (if missing), copies the aimux binary, and configures Claude Code hooks to report session status.

## TUI Tabs

**Sessions | TODO | Projects** — navigate with `Tab`, `→/l`, `←/h`

### Sessions Tab

View active Claude Code sessions. Press `Enter` to attach via tmux.

### TODO Tab

| Key | Action |
|-----|--------|
| `a` | Add TODO (two-step: text, then tags) |
| `e` | Edit TODO (two-step: text, then tags) |
| `d` | Delete TODO |
| `Enter` | Cycle status (todo → in_progress → done) |
| `p` | Cycle priority (low → medium → high) |
| `f` | Open filter bar (multi-select statuses + tags) |
| `/` | Search by text |
| `Esc` | Clear all active filters |

#### Filter Bar

Press `f` to open. Navigate with `←/→`, toggle with `Space`, apply with `Enter`, cancel with `Esc`.

```
  Filters: [x clear] [*todo] [ in_progress] [ done]  Tags: [*backend] [ urgent]
```

### Projects Tab

| Key | Action |
|-----|--------|
| `a` | Add project (multi-field form) |
| `d` | Delete project (with confirmation) |
| `s` | Run setup for Docker project |

### Global Keys

| Key | Action |
|-----|--------|
| `Tab`, `→/l`, `←/h` | Switch tabs |
| `↑/k`, `↓/j` | Navigate list |
| `r` | Refresh |
| `?` | Toggle help overlay |
| `q`, `Ctrl+C` | Quit |

All keys work with Russian keyboard layout.

## CLI Commands

### Projects

```bash
aimux project add --name <name> --type <docker|local> [--container <id>] [--work-dir <path>] [--status-dir <path>]
aimux project list
aimux project remove <name>
```

### TODOs

```bash
aimux todo add "Fix auth bug" --priority high --tag backend,urgent --project my-api
aimux todo list [--project <name>] [--status <todo|in_progress|done>]
aimux todo done <id>
aimux todo delete <id>
```

### Setup

```bash
aimux setup <container-name>   # provision a Docker container
aimux setup --local            # configure local environment
```

### Other

```bash
aimux version
aimux report --event <tool_use|notification|stop> [--tool <name>]  # called by hooks
```

## Architecture

```
aimux/
├── cmd/                 # Cobra CLI commands
├── internal/
│   ├── db/              # SQLite (projects, todos, tags, todo_tags)
│   ├── docker/          # Docker CLI wrapper (exec with timeout, copy, inspect)
│   ├── monitor/         # Session status polling + state inference
│   ├── report/          # Atomic status JSON writer (used by hooks)
│   ├── setup/           # Container/local provisioning
│   ├── status/          # Shared types (SessionStatus, TasksInfo) + constants
│   ├── tmux/            # tmux session listing + attach commands
│   └── tui/             # Bubbletea TUI (3 tabs, filter bar, forms)
└── main.go
```

**How it works:** Claude Code hooks call `aimux report` to write JSON status files. The TUI polls these every 3 seconds, infers session state (active/waiting/executing/stopped), and displays a dashboard. tmux manages sessions; pressing Enter attaches to one.

## Development

```bash
task test     # run tests (42 tests across 10 packages)
task lint     # golangci-lint
task fmt      # format code
task init     # install git hooks (lefthook)
task clean    # remove build artifacts
```

## Tech Stack

- [bubbletea](https://github.com/charmbracelet/bubbletea) + [lipgloss](https://github.com/charmbracelet/lipgloss) — TUI framework
- [cobra](https://github.com/spf13/cobra) — CLI
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) — pure Go SQLite (no CGO)
- tmux — session management
- Docker CLI — container interaction
