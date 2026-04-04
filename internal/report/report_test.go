package report

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"aimux/internal/status"
)

func TestWriteStatus(t *testing.T) {
	dir := t.TempDir()

	err := WriteStatus(dir, "claude-1", Event{
		Type:     "tool_use",
		ToolName: "Bash",
	})
	if err != nil {
		t.Fatalf("WriteStatus: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "claude-1.json"))
	if err != nil {
		t.Fatalf("read status file: %v", err)
	}

	var s status.SessionStatus
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatalf("parse status: %v", err)
	}

	if s.SessionName != "claude-1" {
		t.Fatalf("expected session 'claude-1', got %q", s.SessionName)
	}
	if s.State != "tool_executing" {
		t.Fatalf("expected state 'tool_executing', got %q", s.State)
	}
	if s.LastAction != "Bash" {
		t.Fatalf("expected last_action 'Bash', got %q", s.LastAction)
	}
}

func TestWriteStatusNotification(t *testing.T) {
	dir := t.TempDir()

	err := WriteStatus(dir, "claude-1", Event{Type: "notification"})
	if err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "claude-1.json"))
	var s status.SessionStatus
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}

	if s.State != "waiting_for_input" {
		t.Fatalf("expected 'waiting_for_input', got %q", s.State)
	}
}

func TestWriteStatusStop(t *testing.T) {
	dir := t.TempDir()

	if err := WriteStatus(dir, "claude-1", Event{Type: "tool_use", ToolName: "Edit"}); err != nil {
		t.Fatal(err)
	}
	if err := WriteStatus(dir, "claude-1", Event{Type: "stop"}); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "claude-1.json"))
	var s status.SessionStatus
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}

	if s.State != "stopped" {
		t.Fatalf("expected 'stopped', got %q", s.State)
	}
}

func TestWriteStatusPreservesExistingFields(t *testing.T) {
	dir := t.TempDir()

	// First write
	if err := WriteStatus(dir, "claude-1", Event{Type: "tool_use", ToolName: "Bash"}); err != nil {
		t.Fatal(err)
	}
	// Second write
	if err := WriteStatus(dir, "claude-1", Event{Type: "tool_use", ToolName: "Edit"}); err != nil {
		t.Fatal(err)
	}

	data, _ := os.ReadFile(filepath.Join(dir, "claude-1.json"))
	var s status.SessionStatus
	if err := json.Unmarshal(data, &s); err != nil {
		t.Fatal(err)
	}

	if s.LastAction != "Edit" {
		t.Fatalf("expected last_action 'Edit', got %q", s.LastAction)
	}
}

func TestAtomicWrite(t *testing.T) {
	dir := t.TempDir()

	// Write should not leave temp files behind
	if err := WriteStatus(dir, "claude-1", Event{Type: "tool_use", ToolName: "Bash"}); err != nil {
		t.Fatal(err)
	}

	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("expected 1 file, got %d", len(entries))
	}
	if entries[0].Name() != "claude-1.json" {
		t.Fatalf("unexpected file: %s", entries[0].Name())
	}
}
