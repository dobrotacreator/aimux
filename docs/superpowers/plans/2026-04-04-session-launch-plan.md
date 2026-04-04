# Session Launch Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let users create Claude Code tmux sessions with one command (`aimux start`) or one keypress (`n` in TUI Projects tab), eliminating manual tmux naming.

**Architecture:** New `internal/session` package with `Create` and `NextName` functions. CLI command `cmd/start.go` and TUI hotkey `n` on Projects tab both call into `internal/session`. Sessions are always created detached; naming is auto-incremented from existing tmux sessions.

**Tech Stack:** Go, tmux CLI, cobra, bubbletea

---

## File Structure

- **Create:** `internal/session/session.go` — session creation logic (`Create`, `NextName`)
- **Create:** `internal/session/session_test.go` — unit tests for `NextName`
- **Create:** `cmd/start.go` — CLI command `aimux start <project>`
- **Modify:** `internal/tui/keys.go` — add `NewSession` key binding (`n`/`т`)
- **Modify:** `internal/tui/projects.go` — handle `n` key, call session.Create, show status
- **Modify:** `internal/tui/app.go` — add `infoMsg` type for success status bar messages

---

### Task 1: NextName — auto-increment logic

**Files:**
- Create: `internal/session/session_test.go`
- Create: `internal/session/session.go`

- [ ] **Step 1: Write the failing test for NextName parsing**

```go
// internal/session/session_test.go
package session

import "testing"

func TestNextNameFromOutput(t *testing.T) {
	tests := []struct {
		name    string
		project string
		output  string
		want    string
	}{
		{
			name:    "no existing sessions",
			project: "alpha",
			output:  "",
			want:    "claude-alpha-1",
		},
		{
			name:    "one existing session",
			project: "alpha",
			output:  "claude-alpha-1: 1 windows (created Fri Apr  4 10:00:00 2026)",
			want:    "claude-alpha-2",
		},
		{
			name:    "gap in numbers",
			project: "alpha",
			output:  "claude-alpha-1: 1 windows\nclaude-alpha-3: 1 windows",
			want:    "claude-alpha-4",
		},
		{
			name:    "other project sessions ignored",
			project: "alpha",
			output:  "claude-beta-5: 1 windows\nclaude-alpha-2: 1 windows",
			want:    "claude-alpha-3",
		},
		{
			name:    "non-numeric suffixes ignored",
			project: "alpha",
			output:  "claude-alpha-foo: 1 windows\nclaude-alpha-2: 1 windows",
			want:    "claude-alpha-3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nextNameFromOutput(tt.project, tt.output)
			if got != tt.want {
				t.Errorf("nextNameFromOutput(%q, ...) = %q, want %q", tt.project, got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/session/ -run TestNextNameFromOutput -v`
Expected: FAIL — package does not exist yet

- [ ] **Step 3: Implement nextNameFromOutput**

```go
// internal/session/session.go
package session

import (
	"fmt"
	"strconv"
	"strings"

	"aimux/internal/db"
	"aimux/internal/docker"
	"aimux/internal/tmux"
)

// nextNameFromOutput parses tmux list-sessions output and returns the next
// available session name for the given project.
func nextNameFromOutput(project, output string) string {
	prefix := tmux.SessionPrefix + project + "-"
	maxN := 0

	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if line == "" {
			continue
		}
		name, _, _ := strings.Cut(line, ":")
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		suffix := name[len(prefix):]
		if n, err := strconv.Atoi(suffix); err == nil && n > maxN {
			maxN = n
		}
	}

	return fmt.Sprintf("%s%d", prefix, maxN+1)
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./internal/session/ -run TestNextNameFromOutput -v`
Expected: PASS — all 5 subtests pass

- [ ] **Step 5: Commit**

```bash
git add internal/session/session.go internal/session/session_test.go
git commit -m "feat(session): NextName auto-increment parsing logic with tests"
```

---

### Task 2: Create — session creation for local and docker

**Files:**
- Modify: `internal/session/session.go`

- [ ] **Step 1: Implement NextName (calls tmux, delegates to nextNameFromOutput)**

Add to `internal/session/session.go`:

