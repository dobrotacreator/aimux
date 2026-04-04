package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"aimux/internal/report"
	"aimux/internal/status"
	"aimux/internal/tmux"

	"github.com/spf13/cobra"
)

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

		// Determine session name: env var first, then tmux session name
		sessionName := os.Getenv("CLAUDE_SESSION_ID")
		if sessionName == "" {
			var err error
			sessionName, err = tmux.CurrentSession()
			if err != nil {
				return fmt.Errorf("cannot determine session: set CLAUDE_SESSION_ID or run inside tmux")
			}
		}

		return report.WriteStatus(statusDir, sessionName, report.Event{
			Type:     event,
			ToolName: toolName,
		})
	},
}

func init() {
	rootCmd.AddCommand(reportCmd)

	reportCmd.Flags().String("event", "", "Event type: tool_use, notification, stop")
	reportCmd.Flags().String("tool", "", "Tool name (for tool_use events)")
	reportCmd.Flags().String("status-dir", status.DefaultStatusDir, "Status files directory")
	_ = reportCmd.MarkFlagRequired("event")
}
