package db

import (
	"errors"
	"testing"
)

func TestCreateTodo(t *testing.T) {
	store := openTestDB(t)

	todo, err := store.CreateTodo(Todo{
		Text:     "Fix auth bug",
		Priority: "high",
		Tags:     []string{"backend", "urgent"},
	})
	if err != nil {
		t.Fatalf("CreateTodo: %v", err)
	}
	if todo.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if todo.Status != "todo" {
		t.Fatalf("expected status 'todo', got %q", todo.Status)
	}
}

func TestCreateTodoWithProject(t *testing.T) {
	store := openTestDB(t)

	p, _ := store.CreateProject(Project{Name: "api", Type: "local", WorkDir: "/w"})
	todo, err := store.CreateTodo(Todo{
		Text:      "Add tests",
		Priority:  "medium",
		ProjectID: &p.ID,
	})
	if err != nil {
		t.Fatalf("CreateTodo: %v", err)
	}
	if todo.ProjectID == nil || *todo.ProjectID != p.ID {
		t.Fatal("expected project_id to be set")
	}
}

func TestListTodos(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "b", Priority: "high"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "c", Priority: "medium"}); err != nil {
		t.Fatal(err)
	}

	todos, err := store.ListTodos(TodoFilter{})
	if err != nil {
		t.Fatalf("ListTodos: %v", err)
	}
	if len(todos) != 3 {
		t.Fatalf("expected 3 todos, got %d", len(todos))
	}
	// Should be sorted: high first, then medium, then low
	if todos[0].Priority != "high" {
		t.Fatalf("expected first todo priority 'high', got %q", todos[0].Priority)
	}
}

func TestListTodosFilterByProject(t *testing.T) {
	store := openTestDB(t)

	p, _ := store.CreateProject(Project{Name: "web", Type: "local", WorkDir: "/w"})
	if _, err := store.CreateTodo(Todo{Text: "global task", Priority: "low"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "project task", Priority: "low", ProjectID: &p.ID}); err != nil {
		t.Fatal(err)
	}

	todos, err := store.ListTodos(TodoFilter{ProjectID: &p.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 {
		t.Fatalf("expected 1 todo for project, got %d", len(todos))
	}
}

func TestListTodosFilterByStatus(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low"}); err != nil {
		t.Fatal(err)
	}
	t2, _ := store.CreateTodo(Todo{Text: "b", Priority: "low"})
	if _, err := store.CycleTodoStatus(t2.ID); err != nil { // todo -> in_progress
		t.Fatal(err)
	}

	todos, err := store.ListTodos(TodoFilter{Statuses: []string{"in_progress"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || todos[0].Text != "b" {
		t.Fatalf("expected 1 in_progress todo, got %d", len(todos))
	}
}

func TestListTags(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low", Tags: []string{"backend", "urgent"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "b", Priority: "low", Tags: []string{"frontend", "urgent"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "c", Priority: "low"}); err != nil {
		t.Fatal(err)
	}

	tags, err := store.ListTags()
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 3 {
		t.Fatalf("expected 3 tags, got %d: %v", len(tags), tags)
	}
}

func TestListTodosFilterByStatuses(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low", Status: "todo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "b", Priority: "low", Status: "in_progress"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "c", Priority: "low", Status: "done"}); err != nil {
		t.Fatal(err)
	}

	todos, err := store.ListTodos(TodoFilter{Statuses: []string{"todo", "in_progress"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 2 {
		t.Fatalf("expected 2 todos, got %d", len(todos))
	}
}

func TestListTodosFilterByTags(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "a", Priority: "low", Tags: []string{"backend", "urgent"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "b", Priority: "low", Tags: []string{"frontend"}}); err != nil {
		t.Fatal(err)
	}

	todos, err := store.ListTodos(TodoFilter{Tags: []string{"backend"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 1 || todos[0].Text != "a" {
		t.Fatalf("expected 1 todo with tag 'backend', got %d", len(todos))
	}
}

func TestCycleTodoStatus(t *testing.T) {
	store := openTestDB(t)

	todo, _ := store.CreateTodo(Todo{Text: "task", Priority: "low"})

	// todo -> in_progress
	updated, err := store.CycleTodoStatus(todo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "in_progress" {
		t.Fatalf("expected 'in_progress', got %q", updated.Status)
	}

	// in_progress -> done
	updated, err = store.CycleTodoStatus(todo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "done" {
		t.Fatalf("expected 'done', got %q", updated.Status)
	}

	// done -> todo
	updated, err = store.CycleTodoStatus(todo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "todo" {
		t.Fatalf("expected 'todo', got %q", updated.Status)
	}
}

func TestDeleteTodo(t *testing.T) {
	store := openTestDB(t)

	todo, _ := store.CreateTodo(Todo{Text: "rm", Priority: "low"})
	if err := store.DeleteTodo(todo.ID); err != nil {
		t.Fatal(err)
	}

	todos, _ := store.ListTodos(TodoFilter{})
	if len(todos) != 0 {
		t.Fatal("expected 0 todos after delete")
	}
}

func TestUpdateTodo(t *testing.T) {
	store := openTestDB(t)

	todo, _ := store.CreateTodo(Todo{Text: "old", Priority: "low"})
	todo.Text = "new"
	todo.Priority = "high"
	todo.Tags = []string{"updated"}

	updated, err := store.UpdateTodo(todo)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Text != "new" || updated.Priority != "high" {
		t.Fatal("update did not apply")
	}
}

func TestListTodosFilterBySearch(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateTodo(Todo{Text: "fix authentication bug", Priority: "high"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "write documentation", Priority: "low"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateTodo(Todo{Text: "fix authorization issue", Priority: "medium"}); err != nil {
		t.Fatal(err)
	}

	search := "fix"
	todos, err := store.ListTodos(TodoFilter{Search: &search})
	if err != nil {
		t.Fatal(err)
	}
	if len(todos) != 2 {
		t.Fatalf("expected 2 todos matching 'fix', got %d", len(todos))
	}
}

func TestMarkTodoDone(t *testing.T) {
	store := openTestDB(t)

	todo, _ := store.CreateTodo(Todo{Text: "task", Priority: "low"})
	updated, err := store.MarkTodoDone(todo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "done" {
		t.Fatalf("expected 'done', got %q", updated.Status)
	}
}

func TestMarkTodoDoneNotFound(t *testing.T) {
	store := openTestDB(t)
	_, err := store.MarkTodoDone(999)
	if err == nil {
		t.Fatal("expected error for nonexistent todo")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func TestDeleteTodoNotFound(t *testing.T) {
	store := openTestDB(t)
	err := store.DeleteTodo(999)
	if err == nil {
		t.Fatal("expected error for nonexistent todo")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func TestCycleTodoPriority(t *testing.T) {
	store := openTestDB(t)

	todo, _ := store.CreateTodo(Todo{Text: "task", Priority: "low"})

	// low → medium
	updated, err := store.CycleTodoPriority(todo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Priority != "medium" {
		t.Fatalf("expected 'medium', got %q", updated.Priority)
	}

	// medium → high
	updated, err = store.CycleTodoPriority(todo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Priority != "high" {
		t.Fatalf("expected 'high', got %q", updated.Priority)
	}

	// high → low
	updated, err = store.CycleTodoPriority(todo.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Priority != "low" {
		t.Fatalf("expected 'low', got %q", updated.Priority)
	}
}
