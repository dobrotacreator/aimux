package tui

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// --- Tick messages ---

type animTickMsg time.Time  //nolint:unused // used in Task 4 (app.go)
type timerTickMsg time.Time //nolint:unused // used in Task 4 (app.go)

func animTickCmd() tea.Cmd { //nolint:unused // used in Task 4 (app.go)
	return tea.Tick(80*time.Millisecond, func(t time.Time) tea.Msg {
		return animTickMsg(t)
	})
}

func timerTickCmd() tea.Cmd { //nolint:unused // used in Task 4 (app.go)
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

// --- Pulse ---

type pulse struct {
	total    int
	ticksRem int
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

// --- Fade ---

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

// --- Aggregated Animation State ---

type animState struct { //nolint:unused // used in Task 4 (app.go)
	spinner   spinner
	startTime time.Time
	elapsed   time.Duration
}

func newAnimState() animState { //nolint:unused // used in Task 4 (app.go)
	return animState{
		spinner:   newSpinner(),
		startTime: time.Now(),
	}
}

func (a *animState) tickAnim() { //nolint:unused // used in Task 4 (app.go)
	a.spinner.tick()
}

func (a *animState) tickTimer() { //nolint:unused // used in Task 4 (app.go)
	a.elapsed = time.Since(a.startTime)
}

func (a *animState) uptime() string { //nolint:unused // used in Task 4 (app.go)
	d := a.elapsed
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh%02dm", h, m)
	}
	return fmt.Sprintf("%dm%02ds", m, s)
}
