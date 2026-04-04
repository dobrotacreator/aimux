package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"aimux/internal/db"

	"github.com/spf13/cobra"
)

var projectCmd = &cobra.Command{
	Use:   "project",
	Short: "Manage registered projects",
}

var projectAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Register a project",
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		ptype, _ := cmd.Flags().GetString("type")
		switch ptype {
		case "docker", "local":
			// valid
		default:
			return fmt.Errorf("invalid type %q: must be docker or local", ptype)
		}
		container, _ := cmd.Flags().GetString("container")
		if ptype == "docker" && container == "" {
			return fmt.Errorf("--container is required when type is docker")
		}
		workDir, _ := cmd.Flags().GetString("work-dir")
		statusDir, _ := cmd.Flags().GetString("status-dir")

		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		p := db.Project{
			Name:      name,
			Type:      ptype,
			WorkDir:   workDir,
			StatusDir: statusDir,
		}
		if container != "" {
			p.ContainerID = &container
		}

		created, err := store.CreateProject(p)
		if err != nil {
			return err
		}
		fmt.Printf("Project %q registered (id=%d)\n", created.Name, created.ID)
		return nil
	},
}

var projectListCmd = &cobra.Command{
	Use:   "list",
	Short: "List registered projects",
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		projects, err := store.ListProjects()
		if err != nil {
			return err
		}
		if len(projects) == 0 {
			fmt.Println("No projects registered. Use 'aimux project add' to register one.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		_, _ = fmt.Fprintln(w, "NAME\tTYPE\tCONTAINER\tWORK DIR")
		for _, p := range projects {
			ctr := "—"
			if p.ContainerID != nil {
				ctr = *p.ContainerID
			}
			_, _ = fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", p.Name, p.Type, ctr, p.WorkDir)
		}
		return w.Flush()
	},
}

var projectRemoveCmd = &cobra.Command{
	Use:   "remove [name]",
	Short: "Unregister a project",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		if err := store.RemoveProject(args[0]); err != nil {
			return err
		}
		fmt.Printf("Project %q removed\n", args[0])
		return nil
	},
}

func openStore() (*db.Store, error) {
	path, err := db.DefaultDBPath()
	if err != nil {
		return nil, err
	}
	return db.Open(path)
}

func init() {
	rootCmd.AddCommand(projectCmd)
	projectCmd.AddCommand(projectAddCmd, projectListCmd, projectRemoveCmd)

	projectAddCmd.Flags().String("name", "", "Project display name (required)")
	projectAddCmd.Flags().String("type", "docker", "Project type: docker or local")
	projectAddCmd.Flags().String("container", "", "Docker container name or ID")
	projectAddCmd.Flags().String("work-dir", "/workspace", "Working directory inside container/host")
	projectAddCmd.Flags().String("status-dir", "/tmp/claude-status", "Status files directory")
	_ = projectAddCmd.MarkFlagRequired("name")
}
