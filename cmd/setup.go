// cmd/setup.go
package cmd

import (
	"aimux/internal/setup"

	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup [container-name]",
	Short: "Set up aimux in a container or locally",
	Long:  "Installs tmux, copies aimux binary, and configures Claude Code hooks in the project's .claude/ directory.",
	RunE: func(cmd *cobra.Command, args []string) error {
		local, _ := cmd.Flags().GetBool("local")
		workDir, _ := cmd.Flags().GetString("work-dir")

		if local {
			return setup.Local(workDir)
		}

		if len(args) == 0 {
			return cmd.Help()
		}

		return setup.Container(args[0], workDir)
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
	setupCmd.Flags().Bool("local", false, "Set up local environment instead of a container")
	setupCmd.Flags().String("work-dir", ".", "Project working directory (hooks written to <work-dir>/.claude/)")
}
