package tui

import (
	"strings"
	"testing"
)

func TestRenderHeader(t *testing.T) {
	h := renderHeader(80, sessionCounts{active: 2, waiting: 1, stopped: 1}, "1h24m")
	if !strings.Contains(h, "aimux") {
		t.Error("header should contain 'aimux'")
	}
}

func TestRenderHeaderNarrow(t *testing.T) {
	h := renderHeader(70, sessionCounts{active: 1}, "5m")
	// At width < 80, session counters should be hidden
	if strings.Contains(h, "5m") {
		t.Error("narrow header should not contain uptime (hidden at <90)")
	}
}

func TestRenderStatusBar(t *testing.T) {
	s := renderStatusBar(80, "↑↓ navigate · ⏎ attach", true)
	if !strings.Contains(s, "navigate") {
		t.Error("status bar should contain hint text")
	}
}

func TestRenderTabBar(t *testing.T) {
	counts := []int{4, 7, 3}
	tb := renderTabBar(100, 0, counts)
	if !strings.Contains(tb, "Sessions") {
		t.Error("tab bar should contain Sessions")
	}
	if !strings.Contains(tb, "TODO") {
		t.Error("tab bar should contain TODO")
	}
}
