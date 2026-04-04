// cmd/root.go
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "aimux",
	Short: "AI Session Multiplexer — monitor Claude Code sessions",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("aimux TUI — coming soon")
		return nil
	},
}

func Execute() error {
	return rootCmd.Execute()
}
