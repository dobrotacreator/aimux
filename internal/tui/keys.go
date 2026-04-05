// internal/tui/keys.go
package tui

import "github.com/charmbracelet/bubbles/key"

type keyMap struct {
	Up         key.Binding
	Down       key.Binding
	Tab        key.Binding
	TabNext    key.Binding
	TabPrev    key.Binding
	Enter      key.Binding
	Add        key.Binding
	Edit       key.Binding
	Delete     key.Binding
	Filter     key.Binding
	Search     key.Binding
	Refresh    key.Binding
	Setup      key.Binding
	NewSession key.Binding
	Stop       key.Binding
	Priority   key.Binding
	Help       key.Binding
	Quit       key.Binding
	Esc        key.Binding
	Space      key.Binding
}

var keys = keyMap{
	Up:         key.NewBinding(key.WithKeys("up", "k", "л"), key.WithHelp("↑/k", "up")),
	Down:       key.NewBinding(key.WithKeys("down", "j", "о"), key.WithHelp("↓/j", "down")),
	Tab:        key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch tab")),
	TabNext:    key.NewBinding(key.WithKeys("right", "l", "д"), key.WithHelp("→/l", "next tab")),
	TabPrev:    key.NewBinding(key.WithKeys("left", "h", "р"), key.WithHelp("←/h", "prev tab")),
	Enter:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	Add:        key.NewBinding(key.WithKeys("a", "ф"), key.WithHelp("a", "add")),
	Edit:       key.NewBinding(key.WithKeys("e", "у"), key.WithHelp("e", "edit")),
	Delete:     key.NewBinding(key.WithKeys("d", "в"), key.WithHelp("d", "delete")),
	Filter:     key.NewBinding(key.WithKeys("f", "а"), key.WithHelp("f", "filter")),
	Search:     key.NewBinding(key.WithKeys("/", "."), key.WithHelp("/", "search")),
	Refresh:    key.NewBinding(key.WithKeys("r", "к"), key.WithHelp("r", "refresh")),
	Setup:      key.NewBinding(key.WithKeys("s", "ы"), key.WithHelp("s", "setup")),
	NewSession: key.NewBinding(key.WithKeys("n", "т"), key.WithHelp("n", "new session")),
	Stop:       key.NewBinding(key.WithKeys("x", "ч"), key.WithHelp("x", "stop session")),
	Priority:   key.NewBinding(key.WithKeys("p", "з"), key.WithHelp("p", "priority")),
	Help:       key.NewBinding(key.WithKeys("?", ","), key.WithHelp("?", "help")),
	Quit:       key.NewBinding(key.WithKeys("q", "ctrl+c", "й"), key.WithHelp("q", "quit")),
	Esc:        key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel/clear")),
	Space:      key.NewBinding(key.WithKeys(" "), key.WithHelp("space", "toggle")),
}
