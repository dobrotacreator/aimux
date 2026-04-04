// internal/tui/todos.go
package tui

import (
	"fmt"

	"aimux/internal/db"

	tea "github.com/charmbracelet/bubbletea"
)

type todosMsg []db.Todo

type todosModel struct {
	store  *db.Store
	todos  []db.Todo
	cursor int
	width  int
	height int
}

func newTodosModel(store *db.Store) todosModel {
	return todosModel{store: store}
}

func (m todosModel) loadTodos() tea.Msg {
	todos, _ := m.store.ListTodos(db.TodoFilter{})
	return todosMsg(todos)
}

func (m todosModel) Update(msg tea.Msg) (todosModel, tea.Cmd) {
	switch msg := msg.(type) {
	case todosMsg:
		m.todos = []db.Todo(msg)
	}
	return m, nil
}

func (m todosModel) View() string {
	if len(m.todos) == 0 {
		return fmt.Sprintf("\n  No TODOs. Press 'a' to add one.\n")
	}
	return fmt.Sprintf("\n  %d todos (full view coming soon)\n", len(m.todos))
}
