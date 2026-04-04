// internal/monitor/monitor_test.go
package monitor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTestStatus(t *testing.T, dir, name, state, lastAction string, ts time.Time) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s := SessionStatus{
		SessionName: name,
		State:       state,
		LastAction:  lastAction,
		Timestamp:   ts,
	}
	data, _ := json.Marshal(s)
	if err := os.WriteFile(filepath.Join(dir, name+".json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadLocalStatuses(t *testing.T) {
	dir := t.TempDir()
	now := time.Now().UTC()

	writeTestStatus(t, dir, "claude-1", "tool_executing", "Bash", now)
	writeTestStatus(t, dir, "claude-2", "waiting_for_input", "", now)

	statuses, err := ReadStatusDir(dir)
	if err != nil {
		t.Fatalf("ReadStatusDir: %v", err)
	}
	if len(statuses) != 2 {
		t.Fatalf("expected 2 statuses, got %d", len(statuses))
	}
}

func TestReadStatusDirEmpty(t *testing.T) {
	dir := t.TempDir()
	statuses, err := ReadStatusDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 0 {
		t.Fatalf("expected 0 statuses, got %d", len(statuses))
	}
}

func TestReadStatusDirNotExist(t *testing.T) {
	statuses, err := ReadStatusDir("/nonexistent/path")
	if err != nil {
		t.Fatal(err)
	}
	if len(statuses) != 0 {
		t.Fatalf("expected 0 statuses, got %d", len(statuses))
	}
}

func TestInferActiveState(t *testing.T) {
	// If last event was tool_use and >2 sec ago, state should be inferred as "active"
	s := SessionStatus{
		State:     "tool_executing",
		Timestamp: time.Now().UTC().Add(-5 * time.Second),
	}

	inferred := InferState(s)
	if inferred != "active" {
		t.Fatalf("expected 'active', got %q", inferred)
	}
}

func TestInferStateRecentToolUse(t *testing.T) {
	// If tool_use was <2 sec ago, keep tool_executing
	s := SessionStatus{
		State:     "tool_executing",
		Timestamp: time.Now().UTC(),
	}

	inferred := InferState(s)
	if inferred != "tool_executing" {
		t.Fatalf("expected 'tool_executing', got %q", inferred)
	}
}

func TestInferStateWaitingStaysWaiting(t *testing.T) {
	s := SessionStatus{
		State:     "waiting_for_input",
		Timestamp: time.Now().UTC().Add(-30 * time.Second),
	}
	if InferState(s) != "waiting_for_input" {
		t.Fatal("waiting_for_input should not change")
	}
}
