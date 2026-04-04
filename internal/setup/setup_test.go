package setup

import (
	"encoding/json"
	"testing"
)

func TestMergeSettingsEmpty(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	result, err := mergeSettings("", hooks)
	if err != nil {
		t.Fatal(err)
	}
	// Should return hooks config as-is
	if len(result) == 0 {
		t.Fatal("expected non-empty result")
	}
}

func TestMergeSettingsWithExisting(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	existing := `{"permissions": {"allow": ["Read"]}, "other": "value"}`
	result, err := mergeSettings(existing, hooks)
	if err != nil {
		t.Fatal(err)
	}

	// Parse result and verify both hooks and existing keys preserved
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
	_, err := mergeSettings("{invalid json", hooks)
	if err == nil {
		t.Fatal("expected error on corrupt JSON")
	}
}

func TestMergeSettingsWhitespaceOnly(t *testing.T) {
	hooks, _ := json.MarshalIndent(defaultHooks, "", "  ")
	result, err := mergeSettings("   \n  ", hooks)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) == 0 {
		t.Fatal("expected non-empty result for whitespace-only input")
	}
}
