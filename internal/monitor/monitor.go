// internal/monitor/monitor.go
package monitor

import (
	"encoding/json"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"aimux/internal/db"
	"aimux/internal/docker"
	"aimux/internal/tmux"
)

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

const activeThreshold = 2 * time.Second

// InferState applies the state inference logic from the spec:
// If last event was tool_use and >2 sec ago, infer "active" (Claude is thinking/generating).
func InferState(s SessionStatus) string {
	if s.State == "tool_executing" && time.Since(s.Timestamp) > activeThreshold {
		return "active"
	}
	return s.State
}

// ReadStatusDir reads all .json status files from a local directory.
func ReadStatusDir(dir string) ([]SessionStatus, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var statuses []SessionStatus
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var s SessionStatus
		if err := json.Unmarshal(data, &s); err != nil {
			continue
		}
		s.State = InferState(s)
		statuses = append(statuses, s)
	}
	return statuses, nil
}

// ReadContainerStatusDir reads status files from inside a Docker container.
func ReadContainerStatusDir(container, dir string) ([]SessionStatus, error) {
	// List files in the status directory
	out, err := docker.Exec(container, "ls", dir)
	if err != nil {
		return nil, nil // directory might not exist yet
	}

	var statuses []SessionStatus
	for _, name := range strings.Split(strings.TrimSpace(out), "\n") {
		if !strings.HasSuffix(name, ".json") || name == "" {
			continue
		}
		data, err := docker.ReadFile(container, path.Join(dir, name))
		if err != nil {
			continue
		}
		var s SessionStatus
		if err := json.Unmarshal([]byte(data), &s); err != nil {
			continue
		}
		s.State = InferState(s)
		statuses = append(statuses, s)
	}
	return statuses, nil
}

// PollAll gathers session statuses from all registered projects.
// Also discovers tmux sessions that may not have status files yet.
func PollAll(projects []db.Project) ([]SessionStatus, error) {
	var all []SessionStatus
	var errs []error
	seen := make(map[string]bool) // global dedup across projects

	for _, p := range projects {
		var statuses []SessionStatus
		var sessions []tmux.Session

		switch p.Type {
		case "docker":
			if p.ContainerID == nil || !docker.IsAvailable(*p.ContainerID) {
				continue
			}
			var err error
			statuses, err = ReadContainerStatusDir(*p.ContainerID, p.StatusDir)
			if err != nil {
				errs = append(errs, err)
			}
			sessions, err = tmux.ListInContainer(*p.ContainerID)
			if err != nil {
				errs = append(errs, err)
			}
		case "local":
			var err error
			statuses, err = ReadStatusDir(p.StatusDir)
			if err != nil {
				errs = append(errs, err)
			}
			sessions, err = tmux.ListLocal()
			if err != nil {
				errs = append(errs, err)
			}
		}

		// Index statuses by session name
		statusMap := make(map[string]SessionStatus)
		for _, s := range statuses {
			s.ProjectName = p.Name
			s.ProjectType = p.Type
			statusMap[s.SessionName] = s
		}

		// Add tmux sessions that have no status file (newly started, hooks not fired yet)
		for _, sess := range sessions {
			if _, exists := statusMap[sess.Name]; !exists {
				statusMap[sess.Name] = SessionStatus{
					SessionName: sess.Name,
					State:       "active",
					ProjectName: p.Name,
					ProjectType: p.Type,
				}
			}
		}

		for _, s := range statusMap {
			if !seen[s.SessionName] {
				seen[s.SessionName] = true
				all = append(all, s)
			}
		}
	}

	return all, errors.Join(errs...)
}
