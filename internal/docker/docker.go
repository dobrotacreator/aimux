// internal/docker/docker.go
package docker

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const (
	defaultTimeout = 10 * time.Second
	longTimeout    = 5 * time.Minute
)

var validContainerName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// validateContainerName checks that the name matches Docker's allowed pattern.
func validateContainerName(name string) error {
	if name == "" {
		return fmt.Errorf("empty container name")
	}
	if !validContainerName.MatchString(name) {
		return fmt.Errorf("invalid container name %q: must match [a-zA-Z0-9][a-zA-Z0-9_.-]*", name)
	}
	return nil
}

// Exec runs a command inside a container with a default 10s timeout.
func Exec(container string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	return ExecContext(ctx, container, args...)
}

// ExecLong runs a command with a 5-minute timeout (for setup operations like apt-get).
func ExecLong(container string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), longTimeout)
	defer cancel()
	return ExecContext(ctx, container, args...)
}

// ExecContext runs a command inside a container with a caller-provided context.
func ExecContext(ctx context.Context, container string, args ...string) (string, error) {
	if err := validateContainerName(container); err != nil {
		return "", err
	}
	cmdArgs := append([]string{"exec", container}, args...)
	cmd := exec.CommandContext(ctx, "docker", cmdArgs...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("docker exec %s %v: timeout after context deadline", container, args)
		}
		return "", fmt.Errorf("docker exec %s %v: %s", container, args, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}

// ExecStdin runs a command inside a container, piping data to its stdin.
func ExecStdin(container string, stdin []byte, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	if err := validateContainerName(container); err != nil {
		return err
	}
	cmdArgs := append([]string{"exec", "-i", container}, args...)
	cmd := exec.CommandContext(ctx, "docker", cmdArgs...)
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker exec %s %v: %s", container, args, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// CopyTo copies a local file into a container.
func CopyTo(localPath, container, remotePath string) error {
	if err := validateContainerName(container); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "cp", localPath, container+":"+remotePath)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("docker cp: %s", strings.TrimSpace(stderr.String()))
	}
	return nil
}

// ListContainers returns names of all running containers.
func ListContainers() ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "ps", "--format", "{{.Names}}").Output()
	if err != nil {
		return nil, err
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			names = append(names, line)
		}
	}
	return names, nil
}

// IsAvailable checks if a container is running and reachable.
func IsAvailable(container string) bool {
	if err := validateContainerName(container); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "docker", "inspect", "--format", "{{.State.Running}}", container).Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "true"
}

// ReadFile reads a file inside a container.
func ReadFile(container, path string) (string, error) {
	return Exec(container, "cat", path)
}
