package probe

import (
	"sync"
	"time"
)

type Policy struct {
	mu       sync.Mutex
	interval time.Duration
	retry    map[string]time.Time
	last     map[string]time.Time
}

func NewPolicy(interval time.Duration) *Policy {
	return &Policy{
		interval: interval,
		retry:    make(map[string]time.Time),
		last:     make(map[string]time.Time),
	}
}

func (p *Policy) Interval() time.Duration {
	return p.interval
}

func (p *Policy) Due(id string, now time.Time) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	deadline, ok := p.retry[id]
	if ok && now.Before(deadline) {
		return false
	}
	last, ok := p.last[id]
	return !ok || now.Sub(last) >= p.interval
}

func (p *Policy) Note(id string, failed bool, now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.last[id] = now
	if failed {
		p.retry[id] = now.Add(p.interval / 2)
	} else {
		delete(p.retry, id)
	}
}
