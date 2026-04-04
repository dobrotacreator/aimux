// internal/tui/theme_test.go
package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestStateIcon(t *testing.T) {
	tests := []struct {
		state string
		want  string
	}{
		{"active", "\u280b"},
		{"waiting_for_input", "\u25cf"},
		{"tool_executing", "\u25c6"},
		{"stopped", "\u25cb"},
		{"unknown", "\u25cb"},
	}
	for _, tt := range tests {
		if got := stateIcon(tt.state); got != tt.want {
			t.Errorf("stateIcon(%q) = %q, want %q", tt.state, got, tt.want)
		}
	}
}

func TestPriorityIcon(t *testing.T) {
	tests := []struct {
		prio string
		want string
	}{
		{"high", "\u25b2"},
		{"medium", "\u25a0"},
		{"low", "\u25bd"},
		{"", "\u25bd"},
	}
	for _, tt := range tests {
		if got := priorityIcon(tt.prio); got != tt.want {
			t.Errorf("priorityIcon(%q) = %q, want %q", tt.prio, got, tt.want)
		}
	}
}

func TestTaskIcon(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"completed", "\u2713"},
		{"in_progress", "\u25b8"},
		{"todo", "\u25cb"},
		{"", "\u25cb"},
	}
	for _, tt := range tests {
		if got := taskIcon(tt.status); got != tt.want {
			t.Errorf("taskIcon(%q) = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestStateStyle(t *testing.T) {
	s := stateStyle("active")
	fg := s.GetForeground()
	if fg != lipgloss.Color("79") {
		t.Errorf("stateStyle(active) foreground = %v, want Color(79)", fg)
	}
}

func TestPriorityStyle(t *testing.T) {
	s := priorityStyle("high")
	fg := s.GetForeground()
	if fg != lipgloss.Color("210") {
		t.Errorf("priorityStyle(high) foreground = %v, want Color(210)", fg)
	}
}
