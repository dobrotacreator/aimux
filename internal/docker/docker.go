// internal/docker/docker.go
package docker

import (
	"fmt"
	"os/exec"
	"strings"
)

// Exec runs a command inside a container and returns stdout.
func Exec(container string, args ...string) (string, error) {
	cmdArgs := append([]string{"exec", container}, args...)
	out, err := exec.Command("docker", cmdArgs...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker exec %s %v: %s", container, args, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// CopyTo copies a local file into a container.
func CopyTo(localPath, container, remotePath string) error {
	out, err := exec.Command("docker", "cp", localPath, container+":"+remotePath).CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker cp: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// ListContainers returns names of all running containers.
func ListContainers() ([]string, error) {
	out, err := exec.Command("docker", "ps", "--format", "{{.Names}}").Output()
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
	err := exec.Command("docker", "inspect", "--format", "{{.State.Running}}", container).Run()
	return err == nil
}

// ReadFile reads a file inside a container.
func ReadFile(container, path string) (string, error) {
	return Exec(container, "cat", path)
}
