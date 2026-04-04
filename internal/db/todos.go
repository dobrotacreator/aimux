package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Todo struct {
	ID          int64
	Text        string
	Status      string // "todo", "in_progress", "done"
	Priority    string // "low", "medium", "high"
	Tags        []string
	ProjectID   *int64
	ProjectName string // populated by joins in ListTodos
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TodoFilter struct {
	ProjectID *int64
	Statuses  []string // empty = all, non-empty = only these statuses
	Priority  *string
	Search    *string
	Tags      []string // empty = all, non-empty = must have ALL these tags
}

func (s *Store) CreateTodo(t Todo) (Todo, error) {
	if t.Status == "" {
		t.Status = "todo"
	}
	if t.Priority == "" {
		t.Priority = "medium"
	}
	if t.Tags == nil {
		t.Tags = []string{}
	}

	tx, err := s.db.Begin()
	if err != nil {
		return Todo{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`INSERT INTO todos (text, status, priority, tags, project_id) VALUES (?, ?, ?, '[]', ?)`,
		t.Text, t.Status, t.Priority, t.ProjectID,
	)
	if err != nil {
		return Todo{}, fmt.Errorf("insert todo: %w", err)
	}
	t.ID, _ = res.LastInsertId()

	if err := s.setTodoTags(tx, t.ID, t.Tags); err != nil {
		return Todo{}, err
	}

	if err := tx.Commit(); err != nil {
		return Todo{}, fmt.Errorf("commit: %w", err)
	}
	return t, nil
}

func (s *Store) setTodoTags(tx *sql.Tx, todoID int64, tags []string) error {
	if _, err := tx.Exec(`DELETE FROM todo_tags WHERE todo_id = ?`, todoID); err != nil {
		return fmt.Errorf("clear tags: %w", err)
	}

	for _, tagName := range tags {
		tagName = strings.TrimSpace(tagName)
		if tagName == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT OR IGNORE INTO tags (name) VALUES (?)`, tagName); err != nil {
			return fmt.Errorf("insert tag %q: %w", tagName, err)
		}
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO todo_tags (todo_id, tag_id) SELECT ?, id FROM tags WHERE name = ?`,
			todoID, tagName,
		); err != nil {
			return fmt.Errorf("link tag %q: %w", tagName, err)
		}
	}
	return nil
}

func (s *Store) ListTodos(f TodoFilter) ([]Todo, error) {
	query := `SELECT t.id, t.text, t.status, t.priority,
		COALESCE((SELECT GROUP_CONCAT(tg.name, ',') FROM todo_tags tt JOIN tags tg ON tt.tag_id = tg.id WHERE tt.todo_id = t.id), ''),
		t.project_id, COALESCE(p.name, ''), t.created_at, t.updated_at
		FROM todos t LEFT JOIN projects p ON t.project_id = p.id`

	var conditions []string
	var args []any

	if f.ProjectID != nil {
		conditions = append(conditions, "t.project_id = ?")
		args = append(args, *f.ProjectID)
	}
	if len(f.Statuses) > 0 {
		placeholders := make([]string, len(f.Statuses))
		for i, s := range f.Statuses {
			placeholders[i] = "?"
			args = append(args, s)
		}
		conditions = append(conditions, "t.status IN ("+strings.Join(placeholders, ",")+")")
	}
	if f.Priority != nil {
		conditions = append(conditions, "t.priority = ?")
		args = append(args, *f.Priority)
	}
	if f.Search != nil {
		conditions = append(conditions, `t.text LIKE ? ESCAPE '\'`)
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(*f.Search)
		args = append(args, "%"+escaped+"%")
	}
	if len(f.Tags) > 0 {
		for _, tag := range f.Tags {
			conditions = append(conditions, `EXISTS (
				SELECT 1 FROM todo_tags tt JOIN tags tg ON tt.tag_id = tg.id
				WHERE tt.todo_id = t.id AND tg.name = ?)`)
			args = append(args, tag)
		}
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Sort: priority (high > medium > low), then status (todo > in_progress > done), then date
	query += ` ORDER BY
		CASE t.priority WHEN 'high' THEN 0 WHEN 'medium' THEN 1 WHEN 'low' THEN 2 END,
		CASE t.status WHEN 'todo' THEN 0 WHEN 'in_progress' THEN 1 WHEN 'done' THEN 2 END,
		t.created_at DESC`

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var todos []Todo
	for rows.Next() {
		var t Todo
		var tagsStr string
		if err := rows.Scan(&t.ID, &t.Text, &t.Status, &t.Priority, &tagsStr, &t.ProjectID, &t.ProjectName, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("list todos: %w", err)
		}
		if tagsStr != "" {
			t.Tags = strings.Split(tagsStr, ",")
		} else {
			t.Tags = []string{}
		}
		todos = append(todos, t)
	}
	return todos, rows.Err()
}

func (s *Store) CycleTodoStatus(id int64) (Todo, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Todo{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var current string
	if err := tx.QueryRow(`SELECT status FROM todos WHERE id = ?`, id).Scan(&current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Todo{}, fmt.Errorf("todo %d: %w", id, ErrNotFound)
		}
		return Todo{}, fmt.Errorf("cycle todo %d status: %w", id, err)
	}

	next := map[string]string{
		"todo":        "in_progress",
		"in_progress": "done",
		"done":        "todo",
	}[current]

	_, err = tx.Exec(`UPDATE todos SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, next, id)
	if err != nil {
		return Todo{}, fmt.Errorf("update todo status: %w", err)
	}

	// Read the result inside the transaction
	var t Todo
	var tagsStr string
	err = tx.QueryRow(`
		SELECT t.id, t.text, t.status, t.priority,
			COALESCE((SELECT GROUP_CONCAT(tg.name, ',') FROM todo_tags tt JOIN tags tg ON tt.tag_id = tg.id WHERE tt.todo_id = t.id), ''),
			t.project_id, t.created_at, t.updated_at
		FROM todos t WHERE t.id = ?`, id,
	).Scan(&t.ID, &t.Text, &t.Status, &t.Priority, &tagsStr, &t.ProjectID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return Todo{}, fmt.Errorf("read updated todo: %w", err)
	}
	if tagsStr != "" {
		t.Tags = strings.Split(tagsStr, ",")
	} else {
		t.Tags = []string{}
	}

	if err := tx.Commit(); err != nil {
		return Todo{}, fmt.Errorf("commit: %w", err)
	}

	return t, nil
}

// CycleTodoPriority cycles a todo's priority: low → medium → high → low.
func (s *Store) CycleTodoPriority(id int64) (Todo, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Todo{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var current string
	if err := tx.QueryRow(`SELECT priority FROM todos WHERE id = ?`, id).Scan(&current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Todo{}, fmt.Errorf("todo %d: %w", id, ErrNotFound)
		}
		return Todo{}, fmt.Errorf("cycle todo %d priority: %w", id, err)
	}

	next := map[string]string{
		"low":    "medium",
		"medium": "high",
		"high":   "low",
	}[current]

	_, err = tx.Exec(`UPDATE todos SET priority = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, next, id)
	if err != nil {
		return Todo{}, fmt.Errorf("update todo priority: %w", err)
	}

	var t Todo
	var tagsStr string
	err = tx.QueryRow(`
		SELECT t.id, t.text, t.status, t.priority,
			COALESCE((SELECT GROUP_CONCAT(tg.name, ',') FROM todo_tags tt JOIN tags tg ON tt.tag_id = tg.id WHERE tt.todo_id = t.id), ''),
			t.project_id, t.created_at, t.updated_at
		FROM todos t WHERE t.id = ?`, id,
	).Scan(&t.ID, &t.Text, &t.Status, &t.Priority, &tagsStr, &t.ProjectID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return Todo{}, fmt.Errorf("read updated todo: %w", err)
	}
	if tagsStr != "" {
		t.Tags = strings.Split(tagsStr, ",")
	} else {
		t.Tags = []string{}
	}

	if err := tx.Commit(); err != nil {
		return Todo{}, fmt.Errorf("commit: %w", err)
	}

	return t, nil
}

func (s *Store) UpdateTodo(t Todo) (Todo, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return Todo{}, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`UPDATE todos SET text = ?, priority = ?, project_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		t.Text, t.Priority, t.ProjectID, t.ID,
	)
	if err != nil {
		return Todo{}, fmt.Errorf("update todo: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Todo{}, fmt.Errorf("check rows affected: %w", err)
	}
	if n == 0 {
		return Todo{}, fmt.Errorf("todo %d: %w", t.ID, ErrNotFound)
	}

	if err := s.setTodoTags(tx, t.ID, t.Tags); err != nil {
		return Todo{}, err
	}

	if err := tx.Commit(); err != nil {
		return Todo{}, fmt.Errorf("commit: %w", err)
	}

	return s.getTodo(t.ID)
}

func (s *Store) DeleteTodo(id int64) error {
	res, err := s.db.Exec(`DELETE FROM todos WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete todo: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("todo %d: %w", id, ErrNotFound)
	}
	return nil
}

// MarkTodoDone is a convenience for CLI `aimux todo done <id>`
func (s *Store) MarkTodoDone(id int64) (Todo, error) {
	res, err := s.db.Exec(`UPDATE todos SET status = 'done', updated_at = CURRENT_TIMESTAMP WHERE id = ?`, id)
	if err != nil {
		return Todo{}, fmt.Errorf("mark todo done: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return Todo{}, fmt.Errorf("check rows affected: %w", err)
	}
	if n == 0 {
		return Todo{}, fmt.Errorf("todo %d: %w", id, ErrNotFound)
	}
	return s.getTodo(id)
}

// ListTags returns all unique tags across all todos, sorted alphabetically.
func (s *Store) ListTags() ([]string, error) {
	rows, err := s.db.Query(`SELECT name FROM tags ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var tags []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		tags = append(tags, name)
	}
	return tags, rows.Err()
}

func (s *Store) getTodo(id int64) (Todo, error) {
	var t Todo
	var tagsStr string
	err := s.db.QueryRow(`
		SELECT t.id, t.text, t.status, t.priority,
			COALESCE((SELECT GROUP_CONCAT(tg.name, ',') FROM todo_tags tt JOIN tags tg ON tt.tag_id = tg.id WHERE tt.todo_id = t.id), ''),
			t.project_id, t.created_at, t.updated_at
		FROM todos t WHERE t.id = ?`, id,
	).Scan(&t.ID, &t.Text, &t.Status, &t.Priority, &tagsStr, &t.ProjectID, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Todo{}, fmt.Errorf("todo %d: %w", id, ErrNotFound)
		}
		return Todo{}, fmt.Errorf("get todo %d: %w", id, err)
	}
	if tagsStr != "" {
		t.Tags = strings.Split(tagsStr, ",")
	} else {
		t.Tags = []string{}
	}
	return t, nil
}
