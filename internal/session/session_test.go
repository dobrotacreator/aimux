package session

import "testing"

func TestNextNameFromOutput(t *testing.T) {
	tests := []struct {
		name    string
		project string
		output  string
		want    string
	}{
		{
			name:    "no existing sessions",
			project: "alpha",
			output:  "",
			want:    "claude-alpha-1",
		},
		{
			name:    "one existing session",
			project: "alpha",
			output:  "claude-alpha-1: 1 windows (created Fri Apr  4 10:00:00 2026)",
			want:    "claude-alpha-2",
		},
		{
			name:    "gap in numbers",
			project: "alpha",
			output:  "claude-alpha-1: 1 windows\nclaude-alpha-3: 1 windows",
			want:    "claude-alpha-4",
		},
		{
			name:    "other project sessions ignored",
			project: "alpha",
			output:  "claude-beta-5: 1 windows\nclaude-alpha-2: 1 windows",
			want:    "claude-alpha-3",
		},
		{
			name:    "non-numeric suffixes ignored",
			project: "alpha",
			output:  "claude-alpha-foo: 1 windows\nclaude-alpha-2: 1 windows",
			want:    "claude-alpha-3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nextNameFromOutput(tt.project, tt.output)
			if got != tt.want {
				t.Errorf("nextNameFromOutput(%q, ...) = %q, want %q", tt.project, got, tt.want)
			}
		})
	}
}
