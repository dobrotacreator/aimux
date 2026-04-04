// cmd/setup.go
package cmd

import (
	"aimux/internal/setup"

	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup [container-name]",
	Short: "Set up aimux in a container or locally",
	Long:  "Installs tmux, copies aimux binary, and configures Claude Code hooks.",
	RunE: func(cmd *cobra.Command, args []string) error {
		local, _ := cmd.Flags().GetBool("local")

		if local {
			return setup.Local()
		}

		if len(args) == 0 {
			return cmd.Help()
		}

		return setup.Container(args[0])
	},
}

func init() {
	rootCmd.AddCommand(setupCmd)
	setupCmd.Flags().Bool("local", false, "Set up local environment instead of a container")
}
