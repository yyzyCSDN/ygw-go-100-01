package alarm

import "sync"

type Policy struct {
	mu     sync.Mutex
	active map[string]bool
}

func NewPolicy() *Policy {
	return &Policy{
		active: make(map[string]bool),
	}
}

func (p *Policy) Acquire(circuitID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.active[circuitID] = true
}

func (p *Policy) Release(circuitID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.active, circuitID)
}

func (p *Policy) Active(circuitID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.active[circuitID]
}
