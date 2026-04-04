// cmd/root.go
package cmd

import (
	"aimux/internal/tui"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "aimux",
	Short: "AI Session Multiplexer — monitor Claude Code sessions",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		return tui.Run(store)
	},
}

func Execute() error {
	return rootCmd.Execute()
}