```go
// NextName returns the next available auto-incremented session name.
// Lists existing tmux sessions and finds the next number for the project.
func NextName(p db.Project) (string, error) {
	var output string
	var err error

	switch p.Type {
	case "docker":
		if p.ContainerID == nil {
			return "", fmt.Errorf("docker project %q has no container ID", p.Name)
		}
		output, err = docker.Exec(*p.ContainerID, "tmux", "list-sessions")
	default:
		var out []byte
		out, err = exec.Command("tmux", "list-sessions").CombinedOutput()
		output = string(out)
	}

	// tmux returns error if no server running — that's fine, 0 sessions
	if err != nil {
		if strings.Contains(output, "no server running") || strings.Contains(err.Error(), "no server running") ||
			strings.Contains(output, "no current client") || strings.Contains(err.Error(), "no current client") {
			output = ""
		} else {
			return "", fmt.Errorf("list tmux sessions: %w", err)
		}
	}

	return nextNameFromOutput(p.Name, output), nil
}
```

Add the `"os/exec"` import to the import block.

- [ ] **Step 2: Implement Create**

Add to `internal/session/session.go`:

```go
// Create creates a new detached tmux session running claude for the given project.
// If customName is empty, auto-generates name via NextName.
// Returns the created session name.
func Create(p db.Project, customName string) (string, error) {
	var sessionName string
	if customName != "" {
		sessionName = tmux.SessionPrefix + p.Name + "-" + customName
	} else {
		var err error
		sessionName, err = NextName(p)
		if err != nil {
			return "", err
		}
	}

	switch p.Type {
	case "docker":
		if p.ContainerID == nil {
			return "", fmt.Errorf("docker project %q has no container ID", p.Name)
		}
		container := *p.ContainerID
		if !docker.IsAvailable(container) {
			return "", fmt.Errorf("container %q is not running", container)
		}
		if _, err := docker.Exec(container, "tmux", "new", "-d", "-s", sessionName, "-c", p.WorkDir); err != nil {
			return "", fmt.Errorf("create tmux session: %w", err)
		}
		if _, err := docker.Exec(container, "tmux", "send-keys", "-t", sessionName, "claude", "Enter"); err != nil {
			return "", fmt.Errorf("start claude: %w", err)
		}
	default:
		cmd := exec.Command("tmux", "new", "-d", "-s", sessionName, "-c", p.WorkDir)
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("create tmux session: %s", strings.TrimSpace(string(out)))
		}
		cmd = exec.Command("tmux", "send-keys", "-t", sessionName, "claude", "Enter")
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("start claude: %s", strings.TrimSpace(string(out)))
		}
	}

	return sessionName, nil
}
```

- [ ] **Step 3: Verify it compiles**

Run: `go build ./internal/session/`
Expected: Success

- [ ] **Step 4: Commit**

```bash
git add internal/session/session.go
git commit -m "feat(session): Create function for local and docker tmux sessions"
```

---

### Task 3: CLI command `aimux start`

**Files:**
- Create: `cmd/start.go`

- [ ] **Step 1: Create the start command**

```go
// cmd/start.go
package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"aimux/internal/session"
	"aimux/internal/tmux"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start <project-name>",
	Short: "Start a new Claude Code session for a project",
	Long:  "Creates a detached tmux session with claude running inside. Auto-generates session name (claude-<project>-<N>).",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]
		customName, _ := cmd.Flags().GetString("name")
		attach, _ := cmd.Flags().GetBool("attach")

		p, err := store.GetProject(projectName)
		if err != nil {
			return fmt.Errorf("project %q: %w", projectName, err)
		}

		sessionName, err := session.Create(p, customName)
		if err != nil {
			return err
		}

		fmt.Printf("Session %q started.\n", sessionName)

		if attach {
			var attachArgs []string
			if p.Type == "docker" && p.ContainerID != nil {
				attachArgs = tmux.DockerAttachArgs(*p.ContainerID, sessionName)
			} else {
				attachArgs = tmux.AttachArgs(sessionName)
			}
			c := exec.Command(attachArgs[0], attachArgs[1:]...)
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			return c.Run()
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
	startCmd.Flags().String("name", "", "Custom session name suffix (default: auto-increment)")
	startCmd.Flags().Bool("attach", false, "Attach to the session after creating it")
}
```

