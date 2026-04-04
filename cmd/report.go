package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"aimux/internal/report"
	"aimux/internal/status"
	"aimux/internal/tmux"

	"github.com/spf13/cobra"
)

// hookInput is the JSON that Claude Code pipes to hook commands via stdin.
type hookInput struct {
	SessionID string        `json:"session_id"`
	ToolName  string        `json:"tool_name"`
	ToolInput hookToolInput `json:"tool_input"`
}

// hookToolInput captures the tool_input payload from Claude Code hooks.
// For TodoWrite, it contains a todos array.
type hookToolInput struct {
	Todos []hookTodo `json:"todos"`
}

type hookTodo struct {
	Content string `json:"content"`
	Status  string `json:"status"` // "pending", "in_progress", "completed"
}

var reportCmd = &cobra.Command{
	Use:    "report",
	Short:  "Report session status (called by Claude Code hooks)",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		event, _ := cmd.Flags().GetString("event")
		switch event {
		case "tool_use", "notification", "stop":
			// valid
		default:
			return fmt.Errorf("invalid event %q: must be tool_use, notification, or stop", event)
		}
		toolName, _ := cmd.Flags().GetString("tool")
		statusDir, _ := cmd.Flags().GetString("status-dir")
		if !filepath.IsAbs(statusDir) {
			return fmt.Errorf("--status-dir must be an absolute path, got %q", statusDir)
		}

		// Read hook input from stdin (Claude Code pipes JSON to hooks)
		var input hookInput
		if stat, err := os.Stdin.Stat(); err == nil && (stat.Mode()&os.ModeCharDevice) == 0 {
			_ = json.NewDecoder(os.Stdin).Decode(&input)
		}

		// Tool name: flag > stdin
		if toolName == "" {
			toolName = input.ToolName
		}

		// Session name: tmux first (needed for attach), stdin session_id as fallback
		sessionName, _ := tmux.CurrentSession()
		if sessionName == "" {
			sessionName = input.SessionID
		}
		if sessionName == "" {
			return fmt.Errorf("cannot determine session: not inside tmux and no session_id in hook input")
		}

		ev := report.Event{
			Type:     event,
			ToolName: toolName,
		}

		// Parse task data from TodoWrite tool input
		if toolName == "TodoWrite" && len(input.ToolInput.Todos) > 0 {
			ev.Tasks = buildTasksInfo(input.ToolInput.Todos)
		}

		return report.WriteStatus(statusDir, sessionName, ev)
	},
}

// buildTasksInfo converts Claude Code's TodoWrite todos into a TasksInfo summary.
func buildTasksInfo(todos []hookTodo) *status.TasksInfo {
	info := &status.TasksInfo{Total: len(todos)}
	for _, t := range todos {
		switch t.Status {
		case "completed":
			info.Completed++
		case "in_progress":
			info.InProgress++
		default:
			info.Pending++
		}
		info.Items = append(info.Items, status.TaskItem{
			Subject: t.Content,
			Status:  t.Status,
		})
	}
	return info
}

func init() {
	rootCmd.AddCommand(reportCmd)

	reportCmd.Flags().String("event", "", "Event type: tool_use, notification, stop")
	reportCmd.Flags().String("tool", "", "Tool name (for tool_use events)")
	reportCmd.Flags().String("status-dir", status.DefaultStatusDir, "Status files directory")
	_ = reportCmd.MarkFlagRequired("event")
}
