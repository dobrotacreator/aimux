// internal/setup/setup.go
package setup

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"aimux/internal/docker"
	"aimux/internal/status"
)

// hooksConfig is the Claude Code settings.json structure for hooks.
type hooksConfig struct {
	Hooks map[string][]hookEntry `json:"hooks"`
}

type hookEntry struct {
	Command string `json:"command"`
}

var defaultHooks = hooksConfig{
	Hooks: map[string][]hookEntry{
		"PostToolUse": {
			{Command: "aimux report --event tool_use --tool $CLAUDE_TOOL_NAME"},
		},
		"Notification": {
			{Command: "aimux report --event notification"},
		},
		"Stop": {
			{Command: "aimux report --event stop"},
		},
	},
}

// Container sets up aimux inside a Docker container.
func Container(container string) error {
	fmt.Printf("Setting up container %q...\n", container)

	// 1. Check container is running
	if !docker.IsAvailable(container) {
		return fmt.Errorf("container %q is not running", container)
	}

	// 2. Install tmux if missing
	fmt.Print("  Checking tmux... ")
	_, err := docker.Exec(container, "which", "tmux")
	if err != nil {
		fmt.Println("installing")
		if _, err := docker.ExecLong(container, "sh", "-c", "apt-get update -qq && apt-get install -y -qq tmux"); err != nil {
			return fmt.Errorf("install tmux: %w", err)
		}
	} else {
		fmt.Println("found")
	}

	// 3. Copy aimux binary (linux/amd64 version)
	fmt.Print("  Copying aimux binary... ")
	binaryPath, err := findLinuxBinary()
	if err != nil {
		return fmt.Errorf("find linux binary: %w", err)
	}
	if err := docker.CopyTo(binaryPath, container, "/usr/local/bin/aimux"); err != nil {
		return fmt.Errorf("copy binary: %w", err)
	}
	if _, err := docker.Exec(container, "chmod", "+x", "/usr/local/bin/aimux"); err != nil {
		return fmt.Errorf("chmod binary: %w", err)
	}
	fmt.Println("done")

	// 4. Configure Claude Code hooks
	fmt.Print("  Configuring hooks... ")
	if err := configureHooksInContainer(container); err != nil {
		return fmt.Errorf("configure hooks: %w", err)
	}
	fmt.Println("done")

	// 5. Create status directory
	if _, err := docker.Exec(container, "mkdir", "-p", status.DefaultStatusDir); err != nil {
		return fmt.Errorf("create status dir in container: %w", err)
	}

	fmt.Printf("Container %q is ready.\n", container)
	return nil
}

// Local sets up aimux on the local machine.
func Local() error {
	fmt.Println("Setting up local environment...")

	// 1. Check tmux
	fmt.Print("  Checking tmux... ")
	if _, err := exec.LookPath("tmux"); err != nil {
		return fmt.Errorf("tmux not found — install it first (brew install tmux)")
	}
	fmt.Println("found")

	// 2. Configure hooks
	fmt.Print("  Configuring hooks... ")
	if err := configureHooksLocal(); err != nil {
		return fmt.Errorf("configure hooks: %w", err)
	}
	fmt.Println("done")

	// 3. Create status directory
	statusDir := status.DefaultStatusDir
	if err := os.MkdirAll(statusDir, 0o755); err != nil {
		return fmt.Errorf("create status dir: %w", err)
	}

	fmt.Println("Local environment is ready.")
	return nil
}

func findLinuxBinary() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)

	// Try architecture-specific binaries
	for _, arch := range []string{"amd64", "arm64"} {
		candidate := filepath.Join(dir, "aimux-linux-"+arch)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}

	if runtime.GOOS == "linux" {
		return exe, nil
	}

	return "", fmt.Errorf("linux binary not found in %s — build it with 'task build-linux'", dir)
}

func configureHooksInContainer(container string) error {
	hooksJSON, _ := json.MarshalIndent(defaultHooks, "", "  ")

	// Detect home directory inside container
	homeDir, err := docker.Exec(container, "sh", "-c", "echo $HOME")
	if err != nil {
		fmt.Printf("\n  Warning: could not detect home directory, using /root\n")
		homeDir = "/root"
	}
	homeDir = strings.TrimSpace(homeDir)
	// Validate the returned home directory
	if !filepath.IsAbs(homeDir) || strings.Contains(homeDir, "..") {
		return fmt.Errorf("container returned invalid home directory: %q", homeDir)
	}

	claudeDir := homeDir + "/.claude"

	// Ensure .claude directory exists
	if _, err := docker.Exec(container, "mkdir", "-p", claudeDir); err != nil {
		return fmt.Errorf("create .claude dir: %w", err)
	}

	// Read existing settings if any
	existing, _ := docker.ReadFile(container, claudeDir+"/settings.json")
	merged, err := mergeSettings(existing, hooksJSON)
	if err != nil {
		return err
	}

	// Write settings via stdin (safe — no shell escaping needed)
	settingsPath := claudeDir + "/settings.json"
	if err := docker.ExecStdin(container, merged, "tee", settingsPath); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}

func configureHooksLocal() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("cannot determine home directory: %w", err)
	}
	settingsPath := filepath.Join(home, ".claude", "settings.json")

	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		return fmt.Errorf("create settings dir: %w", err)
	}

	hooksJSON, _ := json.MarshalIndent(defaultHooks, "", "  ")

	existing, _ := os.ReadFile(settingsPath)
	merged, err := mergeSettings(string(existing), hooksJSON)
	if err != nil {
		return err
	}

	return os.WriteFile(settingsPath, merged, 0o644)
}

// mergeSettings merges hook configuration into existing settings JSON.
// If no existing settings, returns just the hooks config.
func mergeSettings(existing string, hooksJSON []byte) ([]byte, error) {
	if strings.TrimSpace(existing) == "" {
		return hooksJSON, nil
	}

	var settings map[string]json.RawMessage
	if err := json.Unmarshal([]byte(existing), &settings); err != nil {
		return nil, fmt.Errorf("existing settings.json is corrupt: %w", err)
	}

	// Extract just the hooks map value
	var hooks hooksConfig
	if err := json.Unmarshal(hooksJSON, &hooks); err != nil {
		return nil, fmt.Errorf("marshal hooks config: %w", err)
	}

	hooksRaw, err := json.Marshal(hooks.Hooks)
	if err != nil {
		return nil, fmt.Errorf("marshal hooks: %w", err)
	}
	settings["hooks"] = hooksRaw

	merged, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal merged settings: %w", err)
	}
	return merged, nil
}
