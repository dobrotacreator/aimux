# TUI Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Redesign the aimux TUI with Rose Quartz palette, browser tabs, gradient selections, animations, cascading filter, smart form inputs, floating help, and responsive layout.

**Architecture:** Replace `styles.go` with `theme.go` (design system), add `anim.go` (animation engine), `chrome.go` (shared layout components), `help.go` (floating panel). Rewrite View() methods in all three tab models. Add new cascading filter model to `todos.go`. Add smart input components (toggle, autocomplete) to `projects.go`.

**Tech Stack:** Go, bubbletea, lipgloss, bubbles/textinput

**Design Spec:** `docs/superpowers/specs/2026-04-04-tui-redesign-design.md`

---

## File Structure

| File | Action | Responsibility |
|------|--------|---------------|
| `internal/tui/theme.go` | Create | Color palette, icon constants, style constructors, helper functions |
| `internal/tui/theme_test.go` | Create | Tests for stateIcon, priorityIcon, stateStyle, priorityStyle |
| `internal/tui/anim.go` | Create | Spinner, color transitions, pulse, fade-in state machine |
| `internal/tui/anim_test.go` | Create | Tests for spinner frames, transition interpolation, pulse state |
| `internal/tui/chrome.go` | Create | Header bar, browser tab bar, content panel, status bar pill renderers |
| `internal/tui/chrome_test.go` | Create | Tests for responsive header, tab rendering |
| `internal/tui/help.go` | Create | Floating help panel model, contextual keybinding content |
| `internal/tui/app.go` | Modify | Integrate chrome, animation ticks, help panel, new layout |
| `internal/tui/sessions.go` | Modify | New View with inline mini-bars, detail card, empty/loading states |
| `internal/tui/todos.go` | Modify | New View, cascading filter, input card mode, priority icons |
| `internal/tui/projects.go` | Modify | New View, toggle type selector, container autocomplete, smart defaults |
| `internal/tui/keys.go` | Keep | No changes needed |
| `internal/tui/styles.go` | Delete | Replaced by theme.go |

---

### Task 1: Theme — Design System Foundation

**Files:**
- Create: `internal/tui/theme.go`
- Create: `internal/tui/theme_test.go`
- Delete: `internal/tui/styles.go`

This task replaces `styles.go` with the full Rose Quartz design system. All other tasks depend on this.

- [ ] **Step 1: Write tests for icon and style helpers**

```go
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
		{"active", "⠋"},
		{"waiting_for_input", "●"},
		{"tool_executing", "◆"},
		{"stopped", "○"},
		{"unknown", "○"},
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
		{"high", "▲"},
		{"medium", "■"},
		{"low", "▽"},
		{"", "▽"},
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
		{"completed", "✓"},
		{"in_progress", "▸"},
		{"todo", "○"},
		{"", "○"},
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go test ./internal/tui/ -run "TestState|TestPriority|TestTask" -v`
Expected: compilation errors — `stateIcon`, `priorityIcon`, `taskIcon` not defined (styles.go has old signatures)

- [ ] **Step 3: Create theme.go with full design system**

```go
// internal/tui/theme.go
package tui

import "github.com/charmbracelet/lipgloss"

// --- Color Palette (ANSI 256) ---

const (
	colorPrimary    = lipgloss.Color("218") // #f9a8d4 — soft pink
	colorPrimaryDim = lipgloss.Color("175") // #d4789c
	colorAccent     = lipgloss.Color("141") // #818cf8 — indigo

	colorBgBase   = lipgloss.Color("234") // #121218
	colorBgRaised = lipgloss.Color("236") // #1c1c24
	colorBgDetail = lipgloss.Color("235") // #16161e
	colorBorder   = lipgloss.Color("237") // #2a2a35

	colorTextPrimary   = lipgloss.Color("254") // #e4e4e7
	colorTextSecondary = lipgloss.Color("248") // #a1a1aa
	colorTextMuted     = lipgloss.Color("243") // #71717a
	colorTextDim       = lipgloss.Color("240") // #52525b

	colorSuccess = lipgloss.Color("79")  // #34d399
	colorWarning = lipgloss.Color("220") // #fbbf24
	colorError   = lipgloss.Color("210") // #f87171
	colorInfo    = lipgloss.Color("117") // #38bdf8
)

// --- Reusable Styles ---

var (
	// Row selection: gradient left border + pink tint.
	// Lipgloss can't do real gradients, so we use: left-border + background tint.
	selectedRowStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorTextPrimary).
				Background(colorBgDetail).
				BorderLeft(true).
				BorderStyle(lipgloss.ThickBorder()).
				BorderForeground(colorPrimary)

	// Column headers
	headerStyle = lipgloss.NewStyle().
			Foreground(colorTextDim)

	// Text styles
	textPrimaryStyle   = lipgloss.NewStyle().Foreground(colorTextPrimary)
	textSecondaryStyle = lipgloss.NewStyle().Foreground(colorTextSecondary)
	textMutedStyle     = lipgloss.NewStyle().Foreground(colorTextMuted)
	textDimStyle       = lipgloss.NewStyle().Foreground(colorTextDim)

	// Semantic styles
	successStyle = lipgloss.NewStyle().Foreground(colorSuccess)
	warningStyle = lipgloss.NewStyle().Foreground(colorWarning)
	errorStyle   = lipgloss.NewStyle().Foreground(colorError)
	infoStyle    = lipgloss.NewStyle().Foreground(colorInfo)

	// Accent (tags, secondary highlights)
	accentStyle = lipgloss.NewStyle().Foreground(colorAccent)

	// Primary (active tab, logo, active elements)
	primaryStyle = lipgloss.NewStyle().Foreground(colorPrimary)
)

// --- Session State ---

func stateStyle(state string) lipgloss.Style {
	switch state {
	case "active":
		return successStyle
	case "waiting_for_input":
		return warningStyle
	case "tool_executing":
		return infoStyle
	default:
		return textDimStyle
	}
}

func stateIcon(state string) string {
	switch state {
	case "active":
		return "⠋" // animated braille spinner (static frame for non-animated contexts)
	case "waiting_for_input":
		return "●"
	case "tool_executing":
		return "◆"
	default:
		return "○"
	}
}

// --- Priority ---

func priorityStyle(p string) lipgloss.Style {
	switch p {
	case "high":
		return errorStyle
	case "medium":
		return warningStyle
	default:
		return successStyle
	}
}

func priorityIcon(p string) string {
	switch p {
	case "high":
		return "▲"
	case "medium":
		return "■"
	default:
		return "▽"
	}
}

// --- Task Status ---

func taskIcon(status string) string {
	switch status {
	case "completed":
		return "✓"
	case "in_progress":
		return "▸"
	default:
		return "○"
	}
}

func taskStyle(status string) lipgloss.Style {
	switch status {
	case "completed":
		return successStyle
	case "in_progress":
		return primaryStyle
	default:
		return textDimStyle
	}
}

// --- Helpers ---

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	if n <= 3 {
		return string(runes[:n])
	}
	return string(runes[:n-3]) + "..."
}
```

- [ ] **Step 4: Delete styles.go**

```bash
rm internal/tui/styles.go
```

- [ ] **Step 5: Fix compilation — update references in other files**

All files that used old style names need updating. Temporary fix: ensure the project compiles by mapping old names. This is a bridge — the full View() rewrites come in later tasks.

Replace in `sessions.go`, `todos.go`, `projects.go`:
- `stateActiveStyle` / `stateWaitingStyle` / `stateExecStyle` / `stateStoppedStyle` → already handled by `stateStyle()` which has same signature
- `priorityHighStyle` / `priorityMediumStyle` / `priorityLowStyle` → already handled by `priorityStyle()` which has same signature
- Old `selectedRowStyle` → new `selectedRowStyle` (same name, new look)
- `helpStyle` → `textMutedStyle`
- `statusBarStyle` → temporary inline style (will be replaced by chrome in Task 3)
- `activeTabStyle` / `inactiveTabStyle` / `tabBarStyle` → temporary inline styles (replaced in Task 3)

In `app.go` replace:
- `activeTabStyle` → `lipgloss.NewStyle().Bold(true).Foreground(colorPrimary).Padding(0, 2)`
- `inactiveTabStyle` → `lipgloss.NewStyle().Foreground(colorTextMuted).Padding(0, 2)`
- `tabBarStyle` → `lipgloss.NewStyle().BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(colorBorder)`
- `statusBarStyle` → `lipgloss.NewStyle().Background(colorBgRaised).Foreground(colorTextSecondary).Padding(0, 1)`
- `helpStyle.Render(statusText)` → `textMutedStyle.Render(statusText)`

In `todos.go` replace:
- `helpStyle.Render(filterText)` → `textMutedStyle.Render(filterText)`
- `lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))` → `primaryStyle.Copy().Bold(true)`
- `lipgloss.NewStyle().Foreground(lipgloss.Color("196"))` → `errorStyle`

In `projects.go` replace:
- `lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("252"))` → `textPrimaryStyle.Copy().Bold(true)`
- `lipgloss.NewStyle().Foreground(lipgloss.Color("196"))` → `errorStyle`

