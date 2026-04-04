package db

import (
	"database/sql"
	"fmt"
	"time"
)

type Project struct {
	ID          int64
	Name        string
	Type        string // "docker" or "local"
	ContainerID *string
	WorkDir     string
	StatusDir   string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (s *Store) CreateProject(p Project) (Project, error) {
	if p.StatusDir == "" {
		p.StatusDir = "/tmp/claude-status"
	}

	res, err := s.db.Exec(
		`INSERT INTO projects (name, type, container_id, work_dir, status_dir) VALUES (?, ?, ?, ?, ?)`,
		p.Name, p.Type, p.ContainerID, p.WorkDir, p.StatusDir,
	)
	if err != nil {
		return Project{}, fmt.Errorf("insert project: %w", err)
	}

	p.ID, _ = res.LastInsertId()
	return p, nil
}

func (s *Store) ListProjects() ([]Project, error) {
	rows, err := s.db.Query(
		`SELECT id, name, type, container_id, work_dir, status_dir, created_at, updated_at FROM projects ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("list projects: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var projects []Project
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.ContainerID, &p.WorkDir, &p.StatusDir, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("list projects: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (s *Store) GetProject(name string) (Project, error) {
	var p Project
	err := s.db.QueryRow(
		`SELECT id, name, type, container_id, work_dir, status_dir, created_at, updated_at FROM projects WHERE name = ?`,
		name,
	).Scan(&p.ID, &p.Name, &p.Type, &p.ContainerID, &p.WorkDir, &p.StatusDir, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return Project{}, fmt.Errorf("project %q: %w", name, ErrNotFound)
	}
	if err != nil {
		return Project{}, fmt.Errorf("get project: %w", err)
	}
	return p, nil
}

func (s *Store) RemoveProject(name string) error {
	res, err := s.db.Exec(`DELETE FROM projects WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("remove project: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check rows affected: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("project %q: %w", name, ErrNotFound)
	}
	return nil
}
