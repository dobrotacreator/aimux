package db

import (
	"errors"
	"path/filepath"
	"testing"
)

func openTestDB(t *testing.T) *Store {
	t.Helper()
	store, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestCreateProject(t *testing.T) {
	store := openTestDB(t)

	p := Project{
		Name:        "my-api",
		Type:        "docker",
		ContainerID: strPtr("my-api-container"),
		WorkDir:     "/workspace",
		StatusDir:   "/tmp/claude-status",
	}

	created, err := store.CreateProject(p)
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if created.Name != "my-api" {
		t.Fatalf("expected name 'my-api', got %q", created.Name)
	}
}

func TestCreateProjectDuplicateName(t *testing.T) {
	store := openTestDB(t)

	p := Project{Name: "dup", Type: "local", WorkDir: "/home"}
	if _, err := store.CreateProject(p); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateProject(p); err == nil {
		t.Fatal("expected error on duplicate name")
	}
}

func TestListProjects(t *testing.T) {
	store := openTestDB(t)

	if _, err := store.CreateProject(Project{Name: "a", Type: "local", WorkDir: "/a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateProject(Project{Name: "b", Type: "docker", ContainerID: strPtr("ctr"), WorkDir: "/b"}); err != nil {
		t.Fatal(err)
	}

	projects, err := store.ListProjects()
	if err != nil {
		t.Fatalf("ListProjects: %v", err)
	}
	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(projects))
	}
}

func TestRemoveProject(t *testing.T) {
	store := openTestDB(t)

	p, _ := store.CreateProject(Project{Name: "rm-me", Type: "local", WorkDir: "/x"})
	if err := store.RemoveProject(p.Name); err != nil {
		t.Fatalf("RemoveProject: %v", err)
	}

	projects, _ := store.ListProjects()
	if len(projects) != 0 {
		t.Fatal("expected 0 projects after removal")
	}
}

func TestRemoveProjectNotFound(t *testing.T) {
	store := openTestDB(t)
	err := store.RemoveProject("nonexistent")
	if err == nil {
		t.Fatal("expected error removing nonexistent project")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got: %v", err)
	}
}

func strPtr(s string) *string { return &s }