- [ ] **Step 2: Verify it compiles**

Run: `go build ./...`
Expected: Success

- [ ] **Step 3: Commit**

```bash
git add cmd/start.go
git commit -m "feat: aimux start command for creating claude sessions"
```

---

### Task 4: TUI — `n` hotkey on Projects tab

**Files:**
- Modify: `internal/tui/keys.go`
- Modify: `internal/tui/app.go`
- Modify: `internal/tui/projects.go`

- [ ] **Step 1: Add `NewSession` key binding and `infoMsg` type**

In `internal/tui/keys.go`, add to the `keyMap` struct:

```go
NewSession key.Binding
```

Add to the `keys` var:

```go
NewSession: key.NewBinding(key.WithKeys("n", "т"), key.WithHelp("n", "new session")),
```

In `internal/tui/app.go`, add the `infoMsg` type after the `errMsg` type:

```go
// infoMsg carries a success/info message to display in the status bar.
type infoMsg struct{ text string }
```

Add a handler in the `App.Update` switch (next to the `errMsg` case):

```go
case infoMsg:
	a.lastErr = msg.text
	return a, nil
```

Note: we reuse `lastErr` for simplicity. The status bar already renders it. For a info message, it will display the text directly (no "ERROR: " prefix needed — change the rendering).

Update the status bar rendering in `App.View()` — change from:

```go
if a.lastErr != "" {
	statusText = "ERROR: " + a.lastErr
```

to:

```go
if a.lastErr != "" {
	statusText = a.lastErr
```

And update the `errMsg` handler to prefix "ERROR: " when setting `lastErr`:

```go
case errMsg:
	a.lastErr = "ERROR: " + msg.err.Error()
```

- [ ] **Step 2: Add `n` key handler to projects.go**

In `projectsModel.Update`, add a new case inside the `switch` block (after the `keys.Setup` case):

```go
case key.Matches(msg, keys.NewSession):
	if m.cursor < len(m.projects) {
		return m.startSession()
	}
```

Add the `startSession` method:

```go
func (m projectsModel) startSession() (projectsModel, tea.Cmd) {
	if m.cursor >= len(m.projects) {
		return m, nil
	}
	p := m.projects[m.cursor]
	return m, func() tea.Msg {
		name, err := session.Create(p, "")
		if err != nil {
			return errMsg{err}
		}
		return infoMsg{text: fmt.Sprintf("Session %q started", name)}
	}
}
```

Add the import `"aimux/internal/session"` to the imports in `projects.go`.

- [ ] **Step 3: Update StatusHint**

Change `StatusHint` in `projects.go`:

```go
func (m projectsModel) StatusHint() string {
	return "↑↓ navigate | a add | n new session | d delete | s setup | ? help"
}
```

- [ ] **Step 4: Verify it compiles**

Run: `go build ./...`
Expected: Success

- [ ] **Step 5: Run all tests**

Run: `go test ./...`
Expected: All tests pass (no TUI tests to break, session tests pass)

- [ ] **Step 6: Commit**

```bash
git add internal/tui/keys.go internal/tui/app.go internal/tui/projects.go
git commit -m "feat(tui): n hotkey on Projects tab to start new claude session"
```

---

### Task 5: Update CLAUDE.md

**Files:**
- Modify: `.claude/CLAUDE.md`

- [ ] **Step 1: Add `aimux start` to the developer guide**

Add after the Build & Test section in `.claude/CLAUDE.md`:

```markdown
## Session Management

```bash
aimux start <project>              # create detached tmux session with claude
aimux start <project> --attach     # create and attach
aimux start <project> --name fix1  # custom session name suffix
```

TUI: `n` on Projects tab creates a session for the selected project.

Sessions are named `claude-<project>-<N>` (auto-incremented).
```

- [ ] **Step 2: Commit**

```bash
git add .claude/CLAUDE.md
git commit -m "docs: add session management to CLAUDE.md"
```
