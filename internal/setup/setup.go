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
	Hooks map[string][]hookRule `json:"hooks"`
}

type hookRule struct {
	Matcher string    `json:"matcher,omitempty"`
	Hooks   []hookCmd `json:"hooks"`
}

type hookCmd struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

var defaultHooks = hooksConfig{
	Hooks: map[string][]hookRule{
		"PostToolUse": {
			{Hooks: []hookCmd{{Type: "command", Command: "aimux report --event tool_use --tool $CLAUDE_TOOL_NAME"}}},
		},
		"Notification": {
			{Hooks: []hookCmd{{Type: "command", Command: "aimux report --event notification"}}},
		},
		"Stop": {
			{Hooks: []hookCmd{{Type: "command", Command: "aimux report --event stop"}}},
		},
	},
}

// settingsFile is the Claude Code settings filename to write hooks to.
// "settings.local.json" (default) is per-machine, not committed to git.
// "settings.json" is shared across developers.
const DefaultSettingsFile = "settings.local.json"

// Container sets up aimux inside a Docker container.
// workDir is the project working directory inside the container where .claude/ will be created.
func Container(container, workDir, settingsFile string) error {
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

	// 4. Configure Claude Code hooks (project-level, in workDir/.claude/)
	fmt.Print("  Configuring hooks... ")
	if err := configureHooksInContainer(container, workDir, settingsFile); err != nil {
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
// workDir is the project working directory where .claude/ will be created.
func Local(workDir, settingsFile string) error {
	fmt.Println("Setting up local environment...")

	// 1. Check tmux
	fmt.Print("  Checking tmux... ")
	if _, err := exec.LookPath("tmux"); err != nil {
		return fmt.Errorf("tmux not found — install it first (brew install tmux)")
	}
	fmt.Println("found")

	// 2. Configure hooks (project-level, in workDir/.claude/)
	fmt.Print("  Configuring hooks... ")
	if err := configureHooksLocal(workDir, settingsFile); err != nil {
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

func configureHooksInContainer(container, workDir, settingsFile string) error {
	hooksJSON, _ := json.MarshalIndent(defaultHooks, "", "  ")

	claudeDir := workDir + "/.claude"

	if _, err := docker.Exec(container, "mkdir", "-p", claudeDir); err != nil {
		return fmt.Errorf("create .claude dir: %w", err)
	}

	settingsPath := claudeDir + "/" + settingsFile
	existing, _ := docker.ReadFile(container, settingsPath)
	merged, hadHooks, err := mergeSettings(existing, hooksJSON)
	if err != nil {
		return err
	}
	if hadHooks {
		fmt.Printf("\n  Note: existing hooks in %s — aimux entries appended (existing preserved)\n  ", settingsFile)
	}

	if err := docker.ExecStdin(container, merged, "tee", settingsPath); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	fmt.Printf("(%s) ", settingsFile)
	return nil
}

func configureHooksLocal(workDir, settingsFile string) error {
	claudeDir := filepath.Join(workDir, ".claude")
	settingsPath := filepath.Join(claudeDir, settingsFile)

	if err := os.MkdirAll(claudeDir, 0o755); err != nil {
		return fmt.Errorf("create .claude dir: %w", err)
	}

	hooksJSON, _ := json.MarshalIndent(defaultHooks, "", "  ")

	existing, _ := os.ReadFile(settingsPath)
	merged, hadHooks, err := mergeSettings(string(existing), hooksJSON)
	if err != nil {
		return err
	}
	if hadHooks {
		fmt.Printf("\n  Note: existing hooks in %s — aimux entries appended (existing preserved)\n  ", settingsFile)
	}

	fmt.Printf("(%s) ", settingsFile)
	return os.WriteFile(settingsPath, merged, 0o644)
}

// mergeSettings merges aimux hook entries into existing settings JSON.
// Appends to existing hook arrays instead of replacing them.
// Returns (merged JSON, had existing hooks, error).
func mergeSettings(existing string, hooksJSON []byte) ([]byte, bool, error) {
	var newHooks hooksConfig
	if err := json.Unmarshal(hooksJSON, &newHooks); err != nil {
		return nil, false, fmt.Errorf("parse hooks config: %w", err)
	}

	if strings.TrimSpace(existing) == "" {
		out, err := json.MarshalIndent(newHooks, "", "  ")
		return out, false, err
	}

	var settings map[string]json.RawMessage
	if err := json.Unmarshal([]byte(existing), &settings); err != nil {
		return nil, false, fmt.Errorf("existing settings.json is corrupt: %w", err)
	}

	// Parse existing hooks (if any)
	var existingHooks map[string][]hookRule
	hadHooks := false
	if raw, ok := settings["hooks"]; ok {
		if err := json.Unmarshal(raw, &existingHooks); err == nil && len(existingHooks) > 0 {
			hadHooks = true
		}
	}
	if existingHooks == nil {
		existingHooks = make(map[string][]hookRule)
	}

	// Append our hooks to each type, avoiding duplicates
	for hookType, rules := range newHooks.Hooks {
		for _, newRule := range rules {
			if len(newRule.Hooks) > 0 && !containsHookCmd(existingHooks[hookType], newRule.Hooks[0].Command) {
				existingHooks[hookType] = append(existingHooks[hookType], newRule)
			}
		}
	}

	hooksRaw, err := json.Marshal(existingHooks)
	if err != nil {
		return nil, false, fmt.Errorf("marshal hooks: %w", err)
	}
	settings["hooks"] = hooksRaw

	merged, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return nil, false, fmt.Errorf("marshal merged settings: %w", err)
	}
	return merged, hadHooks, nil
}

func containsHookCmd(rules []hookRule, command string) bool {
	for _, r := range rules {
		for _, h := range r.Hooks {
			if h.Command == command {
				return true
			}
		}
	}
	return false
}