- [ ] **Step 6: Run tests**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go test ./internal/tui/ -run "TestState|TestPriority|TestTask" -v`
Expected: all 5 tests PASS

- [ ] **Step 7: Run full test suite and lint**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && task test && task lint`
Expected: all 42+ tests PASS, lint clean

- [ ] **Step 8: Commit**

```bash
git add internal/tui/theme.go internal/tui/theme_test.go
git add -u internal/tui/  # picks up styles.go deletion + modified files
git commit -m "refactor(tui): replace styles.go with Rose Quartz theme

New design system: 16-color palette, Unicode icons, semantic styles.
Old ANSI-256 colors replaced with Rose Quartz palette."
```

---

### Task 2: Animation Engine

**Files:**
- Create: `internal/tui/anim.go`
- Create: `internal/tui/anim_test.go`

Standalone animation state machine. No bubbletea dependency in tests — pure logic.

- [ ] **Step 1: Write tests for spinner and transitions**

```go
// internal/tui/anim_test.go
package tui

import "testing"

func TestSpinnerFrame(t *testing.T) {
	s := newSpinner()
	frames := spinnerFrames
	for i := 0; i < len(frames)*2; i++ {
		got := s.frame()
		want := frames[i%len(frames)]
		if got != want {
			t.Errorf("tick %d: frame() = %q, want %q", i, got, want)
		}
		s.tick()
	}
}

func TestSpinnerReset(t *testing.T) {
	s := newSpinner()
	s.tick()
	s.tick()
	s.reset()
	if s.frame() != spinnerFrames[0] {
		t.Errorf("after reset, frame() = %q, want %q", s.frame(), spinnerFrames[0])
	}
}

func TestPulseState(t *testing.T) {
	p := newPulse(3) // 3 blinks
	if !p.active() {
		t.Error("new pulse should be active")
	}
	// Each blink is 2 ticks (on + off)
	for i := 0; i < 6; i++ {
		p.tick()
	}
	if p.active() {
		t.Error("pulse should be inactive after 3 blinks")
	}
}

func TestPulseHighlight(t *testing.T) {
	p := newPulse(2)
	// Tick 0: highlight on
	if !p.highlight() {
		t.Error("tick 0: should highlight")
	}
	p.tick() // tick 1: highlight off
	if p.highlight() {
		t.Error("tick 1: should not highlight")
	}
	p.tick() // tick 2: highlight on again
	if !p.highlight() {
		t.Error("tick 2: should highlight")
	}
}

func TestFadeState(t *testing.T) {
	f := newFade(3)
	if f.done() {
		t.Error("new fade should not be done")
	}
	if f.step() != 0 {
		t.Errorf("initial step = %d, want 0", f.step())
	}
	f.tick()
	f.tick()
	f.tick()
	if !f.done() {
		t.Error("fade should be done after 3 ticks")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go test ./internal/tui/ -run "TestSpinner|TestPulse|TestFade" -v`
Expected: compilation error — types not defined

- [ ] **Step 3: Implement animation engine**

```go
// internal/tui/anim.go
package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// spinnerFrames is the braille spinner sequence.
var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// --- Tick messages ---

type animTickMsg time.Time
type timerTickMsg time.Time

// animTickCmd fires every 80ms for fast animations (spinner, transitions).
func animTickCmd() tea.Cmd {
	return tea.Tick(80*time.Millisecond, func(t time.Time) tea.Msg {
		return animTickMsg(t)
	})
}

// timerTickCmd fires every 1s for session timers.
func timerTickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return timerTickMsg(t)
	})
}

// --- Spinner ---

type spinner struct {
	pos int
}

func newSpinner() spinner {
	return spinner{}
}

func (s *spinner) tick() {
	s.pos = (s.pos + 1) % len(spinnerFrames)
}

func (s *spinner) frame() string {
	return spinnerFrames[s.pos]
}

func (s *spinner) reset() {
	s.pos = 0
}

// --- Pulse (blink N times then stop) ---

type pulse struct {
	total    int // total blinks
	ticksRem int // remaining ticks (2 per blink: on + off)
}

func newPulse(blinks int) pulse {
	return pulse{total: blinks, ticksRem: blinks * 2}
}

func (p *pulse) tick() {
	if p.ticksRem > 0 {
		p.ticksRem--
	}
}

func (p *pulse) active() bool {
	return p.ticksRem > 0
}

func (p *pulse) highlight() bool {
	if !p.active() {
		return false
	}
	return p.ticksRem%2 == 0
}

// --- Fade (dim → normal over N steps) ---

type fade struct {
	totalSteps int
	current    int
}

func newFade(steps int) fade {
	return fade{totalSteps: steps}
}

func (f *fade) tick() {
	if f.current < f.totalSteps {
		f.current++
	}
}

func (f *fade) done() bool {
	return f.current >= f.totalSteps
}

func (f *fade) step() int {
	return f.current
}

// --- Animation State (aggregated, lives on App) ---

type animState struct {
	spinner   spinner
	startTime time.Time
	elapsed   time.Duration
}

func newAnimState() animState {
	return animState{
		spinner:   newSpinner(),
		startTime: time.Now(),
	}
}

func (a *animState) tickAnim() {
	a.spinner.tick()
}

func (a *animState) tickTimer() {
	a.elapsed = time.Since(a.startTime)
}

func (a *animState) uptime() string {
	d := a.elapsed
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh%02dm", h, m)
	}
	return fmt.Sprintf("%dm%02ds", m, s)
}
```

Note: add `"fmt"` to imports in anim.go.

- [ ] **Step 4: Run tests**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go test ./internal/tui/ -run "TestSpinner|TestPulse|TestFade" -v`
Expected: all 5 tests PASS

- [ ] **Step 5: Run full test suite**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && task test`
Expected: all tests PASS

- [ ] **Step 6: Commit**

```bash
git add internal/tui/anim.go internal/tui/anim_test.go
git commit -m "feat(tui): add animation engine

Spinner (braille), pulse (blink N times), fade (dim→normal),
timer state. Single 80ms tick drives all fast animations."
```

---

### Task 3: Chrome Components

**Files:**
- Create: `internal/tui/chrome.go`
- Create: `internal/tui/chrome_test.go`

Pure rendering functions for shared layout elements: header bar, browser tab bar, content panel wrapper, status bar pill.

- [ ] **Step 1: Write tests for chrome renderers**

```go
// internal/tui/chrome_test.go
package tui

import (
	"strings"
	"testing"
)

func TestRenderHeader(t *testing.T) {
	h := renderHeader(80, sessionCounts{active: 2, waiting: 1, stopped: 1}, "1h24m")
	if !strings.Contains(h, "◈") {
		t.Error("header should contain logo icon")
	}
	if !strings.Contains(h, "aimux") {
		t.Error("header should contain 'aimux'")
	}
	if !strings.Contains(h, "2") {
		t.Error("header should contain active count")
	}
}

func TestRenderHeaderNarrow(t *testing.T) {
	h := renderHeader(70, sessionCounts{active: 1}, "5m")
	if strings.Contains(h, "⏱") {
		t.Error("narrow header should not contain uptime")
	}
}

func TestRenderStatusBar(t *testing.T) {
	s := renderStatusBar(80, "↑↓ navigate · ⏎ attach", true)
	if !strings.Contains(s, "navigate") {
		t.Error("status bar should contain hint text")
	}
	if !strings.Contains(s, "?") {
		t.Error("status bar should contain help toggle")
	}
}

func TestRenderTabBar(t *testing.T) {
	counts := []int{4, 7, 3}
	tb := renderTabBar(100, 0, counts) // sessions active
	if !strings.Contains(tb, "Sessions") {
		t.Error("tab bar should contain Sessions")
	}
	if !strings.Contains(tb, "TODO") {
		t.Error("tab bar should contain TODO")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go test ./internal/tui/ -run "TestRender" -v`
Expected: compilation error — functions not defined

- [ ] **Step 3: Implement chrome.go**

