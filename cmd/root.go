// cmd/root.go
package cmd

import (
	"fmt"

	"aimux/internal/db"
	"aimux/internal/tui"

	"github.com/spf13/cobra"
)

var version = "dev"

// store is the package-level DB handle, opened by PersistentPreRunE and
// closed by PersistentPostRunE for all commands that need it.
var store *db.Store

var rootCmd = &cobra.Command{
	Use:           "aimux",
	Short:         "AI Session Multiplexer — monitor Claude Code sessions",
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Commands that don't touch the database skip store initialization.
		switch cmd.Name() {
		case "version", "report", "setup":
			return nil
		}
		var err error
		store, err = openStore()
		return err
	},
	PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
		if store != nil {
			return store.Close()
		}
		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return tui.Run(store)
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("aimux", version)
	},
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
