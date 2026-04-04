package status

import "time"

// DefaultStatusDir is the default directory for session status files.
const DefaultStatusDir = "/tmp/claude-status"

// SessionStatus represents the current state of a Claude Code session.
type SessionStatus struct {
	SessionName string     `json:"session_name"`
	State       string     `json:"state"`
	LastAction  string     `json:"last_action"`
	Timestamp   time.Time  `json:"timestamp"`
	Tasks       *TasksInfo `json:"tasks,omitempty"`
	// Set by monitor, not from status file:
	ProjectName string `json:"-"`
	ProjectType string `json:"-"`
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
