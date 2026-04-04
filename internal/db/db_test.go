package db

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCreatesDBAndRunsMigrations(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer func() { _ = store.Close() }()

	// Verify file was created
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Fatal("database file was not created")
	}

	// Verify tables exist by querying them
	var count int
	err = store.db.QueryRow("SELECT count(*) FROM projects").Scan(&count)
	if err != nil {
		t.Fatalf("projects table does not exist: %v", err)
	}

	err = store.db.QueryRow("SELECT count(*) FROM todos").Scan(&count)
	if err != nil {
		t.Fatalf("todos table does not exist: %v", err)
	}
}