```go
// internal/tui/chrome.go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type sessionCounts struct {
	active  int
	waiting int
	stopped int
}

// renderHeader renders the top header bar: ◈ aimux │ ● 2 ● 1 ○ 1    ⏱ uptime
func renderHeader(width int, counts sessionCounts, uptime string) string {
	logo := primaryStyle.Copy().Bold(true).Render("◈ aimux")

	var parts []string
	parts = append(parts, logo)

	if width >= 80 {
		sep := textDimStyle.Render("│")
		counters := ""
		if counts.active > 0 {
			counters += successStyle.Render(fmt.Sprintf("● %d", counts.active)) + " "
		}
		if counts.waiting > 0 {
			counters += warningStyle.Render(fmt.Sprintf("● %d", counts.waiting)) + " "
		}
		if counts.stopped > 0 {
			counters += textDimStyle.Render(fmt.Sprintf("○ %d", counts.stopped))
		}
		counters = strings.TrimSpace(counters)
		if counters != "" {
			parts = append(parts, sep, counters)
		}
	}

	left := strings.Join(parts, " ")

	right := ""
	if width >= 90 && uptime != "" {
		right = textDimStyle.Render("⏱ " + uptime)
	}

	// Pad to fill width
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}

	return left + strings.Repeat(" ", gap) + right
}

// renderTabBar renders browser-style tabs where active tab merges into content panel.
func renderTabBar(width int, activeIdx int, counts []int) string {
	names := []string{"Sessions", "TODO", "Projects"}
	showCounts := width >= 90

	var tabs []string
	for i, name := range names {
		label := name
		if showCounts && i < len(counts) && counts[i] > 0 {
			label += " " + accentStyle.Render(fmt.Sprintf("%d", counts[i]))
		}

		if i == activeIdx {
			style := lipgloss.NewStyle().
				Bold(true).
				Foreground(colorPrimary).
				Background(colorBgRaised).
				Padding(0, 1).
				BorderTop(true).
				BorderLeft(true).
				BorderRight(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(colorBorder)
			tabs = append(tabs, style.Render(label))
		} else {
			style := lipgloss.NewStyle().
				Foreground(colorTextMuted).
				Padding(0, 1).
				BorderBottom(true).
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(colorBorder)
			tabs = append(tabs, style.Render(label))
		}
	}

	// Fill remaining width with bottom border
	joined := lipgloss.JoinHorizontal(lipgloss.Bottom, tabs...)
	joinedW := lipgloss.Width(joined)
	if joinedW < width {
		filler := lipgloss.NewStyle().
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(colorBorder).
			Width(width - joinedW).
			Render("")
		joined = lipgloss.JoinHorizontal(lipgloss.Bottom, joined, filler)
	}

	return joined
}

// wrapContentPanel wraps content in a bordered panel that connects to the tab bar.
func wrapContentPanel(width int, content string) string {
	style := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder(), false, true, true, true). // no top border (tabs provide it)
		BorderForeground(colorBorder).
		Width(width - 2). // account for border chars
		Padding(0, 1)
	return style.Render(content)
}

// renderStatusBar renders the bottom pill-shaped status bar.
func renderStatusBar(width int, hint string, showHelp bool) string {
	left := textDimStyle.Render(hint)

	right := ""
	if showHelp {
		right = primaryStyle.Render("? help")
	} else {
		right = primaryStyle.Render("? close help")
	}

	gap := width - lipgloss.Width(left) - lipgloss.Width(right) - 2 // 2 for padding
	if gap < 1 {
		gap = 1
	}

	inner := left + strings.Repeat(" ", gap) + right
	style := lipgloss.NewStyle().
		Background(colorBgRaised).
		Padding(0, 1).
		Width(width)

	return style.Render(inner)
}
```

- [ ] **Step 4: Run tests**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go test ./internal/tui/ -run "TestRender" -v`
Expected: all 4 tests PASS

- [ ] **Step 5: Commit**

```bash
git add internal/tui/chrome.go internal/tui/chrome_test.go
git commit -m "feat(tui): add chrome components

Header bar with logo/counters, browser-style tab bar,
content panel wrapper, pill status bar."
```

---

### Task 4: App.go — Integrate Chrome and Animations

**Files:**
- Modify: `internal/tui/app.go`

Wire up the new chrome, animation ticks, and prepare for floating help (added next task).

- [ ] **Step 1: Rewrite app.go**

Key changes:
- Add `animState` to App struct
- Add `animTickCmd()` and `timerTickCmd()` to Init()
- Handle `animTickMsg` and `timerTickMsg` in Update()
- Rewrite View() to use `renderHeader()`, `renderTabBar()`, `wrapContentPanel()`, `renderStatusBar()`
- Remove old help rendering (will be replaced by floating help in Task 5)
- Compute `sessionCounts` from `sessions.sessions` data
- Pass spinner frame to sessions model

```go
// internal/tui/app.go
package tui

import (
	"strings"
	"time"

	"aimux/internal/db"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tab int

const (
	sessionsTab tab = iota
	todosTab
	projectsTab
)

var tabNames = []string{"Sessions", "TODO", "Projects"}

// tickMsg triggers periodic data polling.
type tickMsg time.Time

// errMsg carries errors to the status bar.
type errMsg struct{ err error }

// infoMsg carries success messages to the status bar.
type infoMsg struct{ text string }

// App is the root bubbletea model.
type App struct {
	store     *db.Store
	activeTab tab
	sessions  sessionsModel
	todos     todosModel
	projects  projectsModel
	width     int
	height    int
	quitting  bool
	lastErr   string
	showHelp  bool
	anim      animState
}

func NewApp(store *db.Store) App {
	return App{
		store:    store,
		sessions: newSessionsModel(store),
		todos:    newTodosModel(store),
		projects: newProjectsModel(store),
		anim:     newAnimState(),
	}
}

func (a App) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		animTickCmd(),
		timerTickCmd(),
		a.sessions.loadSessions,
		a.todos.loadTodos,
		a.projects.loadProjects,
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// If the active tab is capturing text input, only allow ctrl+c
		if a.activeTab == todosTab && a.todos.isInputMode() {
			if msg.String() == "ctrl+c" {
				a.quitting = true
				return a, tea.Quit
			}
			var cmd tea.Cmd
			a.todos, cmd = a.todos.Update(msg)
			return a, cmd
		}
		if a.activeTab == projectsTab && a.projects.isInputMode() {
			if msg.String() == "ctrl+c" {
				a.quitting = true
				return a, tea.Quit
			}
			var cmd tea.Cmd
			a.projects, cmd = a.projects.Update(msg)
			return a, cmd
		}

		// Clear error on any key press
		a.lastErr = ""

		// Global keys
		switch {
		case key.Matches(msg, keys.Quit):
			a.quitting = true
			return a, tea.Quit
		case key.Matches(msg, keys.Tab):
			a.activeTab = (a.activeTab + 1) % tab(len(tabNames))
			return a, nil
		case key.Matches(msg, keys.TabNext):
			a.activeTab = (a.activeTab + 1) % tab(len(tabNames))
			return a, nil
		case key.Matches(msg, keys.TabPrev):
			a.activeTab = (a.activeTab - 1 + tab(len(tabNames))) % tab(len(tabNames))
			return a, nil
		case key.Matches(msg, keys.Refresh):
			return a, tea.Batch(a.sessions.loadSessions, a.todos.loadTodos, a.projects.loadProjects)
		case key.Matches(msg, keys.Help):
			a.showHelp = !a.showHelp
			return a, nil
		}

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		contentHeight := max(1, msg.Height-6) // header + tabs + status + borders
		a.sessions.width = msg.Width - 2      // account for content panel borders
		a.sessions.height = contentHeight
		a.todos.width = msg.Width - 2
		a.todos.height = contentHeight
		a.projects.width = msg.Width - 2
		a.projects.height = contentHeight

	case tickMsg:
		return a, tea.Batch(tickCmd(), a.sessions.loadSessions, a.todos.loadTodos, a.projects.loadProjects)

	case animTickMsg:
		a.anim.tickAnim()
		return a, animTickCmd()

	case timerTickMsg:
		a.anim.tickTimer()
		return a, timerTickCmd()

	case errMsg:
		a.lastErr = "ERROR: " + msg.err.Error()
		return a, nil

	case infoMsg:
		a.lastErr = msg.text
		return a, nil
	}

	// Delegate to active tab
	var cmd tea.Cmd
	switch a.activeTab {
	case sessionsTab:
		a.sessions, cmd = a.sessions.Update(msg)
	case todosTab:
		a.todos, cmd = a.todos.Update(msg)
	case projectsTab:
		a.projects, cmd = a.projects.Update(msg)
	}
	return a, cmd
}

func (a App) sessionCounts() sessionCounts {
	var c sessionCounts
	for _, s := range a.sessions.sessions {
		switch s.State {
		case "active":
			c.active++
		case "waiting_for_input":
			c.waiting++
		default:
			c.stopped++
		}
	}
	return c
}

func (a App) tabCounts() []int {
	return []int{
		len(a.sessions.sessions),
		len(a.todos.todos),
		len(a.projects.projects),
	}
}

func (a App) View() string {
	if a.quitting {
		return ""
	}

	var b strings.Builder

	// Header bar
	b.WriteString(renderHeader(a.width, a.sessionCounts(), a.anim.uptime()))
	b.WriteString("\n")

	// Tab bar
	b.WriteString(renderTabBar(a.width, int(a.activeTab), a.tabCounts()))
	b.WriteString("\n")

	// Active tab content
	var content string
	switch a.activeTab {
	case sessionsTab:
		a.sessions.spinnerFrame = a.anim.spinner.frame()
		content = a.sessions.View()
	case todosTab:
		content = a.todos.View()
	case projectsTab:
		content = a.projects.View()
	}

	// Wrap in content panel
	b.WriteString(wrapContentPanel(a.width, content))
	b.WriteString("\n")

	// Status bar
	var statusHint string
	if a.lastErr != "" {
		statusHint = a.lastErr
	} else {
		switch a.activeTab {
		case sessionsTab:
			statusHint = a.sessions.StatusHint()
		case todosTab:
			statusHint = a.todos.StatusHint()
		case projectsTab:
			statusHint = a.projects.StatusHint()
		}
	}
	b.WriteString(renderStatusBar(a.width, statusHint, !a.showHelp))

	// Floating help overlay (rendered last, overlaps content)
	// Will be implemented in Task 5

	return b.String()
}

