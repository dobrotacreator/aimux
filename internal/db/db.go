package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when a requested resource doesn't exist.
var ErrNotFound = errors.New("not found")

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath+"?_pragma=journal_mode(wal)&_pragma=foreign_keys(on)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin migration: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.Exec(`
		CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			type TEXT NOT NULL CHECK(type IN ('docker', 'local')),
			container_id TEXT,
			work_dir TEXT NOT NULL,
			status_dir TEXT NOT NULL DEFAULT '/tmp/claude-status',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("create projects table: %w", err)
	}

	_, err = tx.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			text TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'todo' CHECK(status IN ('todo', 'in_progress', 'done')),
			priority TEXT NOT NULL DEFAULT 'medium' CHECK(priority IN ('low', 'medium', 'high')),
			tags TEXT NOT NULL DEFAULT '[]',
			project_id INTEGER REFERENCES projects(id) ON DELETE SET NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("create todos table: %w", err)
	}

	_, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_todos_project_id ON todos(project_id)`)
	if err != nil {
		return fmt.Errorf("create index: %w", err)
	}

	_, err = tx.Exec(`
		CREATE TABLE IF NOT EXISTS tags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		)
	`)
	if err != nil {
		return fmt.Errorf("create tags table: %w", err)
	}

	_, err = tx.Exec(`
		CREATE TABLE IF NOT EXISTS todo_tags (
			todo_id INTEGER NOT NULL REFERENCES todos(id) ON DELETE CASCADE,
			tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
			PRIMARY KEY (todo_id, tag_id)
		)
	`)
	if err != nil {
		return fmt.Errorf("create todo_tags table: %w", err)
	}

	_, err = tx.Exec(`CREATE INDEX IF NOT EXISTS idx_todo_tags_tag_id ON todo_tags(tag_id)`)
	if err != nil {
		return fmt.Errorf("create todo_tags index: %w", err)
	}

	// Migrate existing JSON tags to normalized tables (only runs if tags column still has data)
	_, err = tx.Exec(`
		INSERT OR IGNORE INTO tags (name)
		SELECT DISTINCT value FROM todos, json_each(todos.tags)
		WHERE todos.tags != '[]'
	`)
	if err != nil {
		return fmt.Errorf("migrate tags data: %w", err)
	}

	_, err = tx.Exec(`
		INSERT OR IGNORE INTO todo_tags (todo_id, tag_id)
		SELECT todos.id, tags.id
		FROM todos, json_each(todos.tags) AS je
		JOIN tags ON tags.name = je.value
		WHERE todos.tags != '[]'
	`)
	if err != nil {
		return fmt.Errorf("migrate todo_tags data: %w", err)
	}

	return tx.Commit()
}

// DefaultDBPath returns ~/.aimux/aimux.db
func DefaultDBPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".aimux", "aimux.db"), nil
}
