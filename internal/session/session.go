package session

import (
	"fmt"
	"os/exec"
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
			return "", fmt.Errorf("create tmux session: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		cmd = exec.Command("tmux", "send-keys", "-t", sessionName, "claude", "Enter")
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", fmt.Errorf("start claude: %w (%s)", err, strings.TrimSpace(string(out)))
		}
	}

	return sessionName, nil
}