// Run starts the TUI.
func Run(store *db.Store) error {
	p := tea.NewProgram(NewApp(store), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
```

- [ ] **Step 2: Add `spinnerFrame` field to sessionsModel**

In `sessions.go`, add field to struct (keep existing View for now — will be rewritten in Task 6):
```go
type sessionsModel struct {
	store        *db.Store
	sessions     []monitor.SessionStatus
	cursor       int
	width        int
	height       int
	loading      bool
	spinnerFrame string // set by app before View()
}
```

- [ ] **Step 3: Verify compilation and run tests**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go build ./... && task test`
Expected: builds clean, all tests pass

- [ ] **Step 4: Commit**

```bash
git add -u internal/tui/
git commit -m "refactor(tui): integrate chrome and animation into app

Header bar with session counters, browser tab bar, content panel,
pill status bar. Animation ticks at 80ms + 1s for timers."
```

---

### Task 5: Floating Help Panel

**Files:**
- Create: `internal/tui/help.go`
- Modify: `internal/tui/app.go`

- [ ] **Step 1: Create help.go**

```go
// internal/tui/help.go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type helpBinding struct {
	key  string
	desc string
}

type helpGroup struct {
	title    string
	bindings []helpBinding
}

func helpForTab(t tab) []helpGroup {
	nav := helpGroup{title: "NAVIGATION", bindings: []helpBinding{
		{"↑↓ jk", "navigate"},
		{"Tab", "switch tab"},
		{"←→ hl", "prev/next tab"},
	}}

	general := helpGroup{title: "GENERAL", bindings: []helpBinding{
		{"?", "close help"},
		{"r", "refresh"},
		{"q", "quit"},
	}}

	switch t {
	case sessionsTab:
		nav.bindings = append(nav.bindings, helpBinding{"⏎", "attach"})
		return []helpGroup{nav, general}

	case todosTab:
		nav.bindings = append(nav.bindings, helpBinding{"⏎", "cycle status"})
		actions := helpGroup{title: "ACTIONS", bindings: []helpBinding{
			{"a", "add todo"},
			{"e", "edit"},
			{"d", "delete"},
			{"p", "cycle priority"},
		}}
		modes := helpGroup{title: "MODES", bindings: []helpBinding{
			{"f", "filter"},
			{"/", "search"},
			{"esc", "cancel / clear"},
		}}
		return []helpGroup{nav, actions, modes, general}

	case projectsTab:
		actions := helpGroup{title: "ACTIONS", bindings: []helpBinding{
			{"a", "add project"},
			{"n", "new session"},
			{"d", "delete"},
			{"s", "setup"},
		}}
		return []helpGroup{nav, actions, general}
	}
	return nil
}

// renderHelpPanel renders the floating help panel.
// Returns lines that should be overlaid on the right side of the output.
func renderHelpPanel(width int, t tab) string {
	panelW := 28
	if width < 80 {
		panelW = 22
	}

	groups := helpForTab(t)

	var b strings.Builder

	// Header
	header := primaryStyle.Copy().Bold(true).Render("Shortcuts")
	tabName := textDimStyle.Render(tabNames[t])
	gap := panelW - lipgloss.Width(header) - lipgloss.Width(tabName) - 2
	if gap < 1 {
		gap = 1
	}
	b.WriteString(header + strings.Repeat(" ", gap) + tabName)
	b.WriteString("\n")

	for _, g := range groups {
		b.WriteString(textDimStyle.Render(g.title))
		b.WriteString("\n")
		for _, bind := range g.bindings {
			k := primaryStyle.Render(fmt.Sprintf("%-7s", bind.key))
			d := textSecondaryStyle.Render(bind.desc)
			b.WriteString(k + d)
			b.WriteString("\n")
		}
	}

	// Wrap in a bordered box
	style := lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(panelW)

	return style.Render(b.String())
}

// overlayHelpPanel overlays the help panel on the bottom-right of the main output.
func overlayHelpPanel(main string, helpPanel string, width int) string {
	mainLines := strings.Split(main, "\n")
	helpLines := strings.Split(helpPanel, "\n")

	helpW := lipgloss.Width(helpPanel)
	startLine := len(mainLines) - len(helpLines) - 2 // 2 lines above status bar
	if startLine < 3 {
		startLine = 3 // don't overlap header/tabs
	}

	for i, hl := range helpLines {
		lineIdx := startLine + i
		if lineIdx >= len(mainLines) {
			break
		}

		mainLine := mainLines[lineIdx]
		mainW := lipgloss.Width(mainLine)

		// Place help panel on the right
		padLeft := width - helpW
		if padLeft < 0 {
			padLeft = 0
		}

		// Truncate main line and append help
		runes := []rune(mainLine)
		if len(runes) > padLeft {
			runes = runes[:padLeft]
		}
		mainLines[lineIdx] = string(runes) + strings.Repeat(" ", padLeft-len(runes)) + hl
		_ = mainW // suppress unused
	}

	return strings.Join(mainLines, "\n")
}
```

- [ ] **Step 2: Integrate help panel in app.go View()**

At the end of `View()`, before the return, replace the help comment with:

```go
	output := b.String()

	// Floating help overlay
	if a.showHelp {
		helpPanel := renderHelpPanel(a.width, a.activeTab)
		output = overlayHelpPanel(output, helpPanel, a.width)
	}

	return output
```

Remove the old `b.String()` return and use `output` instead.

- [ ] **Step 3: Verify compilation and test**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go build ./... && task test`
Expected: builds, tests pass

- [ ] **Step 4: Commit**

```bash
git add internal/tui/help.go
git add -u internal/tui/app.go
git commit -m "feat(tui): add floating help panel

Non-blocking help in bottom-right corner. Contextual per tab.
All keybindings continue working while help is visible."
```

---

### Task 6: Sessions Tab Redesign

**Files:**
- Modify: `internal/tui/sessions.go`

Rewrite View() with inline mini-bars, detail card, new states (empty, loading).

- [ ] **Step 1: Rewrite sessions.go View() and related**

Replace the entire `View()` method and add helpers:

```go
func (m sessionsModel) View() string {
	if m.loading && len(m.sessions) == 0 {
		return "\n" + textMutedStyle.Render("  ⠋ Loading sessions...")
	}
	if len(m.sessions) == 0 {
		return m.viewEmpty()
	}

	var b strings.Builder

	// Column headers
	projW := max(8, m.width*18/100)
	sessW := max(8, m.width*16/100)
	stateW := max(10, m.width*18/100)
	taskW := max(8, m.width*16/100)

	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %s",
		projW, "PROJECT", sessW, "SESSION", stateW, "STATE", taskW, "TASKS", "LAST ACTION")
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	// Rows
	detailLines := 0
	if m.height >= 20 {
		detailLines = 8 // space for detail card
	}
	visible := max(1, m.height-2-detailLines) // header + detail panel

	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	for i := start; i < len(m.sessions) && i < start+visible; i++ {
		s := m.sessions[i]

		icon := stateIcon(s.State)
		if s.State == "active" && m.spinnerFrame != "" {
			icon = m.spinnerFrame
		}
		stateText := stateStyle(s.State).Render(fmt.Sprintf("%s %-*s", icon, stateW-2, s.State))

		miniBar := m.renderMiniBar(s, taskW-6) // leave room for "N/M"
		taskCount := ""
		if s.Tasks != nil && s.Tasks.Total > 0 {
			taskCount = textMutedStyle.Render(fmt.Sprintf("%d/%d", s.Tasks.Completed, s.Tasks.Total))
		}

		lastAction := s.LastAction
		if lastAction == "" {
			lastAction = "—"
		}

		line := fmt.Sprintf("%-*s %-*s %s %s %s  %s",
			projW, truncate(s.ProjectName, projW),
			sessW, truncate(s.SessionName, sessW),
			stateText,
			miniBar, taskCount,
			truncate(lastAction, 30))

		if i == m.cursor {
			line = selectedRowStyle.Width(m.width).Render(line)
		}

		b.WriteString(line)
		b.WriteString("\n")
	}

	// Detail card for selected session
	if m.cursor < len(m.sessions) && m.height >= 20 {
		b.WriteString("\n")
		b.WriteString(m.viewDetailCard(m.sessions[m.cursor]))
	}

	return b.String()
}

func (m sessionsModel) viewEmpty() string {
	var b strings.Builder
	b.WriteString("\n\n")
	b.WriteString(textDimStyle.Render("          ○\n"))
	b.WriteString(textMutedStyle.Render("    No active sessions\n"))
	b.WriteString(textDimStyle.Render("    Go to "))
	b.WriteString(primaryStyle.Render("Projects"))
	b.WriteString(textDimStyle.Render(" tab and press "))
	b.WriteString(textSecondaryStyle.Render("n"))
	b.WriteString(textDimStyle.Render(" to start one"))
	return b.String()
}

func (m sessionsModel) renderMiniBar(s monitor.SessionStatus, maxW int) string {
	if s.Tasks == nil || s.Tasks.Total == 0 {
		return strings.Repeat(" ", maxW)
	}
	total := s.Tasks.Total
	barLen := min(total, maxW)
	done := s.Tasks.Completed * barLen / total
	prog := s.Tasks.InProgress * barLen / total
	pend := barLen - done - prog

	var b strings.Builder
	for i := 0; i < done; i++ {
		b.WriteString(successStyle.Render("█"))
	}
	for i := 0; i < prog; i++ {
		b.WriteString(primaryStyle.Render("█"))
	}
	for i := 0; i < pend; i++ {
		b.WriteString(textDimStyle.Render("░"))
	}
	// Pad
	rendered := b.String()
	padW := maxW - lipgloss.Width(rendered)
	if padW > 0 {
		return rendered + strings.Repeat(" ", padW)
	}
	return rendered
}

func (m sessionsModel) viewDetailCard(s monitor.SessionStatus) string {
	cardStyle := lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(m.width - 2)

	var b strings.Builder

	// Header: name + state + timer
	name := primaryStyle.Copy().Bold(true).Render(s.ProjectName + " / " + s.SessionName)
	icon := stateIcon(s.State)
	if s.State == "active" && m.spinnerFrame != "" {
		icon = m.spinnerFrame
	}
	stateText := stateStyle(s.State).Render(icon + " " + s.State)
	b.WriteString(name)
	gap := m.width - 6 - lipgloss.Width(name) - lipgloss.Width(stateText)
	if gap < 1 {
		gap = 1
	}
	b.WriteString(strings.Repeat(" ", gap))
	b.WriteString(stateText)
	b.WriteString("\n")

	// Progress bar
	if s.Tasks != nil && s.Tasks.Total > 0 {
		label := textMutedStyle.Render("Progress")
		barW := max(10, m.width-30)
		filled := s.Tasks.Completed * barW / s.Tasks.Total
		if filled > barW {
			filled = barW
		}
		bar := primaryStyle.Render(strings.Repeat("█", filled)) +
			textDimStyle.Render(strings.Repeat("░", barW-filled))
		count := textSecondaryStyle.Render(fmt.Sprintf("%d/%d done", s.Tasks.Completed, s.Tasks.Total))
		b.WriteString(label + " " + bar + " " + count + "\n")

		// Task list
		maxTasks := max(0, m.height-25)
		if maxTasks > 5 {
			maxTasks = 5
		}
		for i, item := range s.Tasks.Items {
			if i >= maxTasks {
				break
			}
			icon := taskStyle(item.Status).Render(taskIcon(item.Status))
			text := textSecondaryStyle.Render(item.Subject)
			if item.Status == "in_progress" {
				text = textPrimaryStyle.Render(item.Subject) +
					textDimStyle.Render(" — in progress")
			}
			b.WriteString(icon + " " + text + "\n")
		}
	} else {
		b.WriteString(textDimStyle.Render("No task info available") + "\n")
	}

	return cardStyle.Render(b.String())
}
```

- [ ] **Step 2: Update StatusHint**

```go
func (m sessionsModel) StatusHint() string {
	return "↑↓ navigate �� ⏎ attach · r refresh"
}
```

- [ ] **Step 3: Verify compilation and test**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go build ./... && task test`
Expected: builds, tests pass

- [ ] **Step 4: Commit**

```bash
git add -u internal/tui/sessions.go
git commit -m "feat(tui): redesign Sessions tab

Inline mini-bars for task progress, detail card with progress bar
and task list, styled empty/loading states, spinner integration."
```

---

### Task 7: TODO Tab Redesign — View and Input Cards

**Files:**
- Modify: `internal/tui/todos.go`

Rewrite View(), add input card rendering. Cascading filter will be Task 8.

- [ ] **Step 1: Rewrite View() with new styling**

Replace View() in `todos.go`. Key changes:
- Priority icons instead of text (`▲`/`■`/`▽`)
- Colored status in brackets
- Tags in accent color
- Input modes render as raised cards with labels
- Filter bar rendering is temporary (will be replaced in Task 8)
- List dimmed behind modal cards

```go
func (m todosModel) View() string {
	if m.loading && len(m.todos) == 0 {
		return "\n" + textMutedStyle.Render("  ⠋ Loading...")
	}

	var b strings.Builder

	// Filter indicator
	filterText := "all"
	if len(m.filter.Statuses) > 0 {
		filterText = primaryStyle.Render(strings.Join(m.filter.Statuses, ", "))
	}
	if len(m.filter.Tags) > 0 {
		filterText += textDimStyle.Render(" · ") + accentStyle.Render(strings.Join(m.filter.Tags, ", "))
	}
	if m.filter.Search != nil {
		filterText += textDimStyle.Render(" · ") + textMutedStyle.Render(fmt.Sprintf("search: %q", *m.filter.Search))
	}
	count := textDimStyle.Render(fmt.Sprintf("%d items", len(m.todos)))
	b.WriteString(textDimStyle.Render("Filter: ") + filterText)
	gap := m.width - lipgloss.Width("Filter: "+filterText) - lipgloss.Width(count) - 2
	if gap > 0 {
		b.WriteString(strings.Repeat(" ", gap))
	}
	b.WriteString(count + "\n")

	// Filter bar (old style — will be replaced by cascading filter in Task 8)
	if m.mode == todoFiltering {
		b.WriteString(m.viewFilterBar())
		b.WriteString("\n")
	}

	// Input card
	if m.mode == todoAdding || m.mode == todoAddingTags ||
		m.mode == todoEditing || m.mode == todoEditingTags ||
		m.mode == todoSearching {
		b.WriteString(m.viewInputCard())
		b.WriteString("\n")
	}

	if len(m.todos) == 0 {
		b.WriteString("\n")
		b.WriteString(textMutedStyle.Render("  No TODOs. Press "))
		b.WriteString(textSecondaryStyle.Render("a"))
		b.WriteString(textMutedStyle.Render(" to add one."))
		return b.String()
	}

	// Calculate visible rows
	visible := m.height - 3
	if m.mode != todoNormal {
		visible -= 5 // input card takes space
	}
	if visible < 1 {
		visible = 1
	}
	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	// Column widths
	prioW := max(4, m.width*6/100)
	statusW := max(12, m.width*14/100)
	textW := max(10, m.width*36/100)
	projW := max(8, m.width*14/100)

	// Header
	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %s",
		prioW, "PRI", statusW, "STATUS", textW, "TEXT", projW, "PROJECT", "TAGS")
	b.WriteString(headerStyle.Render(header) + "\n")

	// Dim list if in input mode
	dimmed := m.mode != todoNormal && m.mode != todoFiltering

	for i := start; i < len(m.todos) && i < start+visible; i++ {
		t := m.todos[i]

		prio := priorityStyle(t.Priority).Render(priorityIcon(t.Priority))
		statusColor := textMutedStyle
		switch t.Status {
		case "in_progress":
			statusColor = infoStyle
		case "done":
			statusColor = successStyle
		}
		statusText := statusColor.Render(fmt.Sprintf("[%-*s]", statusW-2, t.Status))

		project := "—"
		if t.ProjectName != "" {
			project = t.ProjectName
		}

		tags := ""
		if len(t.Tags) > 0 {
			tags = accentStyle.Render("#" + strings.Join(t.Tags, " #"))
		}

		line := fmt.Sprintf("%s  %s %-*s %-*s %s",
			prio, statusText, textW, truncate(t.Text, textW), projW, project, tags)

		if i == m.cursor && !dimmed {
			line = selectedRowStyle.Width(m.width).Render(line)
		} else if dimmed {
			line = textDimStyle.Render(line)
		}

		b.WriteString(line + "\n")
	}

	return b.String()
}

func (m todosModel) viewInputCard() string {
	cardStyle := lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(m.width - 2)

	var b strings.Builder
	var title string
	var step string

	switch m.mode {
	case todoAdding:
		title = "NEW TODO"
		step = "step 1/2"
	case todoAddingTags:
		title = "NEW TODO"
		step = "step 2/2"
	case todoEditing:
		title = "EDIT TODO"
		step = "step 1/2"
	case todoEditingTags:
		title = "EDIT TODO"
		step = "step 2/2"
	case todoSearching:
		title = "SEARCH"
		step = ""
	}

	b.WriteString(primaryStyle.Copy().Bold(true).Render(title) + "\n")

	isTextStep := m.mode == todoAdding || m.mode == todoEditing || m.mode == todoSearching
	isTagStep := m.mode == todoAddingTags || m.mode == todoEditingTags

	// Text field
	if isTextStep {
		label := primaryStyle.Render("▸ Text  ")
		b.WriteString(label + m.input.View() + "\n")
		if m.mode != todoSearching {
			b.WriteString(textDimStyle.Render("  Tags   comma-separated tags...") + "\n")
		}
	} else if isTagStep {
		b.WriteString(textMutedStyle.Render("  Text   ") + textSecondaryStyle.Render(m.pendingText) + "\n")
		label := primaryStyle.Render("▸ Tags  ")
		b.WriteString(label + m.input.View() + "\n")
	}

	_ = step // used in StatusHint
	return cardStyle.Render(b.String())
}
```

- [ ] **Step 2: Update StatusHint for step indicator**

```go
func (m todosModel) StatusHint() string {
	switch m.mode {
	case todoFiltering:
		return "↑↓ select · ⏎ open · esc cancel"
	case todoAdding:
		return "⏎ next step · esc cancel                                  step 1/2"
	case todoAddingTags:
		return "⏎ save · esc cancel                                       step 2/2"
	case todoEditing:
		return "⏎ next step · esc cancel                                  step 1/2"
	case todoEditingTags:
		return "⏎ save · esc cancel                                       step 2/2"
	case todoSearching:
		return "⏎ search �� esc cancel"
	}
	if m.hasActiveFilters() {
		return "↑↓ navigate · esc clear filters · f filter · / search"
	}
	return "↑↓ navigate · a add · e edit · d delete · p priority · f filter · / search"
}
```

- [ ] **Step 3: Verify compilation and test**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go build ./... && task test`
Expected: builds, tests pass

- [ ] **Step 4: Commit**

```bash
git add -u internal/tui/todos.go
git commit -m "feat(tui): redesign TODO tab view

Priority icons, colored status brackets, accent tags, input cards
with step indicator, dimmed list behind modals."
```

---

### Task 8: Cascading Filter

**Files:**
- Modify: `internal/tui/todos.go`

Replace the flat filter bar with two-level cascading filter: category selection → value toggles.

- [ ] **Step 1: Add filter level enum and update filterBarState**

Add to `todos.go`:

```go
type filterLevel int

const (
	filterLevelCategory filterLevel = iota
	filterLevelValues
)

type filterCategory int

const (
	filterCatStatus filterCategory = iota
	filterCatPriority
	filterCatTags
	filterCatClear
)
```

Replace `filterBarState`:

```go
type filterBarState struct {
	level    filterLevel
	category filterCategory // selected category at level 1
	cursor   int

	// Category level items
	categories []filterCategory

	// Values level items (populated when entering a category)
	values []string

	// Active selections
	statuses   map[string]bool
	priorities map[string]bool
	tags       map[string]bool
}
```

- [ ] **Step 2: Rewrite initFilterBar**

```go
func (m *todosModel) initFilterBar() {
	allTags, _ := m.store.ListTags()

	statuses := make(map[string]bool)
	for _, s := range m.filter.Statuses {
		statuses[s] = true
	}
	priorities := make(map[string]bool)
	// No priority filter in current TodoFilter — we'll add if needed
	tags := make(map[string]bool)
	for _, t := range m.filter.Tags {
		tags[t] = true
	}

	m.filterBar = filterBarState{
		level:      filterLevelCategory,
		cursor:     0,
		categories: []filterCategory{filterCatStatus, filterCatPriority, filterCatTags, filterCatClear},
		statuses:   statuses,
		priorities: priorities,
		tags:       tags,
	}
	_ = allTags // tags loaded on demand when entering tag category
}
```

- [ ] **Step 3: Rewrite handleFilterBar for two-level navigation**

```go
func (m todosModel) handleFilterBar(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	if m.filterBar.level == filterLevelCategory {
		return m.handleFilterCategory(msg)
	}
	return m.handleFilterValues(msg)
}

func (m todosModel) handleFilterCategory(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Esc):
		m.mode = todoNormal
		return m, nil

	case key.Matches(msg, keys.Up):
		if m.filterBar.cursor > 0 {
			m.filterBar.cursor--
		}

	case key.Matches(msg, keys.Down):
		if m.filterBar.cursor < len(m.filterBar.categories)-1 {
			m.filterBar.cursor++
		}

	case key.Matches(msg, keys.Enter):
		cat := m.filterBar.categories[m.filterBar.cursor]
		if cat == filterCatClear {
			m.filterBar.statuses = make(map[string]bool)
			m.filterBar.tags = make(map[string]bool)
			m.filter.Statuses = nil
			m.filter.Tags = nil
			m.mode = todoNormal
			m.cursor = 0
			return m, m.loadTodos
		}
		// Enter values level
		m.filterBar.level = filterLevelValues
		m.filterBar.category = cat
		m.filterBar.cursor = 0
		switch cat {
		case filterCatStatus:
			m.filterBar.values = []string{"todo", "in_progress", "done"}
		case filterCatPriority:
			m.filterBar.values = []string{"high", "medium", "low"}
		case filterCatTags:
			allTags, _ := m.store.ListTags()
			m.filterBar.values = allTags
		}
	}
	return m, nil
}

