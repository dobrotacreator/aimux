package report

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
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

	tmpPath := filePath + ".tmp." + strconv.Itoa(rand.Int())
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpPath, filePath)
}
