package tmux

import (
	"os/exec"
	"strings"
)

const SessionPrefix = "claude-"

type Session struct {
	Name string
}

// ParseListSessions parses `tmux list-sessions` output.
// Returns only sessions matching the claude- prefix.
func ParseListSessions(output string) []Session {
	var sessions []Session
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if line == "" {
			continue
		}
		name, _, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		if strings.HasPrefix(name, SessionPrefix) {
			sessions = append(sessions, Session{Name: name})
		}
	}
	return sessions
}

// ListLocal lists claude tmux sessions on the local machine.
func ListLocal() ([]Session, error) {
	out, err := exec.Command("tmux", "list-sessions").CombinedOutput()
	if err != nil {
		// tmux returns error if no server running — that's fine, 0 sessions
		if strings.Contains(string(out), "no server running") || strings.Contains(string(out), "no current client") {
			return nil, nil
		}
		return nil, err
	}
	return ParseListSessions(string(out)), nil
}

// ListInContainer lists claude tmux sessions inside a Docker container.
func ListInContainer(container string) ([]Session, error) {
	out, err := exec.Command("docker", "exec", container, "tmux", "list-sessions").CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "no server running") || strings.Contains(string(out), "no current client") {
			return nil, nil
		}
		return nil, err
	}
	return ParseListSessions(string(out)), nil
}

// AttachArgs returns the command args to attach to a local tmux session.
func AttachArgs(session string) []string {
	return []string{"tmux", "attach", "-d", "-t", session}
}

// DockerAttachArgs returns the command args to attach to a tmux session inside a container.
func DockerAttachArgs(container, session string) []string {
	return []string{"docker", "exec", "-it", container, "tmux", "attach", "-d", "-t", session}
}

// CurrentSession returns the name of the current tmux session (used by `aimux report`).
func CurrentSession() (string, error) {
	out, err := exec.Command("tmux", "display-message", "-p", "#S").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
