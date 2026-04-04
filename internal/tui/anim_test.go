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
	p := newPulse(3)
	if !p.active() {
		t.Error("new pulse should be active")
	}
	for i := 0; i < 6; i++ {
		p.tick()
	}
	if p.active() {
		t.Error("pulse should be inactive after 3 blinks")
	}
}

func TestPulseHighlight(t *testing.T) {
	p := newPulse(2)
	if !p.highlight() {
		t.Error("tick 0: should highlight")
	}
	p.tick()
	if p.highlight() {
		t.Error("tick 1: should not highlight")
	}
	p.tick()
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
