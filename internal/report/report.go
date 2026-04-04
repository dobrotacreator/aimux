package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Status struct {
	SessionName string     `json:"session_name"`
	State       string     `json:"state"`
	LastAction  string     `json:"last_action"`
	Timestamp   time.Time  `json:"timestamp"`
	Tasks       *TasksInfo `json:"tasks,omitempty"`
}

type TasksInfo struct {
	Total      int        `json:"total"`
	Completed  int        `json:"completed"`
	InProgress int        `json:"in_progress"`
	Pending    int        `json:"pending"`
	Items      []TaskItem `json:"items,omitempty"`
}

type TaskItem struct {
	Subject string `json:"subject"`
	Status  string `json:"status"`
}

type Event struct {
	Type     string // "tool_use", "notification", "stop"
	ToolName string // only for tool_use
}

// WriteStatus updates the status file for a session.
// Reads existing file if present, merges new event, writes atomically.
func WriteStatus(dir, sessionName string, e Event) error {
	// Sanitize session name to prevent path traversal
	if sessionName == "" || strings.ContainsAny(sessionName, "/\\") || strings.Contains(sessionName, "..") {
		return fmt.Errorf("invalid session name %q", sessionName)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create status dir: %w", err)
	}

	filePath := filepath.Join(dir, sessionName+".json")

	// Read existing status
	s := Status{SessionName: sessionName}
	if data, err := os.ReadFile(filePath); err == nil {
		_ = json.Unmarshal(data, &s)
	}

	// Apply event
	s.Timestamp = time.Now().UTC()
	switch e.Type {
	case "tool_use":
		s.State = "tool_executing"
		if e.ToolName != "" {
			s.LastAction = e.ToolName
		}
	case "notification":
		s.State = "waiting_for_input"
	case "stop":
		s.State = "stopped"
	}

	// Atomic write: write to temp, then rename
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}

	tmpFile, err := os.CreateTemp(dir, sessionName+".json.tmp.*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp file: %w", err)
	}
	return os.Rename(tmpPath, filePath)
}
