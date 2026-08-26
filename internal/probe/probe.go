package probe

import (
	"context"
	"errors"
	"sync"

	"runwaylights/internal/model"
)

type Probe interface {
	Ping(ctx context.Context, id string) error
}

type Sim struct {
	mu       sync.Mutex
	failures map[string]bool
	confirms map[string]chan struct{}
}

func NewSim() *Sim {
	return &Sim{
		failures: make(map[string]bool),
		confirms: make(map[string]chan struct{}),
	}
}

func (s *Sim) SetFailure(id string, fail bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failures[id] = fail
}

func (s *Sim) BlockConfirm(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.confirms[id]; !exists {
		s.confirms[id] = make(chan struct{})
	}
}

func (s *Sim) failing(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failures[id]
}

func (s *Sim) Ping(ctx context.Context, id string) error {
	if s.failing(id) {
		return errors.New("circuit unreachable")
	}
	return nil
}

func (s *Sim) Apply(id string, grade model.Grade) error {
	if s.failing(id) {
		return errors.New("device apply rejected")
	}
	return nil
}

func (s *Sim) Confirm(ctx context.Context, id string) error {
	s.mu.Lock()
	channel, blocked := s.confirms[id]
	failing := s.failures[id]
	s.mu.Unlock()
	if failing {
		return errors.New("device confirm rejected")
	}
	if blocked {
		select {
		case <-channel:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}