func (m todosModel) handleFilterValues(msg tea.KeyMsg) (todosModel, tea.Cmd) {
	switch {
	case key.Matches(msg, keys.Esc):
		// Back to category level
		m.filterBar.level = filterLevelCategory
		m.filterBar.cursor = int(m.filterBar.category)
		return m, nil

	case key.Matches(msg, keys.Up):
		if m.filterBar.cursor > 0 {
			m.filterBar.cursor--
		}

	case key.Matches(msg, keys.Down):
		if m.filterBar.cursor < len(m.filterBar.values)-1 {
			m.filterBar.cursor++
		}

	case key.Matches(msg, keys.Space):
		if m.filterBar.cursor < len(m.filterBar.values) {
			val := m.filterBar.values[m.filterBar.cursor]
			switch m.filterBar.category {
			case filterCatStatus:
				m.filterBar.statuses[val] = !m.filterBar.statuses[val]
			case filterCatTags:
				m.filterBar.tags[val] = !m.filterBar.tags[val]
			}
		}

	case key.Matches(msg, keys.Enter):
		// Apply filters and return to list
		m.filter.Statuses = nil
		m.filter.Tags = nil
		for s, active := range m.filterBar.statuses {
			if active {
				m.filter.Statuses = append(m.filter.Statuses, s)
			}
		}
		for t, active := range m.filterBar.tags {
			if active {
				m.filter.Tags = append(m.filter.Tags, t)
			}
		}
		m.mode = todoNormal
		m.cursor = 0
		return m, m.loadTodos
	}
	return m, nil
}
```

- [ ] **Step 4: Replace viewFilterBar with cascading version**

```go
func (m todosModel) viewFilterBar() string {
	cardStyle := lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(m.width - 2)

	var b strings.Builder

	if m.filterBar.level == filterLevelCategory {
		b.WriteString(primaryStyle.Copy().Bold(true).Render("FILTER BY") + "\n")

		catNames := []string{"Status", "Priority", "Tags", "✕ Clear all filters"}
		catPreviews := []string{
			"todo, in_progress, done",
			"high, medium, low",
			fmt.Sprintf("%d tags", len(m.filterBar.tags)),
			"",
		}

		for i, name := range catNames {
			if i == m.filterBar.cursor {
				line := primaryStyle.Render("▸ " + name)
				if catPreviews[i] != "" {
					gap := m.width - 8 - lipgloss.Width(name) - len(catPreviews[i])
					if gap < 2 {
						gap = 2
					}
					line += strings.Repeat(" ", gap) + textDimStyle.Render(catPreviews[i])
				}
				b.WriteString(line + "\n")
			} else if i == len(catNames)-1 {
				b.WriteString(errorStyle.Render("  " + name) + "\n")
			} else {
				line := textSecondaryStyle.Render("  " + name)
				if catPreviews[i] != "" {
					gap := m.width - 8 - lipgloss.Width(name) - len(catPreviews[i])
					if gap < 2 {
						gap = 2
					}
					line += strings.Repeat(" ", gap) + textDimStyle.Render(catPreviews[i])
				}
				b.WriteString(line + "\n")
			}
		}
	} else {
		// Values level with breadcrumb
		catName := ""
		accentColor := primaryStyle
		switch m.filterBar.category {
		case filterCatStatus:
			catName = "STATUS"
		case filterCatPriority:
			catName = "PRIORITY"
		case filterCatTags:
			catName = "TAGS"
			accentColor = accentStyle
		}
		breadcrumb := textDimStyle.Render("FILTER BY") + textDimStyle.Render(" › ") +
			accentColor.Copy().Bold(true).Render(catName)
		b.WriteString(breadcrumb + "\n")

		for i, val := range m.filterBar.values {
			active := false
			switch m.filterBar.category {
			case filterCatStatus:
				active = m.filterBar.statuses[val]
			case filterCatTags:
				active = m.filterBar.tags[val]
			}

			icon := textDimStyle.Render("○")
			label := textMutedStyle.Render(val)
			if active {
				icon = accentColor.Render("●")
				label = textSecondaryStyle.Render(val)
			}

			if i == m.filterBar.cursor {
				b.WriteString(selectedRowStyle.Width(m.width - 4).Render(icon + " " + label) + "\n")
			} else {
				b.WriteString("  " + icon + " " + label + "\n")
			}
		}
	}

	return cardStyle.Render(b.String())
}
```

- [ ] **Step 5: Update StatusHint for filter levels**

```go
// In StatusHint(), update the todoFiltering case:
case todoFiltering:
	if m.filterBar.level == filterLevelCategory {
		return "↑↓ select · ⏎ open · esc cancel"
	}
	return "↑↓ select · space toggle · ⏎ apply · esc back"
