package tmux

import (
	"testing"
)

func TestParseListSessions(t *testing.T) {
	output := `claude-1: 1 windows (created Fri Apr  4 10:00:00 2026)
claude-2: 1 windows (created Fri Apr  4 10:05:00 2026)
other-session: 2 windows (created Fri Apr  4 09:00:00 2026)`

	sessions := ParseListSessions(output)
	if len(sessions) != 2 {
		t.Fatalf("expected 2 claude sessions, got %d", len(sessions))
	}
	if sessions[0].Name != "claude-1" {
		t.Fatalf("expected 'claude-1', got %q", sessions[0].Name)
	}
	if sessions[1].Name != "claude-2" {
		t.Fatalf("expected 'claude-2', got %q", sessions[1].Name)
	}
}

func TestParseListSessionsEmpty(t *testing.T) {
	sessions := ParseListSessions("")
	if len(sessions) != 0 {
		t.Fatalf("expected 0 sessions, got %d", len(sessions))
	}
}

func TestParseListSessionsNoClaudeSessions(t *testing.T) {
	output := `dev: 1 windows (created Fri Apr  4 10:00:00 2026)`
	sessions := ParseListSessions(output)
	if len(sessions) != 0 {
		t.Fatalf("expected 0 sessions, got %d", len(sessions))
	}
}

func TestAttachArgs(t *testing.T) {
	args := AttachArgs("claude-1")
	expected := []string{"tmux", "attach", "-d", "-t", "claude-1"}
	if len(args) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, args)
	}
	for i, a := range args {
		if a != expected[i] {
			t.Fatalf("arg[%d]: expected %q, got %q", i, expected[i], a)
		}
	}
}

func TestDockerAttachArgs(t *testing.T) {
	args := DockerAttachArgs("my-container", "claude-1")
	expected := []string{"docker", "exec", "-it", "my-container", "tmux", "attach", "-d", "-t", "claude-1"}
	if len(args) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, args)
	}
	for i, a := range args {
		if a != expected[i] {
			t.Fatalf("arg[%d]: expected %q, got %q", i, expected[i], a)
		}
	}
}
