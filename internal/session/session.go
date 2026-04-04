package session

import (
	"fmt"
	"strconv"
	"strings"

	"aimux/internal/tmux"
)

// nextNameFromOutput parses tmux list-sessions output and returns the next
// available session name for the given project.
func nextNameFromOutput(project, output string) string {
	prefix := tmux.SessionPrefix + project + "-"
	maxN := 0

	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if line == "" {
			continue
		}
		name, _, _ := strings.Cut(line, ":")
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		suffix := name[len(prefix):]
		if n, err := strconv.Atoi(suffix); err == nil && n > maxN {
			maxN = n
		}
	}

	return fmt.Sprintf("%s%d", prefix, maxN+1)
}
