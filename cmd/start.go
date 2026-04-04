// cmd/start.go
package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"aimux/internal/session"
	"aimux/internal/tmux"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start <project-name>",
	Short: "Start a new Claude Code session for a project",
	Long:  "Creates a detached tmux session with claude running inside. Auto-generates session name (claude-<project>-<N>).",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName := args[0]
		customName, _ := cmd.Flags().GetString("name")
		attach, _ := cmd.Flags().GetBool("attach")

		p, err := store.GetProject(projectName)
		if err != nil {
			return fmt.Errorf("project %q: %w", projectName, err)
		}

		sessionName, err := session.Create(p, customName)
		if err != nil {
			return err
		}

		fmt.Printf("Session %q started.\n", sessionName)

		if attach {
			var attachArgs []string
			if p.Type == "docker" && p.ContainerID != nil {
				attachArgs = tmux.DockerAttachArgs(*p.ContainerID, sessionName)
			} else {
				attachArgs = tmux.AttachArgs(sessionName)
			}
			c := exec.Command(attachArgs[0], attachArgs[1:]...)
			c.Stdin = os.Stdin
			c.Stdout = os.Stdout
			c.Stderr = os.Stderr
			return c.Run()
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
	startCmd.Flags().String("name", "", "Custom session name suffix (default: auto-increment)")
	startCmd.Flags().Bool("attach", false, "Attach to the session after creating it")
}
