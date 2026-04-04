package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"aimux/internal/db"

	"github.com/spf13/cobra"
)

var todoCmd = &cobra.Command{
	Use:   "todo",
	Short: "Manage TODO tasks",
}

var todoAddCmd = &cobra.Command{
	Use:   "add [text]",
	Short: "Add a new TODO",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		priority, _ := cmd.Flags().GetString("priority")
		switch priority {
		case "low", "medium", "high":
			// valid
		default:
			return fmt.Errorf("invalid priority %q: must be low, medium, or high", priority)
		}
		tagsStr, _ := cmd.Flags().GetString("tag")
		projectName, _ := cmd.Flags().GetString("project")

		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		todo := db.Todo{
			Text:     args[0],
			Priority: priority,
		}

		if tagsStr != "" {
			todo.Tags = strings.Split(tagsStr, ",")
		}

		if projectName != "" {
			p, err := store.GetProject(projectName)
			if err != nil {
				return fmt.Errorf("project %q: %w", projectName, err)
			}
			todo.ProjectID = &p.ID
		}

		created, err := store.CreateTodo(todo)
		if err != nil {
			return err
		}
		fmt.Printf("Todo #%d created\n", created.ID)
		return nil
	},
}

var todoListCmd = &cobra.Command{
	Use:   "list",
	Short: "List TODOs",
	RunE: func(cmd *cobra.Command, args []string) error {
		projectName, _ := cmd.Flags().GetString("project")
		status, _ := cmd.Flags().GetString("status")

		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		filter := db.TodoFilter{}
		if projectName != "" {
			p, err := store.GetProject(projectName)
			if err != nil {
				return err
			}
			filter.ProjectID = &p.ID
		}
		if status != "" {
			switch status {
			case "todo", "in_progress", "done":
				filter.Status = &status
			default:
				return fmt.Errorf("invalid status %q: must be todo, in_progress, or done", status)
			}
		}

		todos, err := store.ListTodos(filter)
		if err != nil {
			return err
		}
		if len(todos) == 0 {
			fmt.Println("No TODOs found.")
			return nil
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		_, _ = fmt.Fprintln(w, "ID\tPRIORITY\tSTATUS\tTEXT\tPROJECT\tTAGS")
		for _, t := range todos {
			proj := "—"
			if t.ProjectName != "" {
				proj = t.ProjectName
			}
			tags := "—"
			if len(t.Tags) > 0 {
				tags = strings.Join(t.Tags, ", ")
			}
			_, _ = fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", t.ID, t.Priority, t.Status, t.Text, proj, tags)
		}
		return w.Flush()
	},
}

var todoDoneCmd = &cobra.Command{
	Use:   "done [id]",
	Short: "Mark a TODO as done",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid id: %s", args[0])
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		if _, err := store.MarkTodoDone(id); err != nil {
			return err
		}
		fmt.Printf("Todo #%d marked as done\n", id)
		return nil
	},
}

var todoDeleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Delete a TODO",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid id: %s", args[0])
		}

		store, err := openStore()
		if err != nil {
			return err
		}
		defer func() { _ = store.Close() }()

		if err := store.DeleteTodo(id); err != nil {
			return err
		}
		fmt.Printf("Todo #%d deleted\n", id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(todoCmd)
	todoCmd.AddCommand(todoAddCmd, todoListCmd, todoDoneCmd, todoDeleteCmd)

	todoAddCmd.Flags().String("priority", "medium", "Priority: low, medium, high")
	todoAddCmd.Flags().String("tag", "", "Comma-separated tags")
	todoAddCmd.Flags().String("project", "", "Project name")

	todoListCmd.Flags().String("project", "", "Filter by project name")
	todoListCmd.Flags().String("status", "", "Filter by status: todo, in_progress, done")
}