```

- [ ] **Step 6: Verify compilation and test**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go build ./... && task test`
Expected: builds, tests pass

- [ ] **Step 7: Commit**

```bash
git add -u internal/tui/todos.go
git commit -m "feat(tui): cascading two-level filter for TODO tab

Category selection (Status/Priority/Tags/Clear) then value toggles.
Breadcrumb navigation, live list updates, accent colors for tags."
```

---

### Task 9: Projects Tab Redesign — Smart Inputs

**Files:**
- Modify: `internal/tui/projects.go`

Rewrite View(), add toggle type selector, container autocomplete dropdown, smart defaults.

- [ ] **Step 1: Add type toggle and container list to model**

Add fields to `projectsModel`:

```go
type projectsModel struct {
	store       *db.Store
	projects    []db.Project
	cursor      int
	width       int
	height      int
	mode        projectMode
	confirmName string
	form        [formFieldCount]textinput.Model
	focusIndex  int
	formErr     string
	newProject  *db.Project
	loading     bool

	// Smart input state
	containers       []containerInfo // cached from docker ps
	containerCursor  int
	showContainerDDn bool // dropdown visible
}

type containerInfo struct {
	name   string
	status string // "running", "exited", etc
}
```

- [ ] **Step 2: Add container loading command**

```go
type containersMsg []containerInfo

func loadContainers() tea.Msg {
	out, err := exec.Command("docker", "ps", "--format", "{{.Names}}\t{{.Status}}").Output()
	if err != nil {
		return containersMsg(nil)
	}
	var containers []containerInfo
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) >= 1 && parts[0] != "" {
			status := "running"
			if len(parts) >= 2 {
				status = parts[1]
			}
			containers = append(containers, containerInfo{name: parts[0], status: status})
		}
	}
	return containersMsg(containers)
}
```

