package flash

import (
	"sync"

	"runwaylights/internal/model"
)

type Sequencer struct {
	mu      sync.Mutex
	phase   model.FlashPhase
	pattern []string
	step    int
}

func NewSequencer() *Sequencer {
	return &Sequencer{phase: model.FlashIdle}
}

func (s *Sequencer) Arm(pattern []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pattern = pattern
	s.step = 0
	s.phase = model.FlashArming
}

func (s *Sequencer) Activate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.phase = model.FlashFlashing
}

func (s *Sequencer) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pattern = nil
	s.step = 0
	s.phase = model.FlashIdle
}

func (s *Sequencer) Phase() model.FlashPhase {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.phase
}

func (s *Sequencer) Pattern() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.pattern))
	copy(out, s.pattern)
	return out
}

func (s *Sequencer) Steps() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.step
}

func (s *Sequencer) Next() (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.phase != model.FlashFlashing || s.step >= len(s.pattern) {
		return "", false
	}
	id := s.pattern[s.step]
	s.step++
	return id, true
}
