package setup

import (
	"encoding/json"
	"testing"
)

func TestMergeSettingsEmpty(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	result, hadHooks, err := mergeSettings("", hooks)
	if err != nil {
		t.Fatal(err)
	}
	if hadHooks {
		t.Fatal("expected no existing hooks for empty input")
	}
	if len(result) == 0 {
		t.Fatal("expected non-empty result")
	}
}

func TestMergeSettingsWithExisting(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	existing := `{"permissions": {"allow": ["Read"]}, "other": "value"}`
	result, hadHooks, err := mergeSettings(existing, hooks)
	if err != nil {
		t.Fatal(err)
	}
	if hadHooks {
		t.Fatal("expected no existing hooks when hooks key is absent")
	}

	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(result, &parsed); err != nil {
		t.Fatalf("parse result: %v", err)
	}
	if _, ok := parsed["hooks"]; !ok {
		t.Fatal("expected 'hooks' key in result")
	}
	if _, ok := parsed["permissions"]; !ok {
		t.Fatal("expected 'permissions' key preserved in result")
	}
	if _, ok := parsed["other"]; !ok {
		t.Fatal("expected 'other' key preserved in result")
	}
}

func TestMergeSettingsCorruptJSON(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	_, _, err := mergeSettings("{invalid json", hooks)
	if err == nil {
		t.Fatal("expected error on corrupt JSON")
	}
}

func TestMergeSettingsWhitespaceOnly(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	result, _, err := mergeSettings("   \n  ", hooks)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 {
		t.Fatal("expected non-empty result for whitespace-only input")
	}
}

func TestMergeSettingsPreservesExistingHooks(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	existing := `{"hooks": {"PostToolUse": [{"hooks": [{"type": "command", "command": "my-custom-hook"}]}]}}`
	result, hadHooks, err := mergeSettings(existing, hooks)
	if err != nil {
		t.Fatal(err)
	}
	if !hadHooks {
		t.Fatal("expected hadHooks=true when existing hooks present")
	}

	// Parse and verify custom hook is preserved alongside aimux hooks
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(result, &parsed); err != nil {
		t.Fatal(err)
	}
	var mergedHooks map[string][]hookRule
	if err := json.Unmarshal(parsed["hooks"], &mergedHooks); err != nil {
		t.Fatal(err)
	}

	postToolUse := mergedHooks["PostToolUse"]
	if len(postToolUse) != 2 {
		t.Fatalf("expected 2 PostToolUse rules (custom + aimux), got %d", len(postToolUse))
	}
	// First should be existing, second appended
	if len(postToolUse[0].Hooks) == 0 || postToolUse[0].Hooks[0].Command != "my-custom-hook" {
		t.Fatal("expected custom hook preserved")
	}
}

func TestMergeSettingsNoDuplicates(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	// Run merge twice — should not duplicate aimux entries
	result1, _, err := mergeSettings("", hooks)
	if err != nil {
		t.Fatal(err)
	}
	result2, _, err := mergeSettings(string(result1), hooks)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(result2, &parsed); err != nil {
		t.Fatal(err)
	}
	var mergedHooks map[string][]hookRule
	if err := json.Unmarshal(parsed["hooks"], &mergedHooks); err != nil {
		t.Fatal(err)
	}

	// Each hook type should have exactly 1 rule (no duplicates)
	for hookType, rules := range mergedHooks {
		if len(rules) != 1 {
			t.Fatalf("expected 1 rule for %s after double merge, got %d", hookType, len(rules))
		}
	}
}