Handle in Update():
```go
case containersMsg:
	m.containers = []containerInfo(msg)
	return m, nil
```

- [ ] **Step 3: Rewrite initForm with smart defaults**

```go
func (m *projectsModel) initForm() {
	for i := range m.form {
		m.form[i] = textinput.New()
		m.form[i].CharLimit = 200
	}
	m.form[formName].Placeholder = "project name"
	m.form[formType].SetValue("docker") // toggle, not text input
	m.form[formContainer].Placeholder = "select container..."
	m.form[formWorkDir].Placeholder = "/workspace"
	m.form[formWorkDir].SetValue("/workspace")
	m.form[formStatusDir].Placeholder = status.DefaultStatusDir
	m.form[formStatusDir].SetValue(status.DefaultStatusDir)
	m.focusIndex = 0
	m.form[formName].Focus()
	m.formErr = ""
	m.containerCursor = 0
	m.showContainerDDn = false
}
```

- [ ] **Step 4: Rewrite handleForm for toggle and autocomplete**

Key changes in handleForm():
- On Type field: Space/←/→ toggles between "docker" and "local", updates defaults
- On Container field: show dropdown, filter by typed text, ↑↓ navigate, Enter select
- Tab still cycles through fields

```go
func (m projectsModel) handleForm(msg tea.KeyMsg) (projectsModel, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = projectNormal
		m.formErr = ""
		m.showContainerDDn = false
		return m, nil

	case "enter":
		if m.focusIndex == formContainer && m.showContainerDDn {
			// Select container from dropdown
			filtered := m.filteredContainers()
			if m.containerCursor < len(filtered) {
				m.form[formContainer].SetValue(filtered[m.containerCursor].name)
				m.showContainerDDn = false
			}
			return m, nil
		}
		return m.submitForm()

	case " ":
		if m.focusIndex == formType {
			if m.form[formType].Value() == "docker" {
				m.form[formType].SetValue("local")
				m.form[formContainer].SetValue("")
				m.form[formWorkDir].SetValue("~/")
			} else {
				m.form[formType].SetValue("docker")
				m.form[formWorkDir].SetValue("/workspace")
			}
			return m, nil
		}

	case "left", "right":
		if m.focusIndex == formType {
			if m.form[formType].Value() == "docker" {
				m.form[formType].SetValue("local")
				m.form[formContainer].SetValue("")
				m.form[formWorkDir].SetValue("~/")
			} else {
				m.form[formType].SetValue("docker")
				m.form[formWorkDir].SetValue("/workspace")
			}
			return m, nil
		}

	case "tab", "shift+tab":
		m.showContainerDDn = false

		if msg.String() == "tab" {
			m.focusIndex = (m.focusIndex + 1) % formFieldCount
		} else {
			m.focusIndex = (m.focusIndex - 1 + formFieldCount) % formFieldCount
		}

		// Skip Container when type is local
		if m.focusIndex == formContainer && m.form[formType].Value() == "local" {
			if msg.String() == "tab" {
				m.focusIndex = formWorkDir
			} else {
				m.focusIndex = formType
			}
		}

		// Skip Type text editing (it's a toggle)
		for i := range m.form {
			if i == m.focusIndex {
				m.form[i].Focus()
			} else {
				m.form[i].Blur()
			}
		}

		// Show container dropdown when focusing container field
		if m.focusIndex == formContainer {
			m.showContainerDDn = true
			m.containerCursor = 0
		}

		return m, textinput.Blink

	case "up":
		if m.focusIndex == formContainer && m.showContainerDDn {
			if m.containerCursor > 0 {
				m.containerCursor--
			}
			return m, nil
		}

	case "down":
		if m.focusIndex == formContainer && m.showContainerDDn {
			filtered := m.filteredContainers()
			if m.containerCursor < len(filtered)-1 {
				m.containerCursor++
			}
			return m, nil
		}
	}

	// Update text input (skip for Type field — it's a toggle)
	if m.focusIndex != formType {
		var cmd tea.Cmd
		m.form[m.focusIndex], cmd = m.form[m.focusIndex].Update(msg)

		// Update container dropdown filter
		if m.focusIndex == formContainer {
			m.containerCursor = 0
			m.showContainerDDn = true
		}

		return m, cmd
	}
	return m, nil
}

func (m projectsModel) filteredContainers() []containerInfo {
	query := strings.ToLower(m.form[formContainer].Value())
	if query == "" {
		return m.containers
	}
	var filtered []containerInfo
	for _, c := range m.containers {
		if strings.Contains(strings.ToLower(c.name), query) {
			filtered = append(filtered, c)
		}
	}
	return filtered
}
```

- [ ] **Step 5: Rewrite View() with new styling**

Replace View() with new rendering: browser tabs (from chrome), raised cards for form/confirm/setup, toggle type, container dropdown.

