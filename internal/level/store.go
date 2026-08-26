package level

import (
	"sync"

	"runwaylights/internal/model"
)

type Store struct {
	mu           sync.Mutex
	grade        model.Grade
	snapshot     map[string]bool
	lastEventSeq int64
}

func NewStore(grade model.Grade) *Store {
	return &Store{
		grade:    model.NormalizeGrade(grade),
		snapshot: make(map[string]bool),
	}
}

func (s *Store) Current() model.Grade {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.grade
}

func (s *Store) SetGrade(grade model.Grade) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.grade = model.NormalizeGrade(grade)
}

func (s *Store) RecordFault(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot[id] = true
}

func (s *Store) RecordRecover(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot[id] = false
}

func (s *Store) Snapshot() map[string]bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]bool, len(s.snapshot))
	for id, fault := range s.snapshot {
		out[id] = fault
	}
	return out
}

func (s *Store) SetLastEventSeq(seq int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastEventSeq = seq
}

func (s *Store) LastEventSeq() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastEventSeq
}