```go
func (m projectsModel) View() string {
	if m.loading && len(m.projects) == 0 {
		return "\n" + textMutedStyle.Render("  ⠋ Loading projects...")
	}

	var b strings.Builder

	// Confirmation card
	if m.mode == projectConfirming {
		b.WriteString(m.viewConfirmCard())
		b.WriteString("\n")
	}

	// Add form card
	if m.mode == projectAdding {
		b.WriteString(m.viewFormCard())
		b.WriteString("\n")
	}

	// Setup prompt card
	if m.mode == projectSetupPrompt && m.newProject != nil {
		b.WriteString(m.viewSetupCard())
		return b.String()
	}

	if len(m.projects) == 0 && m.mode == projectNormal {
		b.WriteString("\n")
		b.WriteString(textMutedStyle.Render("  No projects. Press "))
		b.WriteString(textSecondaryStyle.Render("a"))
		b.WriteString(textMutedStyle.Render(" to add one."))
		return b.String()
	}

	// Column widths
	nameW := max(8, m.width*20/100)
	typeW := max(6, m.width*8/100)
	contW := max(12, m.width*18/100)
	workW := max(10, m.width*22/100)

	// Header
	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %s",
		nameW, "NAME", typeW, "TYPE", contW, "CONTAINER", workW, "WORK DIR", "STATUS DIR")
	b.WriteString(headerStyle.Render(header) + "\n")

	visible := m.height - 3
	if m.mode != projectNormal {
		visible -= 8
	}
	if visible < 1 {
		visible = 1
	}
	start := 0
	if m.cursor >= visible {
		start = m.cursor - visible + 1
	}

	dimmed := m.mode != projectNormal

	for i := start; i < len(m.projects) && i < start+visible; i++ {
		p := m.projects[i]

		containerID := "—"
		if p.ContainerID != nil {
			containerID = *p.ContainerID
		}

		typeStyle := infoStyle  // docker = blue
		if p.Type == "local" {
			typeStyle = successStyle // local = green
		}

		line := fmt.Sprintf("%-*s %s %-*s %-*s %s",
			nameW, truncate(p.Name, nameW),
			typeStyle.Render(fmt.Sprintf("%-*s", typeW, p.Type)),
			contW, truncate(containerID, contW),
			workW, truncate(p.WorkDir, workW),
			truncate(p.StatusDir, 20))

		if i == m.cursor && !dimmed {
			line = selectedRowStyle.Width(m.width).Render(line)
		} else if dimmed {
			line = textDimStyle.Render(line)
		}

		b.WriteString(line + "\n")
	}

	return b.String()
}

func (m projectsModel) viewFormCard() string {
	cardStyle := lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorBorder).
		Padding(0, 1).
		Width(m.width - 2)

	var b strings.Builder
	b.WriteString(primaryStyle.Copy().Bold(true).Render("NEW PROJECT") + "\n")

	labels := []string{"Name", "Type", "Container", "Work Dir", "Status Dir"}
	for i, label := range labels {
		if i == formContainer && m.form[formType].Value() == "local" {
			continue
		}

		prefix := "  "
		labelStyle := textMutedStyle
		if i == m.focusIndex {
			prefix = primaryStyle.Render("▸ ")
			labelStyle = primaryStyle
		}

		fieldLabel := labelStyle.Render(fmt.Sprintf("%-10s", label))

		if i == formType {
			// Toggle selector
			dockerStyle := textDimStyle
			localStyle := textDimStyle
			if m.form[formType].Value() == "docker" {
				dockerStyle = primaryStyle
			} else {
				localStyle = primaryStyle
			}
			toggle := lipgloss.NewStyle().
				Border(lipgloss.NormalBorder()).
				BorderForeground(colorBorder).
				Render(dockerStyle.Render(" docker ") + localStyle.Render(" local "))

			hint := ""
			if i == m.focusIndex {
				hint = textDimStyle.Render(" space/←→ toggle")
			}
			b.WriteString(prefix + fieldLabel + " " + toggle + hint + "\n")
		} else if i == formContainer && m.showContainerDDn {
			// Container with dropdown
			b.WriteString(prefix + fieldLabel + " " + m.form[i].View() + "\n")
			filtered := m.filteredContainers()
			if len(filtered) > 0 {
				maxShow := min(5, len(filtered))
				for j := 0; j < maxShow; j++ {
					c := filtered[j]
					name := c.name
					st := successStyle.Render("running")
					if !strings.Contains(c.status, "Up") {
						st = textDimStyle.Render("stopped")
					}
					if j == m.containerCursor {
						line := selectedRowStyle.Width(m.width - 18).
							Render(name + "  " + st)
						b.WriteString("              " + line + "\n")
					} else {
						b.WriteString("              " + textSecondaryStyle.Render(name) + "  " + st + "\n")
					}
				}
			}
		} else {
			// Regular text input
			defaultHint := ""
			if i == formWorkDir || i == formStatusDir {
				val := m.form[i].Value()
				if val != "" && !m.form[i].Focused() {
					defaultHint = textDimStyle.Render(" (default)")
				}
			}
			b.WriteString(prefix + fieldLabel + " " + m.form[i].View() + defaultHint + "\n")
		}
	}

	if m.formErr != "" {
		b.WriteString("\n" + errorStyle.Render(m.formErr) + "\n")
	}

	return cardStyle.Render(b.String())
}

func (m projectsModel) viewConfirmCard() string {
	cardStyle := lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("210")). // error-tinted
		Padding(0, 1).
		Width(m.width - 2)

	var b strings.Builder
	b.WriteString(errorStyle.Render(fmt.Sprintf("Delete project %q?", m.confirmName)) + "\n")
	b.WriteString(textDimStyle.Render("This will not remove the container or files.") + "\n")
	b.WriteString(textMutedStyle.Render("Press ") + errorStyle.Render("y") +
		textMutedStyle.Render(" to confirm · ") + textSecondaryStyle.Render("n") +
		textMutedStyle.Render(" / esc to cancel"))
	return cardStyle.Render(b.String())
}

func (m projectsModel) viewSetupCard() string {
	cardStyle := lipgloss.NewStyle().
		Background(colorBgDetail).
		Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("79")). // success-tinted
		Padding(0, 1).
		Width(m.width - 2)

	var b strings.Builder
	b.WriteString(successStyle.Render(fmt.Sprintf("✓ Project %q created", m.newProject.Name)) + "\n")
	b.WriteString(textSecondaryStyle.Render("Run setup to install hooks and configure the container?") + "\n")
	b.WriteString(textMutedStyle.Render("Press ") + successStyle.Render("y") +
		textMutedStyle.Render(" to setup · ") + textSecondaryStyle.Render("n") +
		textMutedStyle.Render(" to skip"))
	return cardStyle.Render(b.String())
}
```

- [ ] **Step 6: Load containers when opening add form**

In Update(), where `key.Matches(msg, keys.Add)`:
```go
case key.Matches(msg, keys.Add):
	m.mode = projectAdding
	m.initForm()
	return m, tea.Batch(textinput.Blink, func() tea.Msg { return loadContainers() })
```

- [ ] **Step 7: Update StatusHint**

```go
func (m projectsModel) StatusHint() string {
	if m.mode == projectAdding {
		return fmt.Sprintf("tab next field · ⏎ save · esc cancel                        field %d/%d",
			m.focusIndex+1, formFieldCount)
	}
	if m.mode == projectConfirming {
		return "y confirm · n/esc cancel"
	}
	if m.mode == projectSetupPrompt {
		return "y run setup · n skip"
	}
	return "↑↓ navigate · a add · n new session · d delete · s setup"
}
```

- [ ] **Step 8: Verify compilation and test**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go build ./... && task test`
Expected: builds, tests pass

- [ ] **Step 9: Commit**

```bash
git add -u internal/tui/projects.go
git commit -m "feat(tui): redesign Projects tab with smart inputs

Toggle type selector, container autocomplete from docker ps,
smart defaults, styled confirmation/setup cards."
```

---

### Task 10: Responsive Behavior

**Files:**
- Modify: `internal/tui/sessions.go`
- Modify: `internal/tui/todos.go`
- Modify: `internal/tui/projects.go`

Add width/height breakpoint handling to all tab View() methods.

- [ ] **Step 1: Add responsive column hiding to Sessions tab**

At the start of `sessions.go` View(), add breakpoint logic:

```go
showTasks := m.width >= 80
showLastAction := m.width >= 100

// Adjust column widths based on available space
projW := max(8, m.width*18/100)
sessW := max(8, m.width*16/100)
stateW := max(10, m.width*18/100)
taskW := 0
if showTasks {
	taskW = max(8, m.width*16/100)
}
```

Conditionally skip TASKS and LAST ACTION columns in header and rows when width is narrow.

Detail panel: only show if `m.height >= 20`. Only show progress bar (no task list) if `m.height < 30`.

- [ ] **Step 2: Add responsive column hiding to TODO tab**

```go
showProject := m.width >= 100
showTags := m.width >= 120
```

Hide PROJECT and TAGS columns at narrow widths. TEXT column expands to fill.

- [ ] **Step 3: Add responsive column hiding to Projects tab**

```go
showStatusDir := m.width >= 120
showWorkDir := m.width >= 100
```

Hide STATUS DIR first, then WORK DIR at very narrow widths.

- [ ] **Step 4: Verify at different sizes**

Run the app and resize terminal to verify layout at 70, 80, 100, 120+ columns.

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && go build ./... && task test`
Expected: builds, tests pass

- [ ] **Step 5: Commit**

```bash
git add -u internal/tui/
git commit -m "feat(tui): responsive layout with width/height breakpoints

Columns hide right-to-left at narrow widths.
Detail panel adapts by height. Tab counts hidden at <90 cols."
```

---

### Task 11: Final Cleanup and Verification

**Files:**
- All files in `internal/tui/`

- [ ] **Step 1: Verify styles.go is deleted**

```bash
test ! -f internal/tui/styles.go && echo "OK: styles.go deleted"
```

- [ ] **Step 2: Run full test suite**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && task test`
Expected: all tests PASS

- [ ] **Step 3: Run linter**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && task lint`
Expected: clean

- [ ] **Step 4: Build and smoke test**

Run: `cd /Users/aboba/Garbage/TestProjects/aimux && task build`
Expected: binary builds clean

Launch and visually verify:
- Header bar with logo, session counters, uptime
- Browser tabs with counts
- Content panel with borders
- Status bar pill
- Row selection with left border
- Sessions: spinner on active, mini-bars, detail card
- TODO: priority icons, cascading filter (f → category → values)
- Projects: type toggle, container dropdown
- Help panel (?) non-blocking, contextual
- Resize terminal: columns hide/show, detail panel adapts

- [ ] **Step 5: Final commit if any cleanup needed**

```bash
git add -u internal/tui/
git commit -m "chore(tui): cleanup after redesign

Remove unused code, fix lint issues."
```
