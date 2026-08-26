package event

import (
	"sync"

	"runwaylights/internal/model"
)

type Handler func(model.Event)

type Bus struct {
	mu      sync.Mutex
	seq     int64
	subs    map[string][]Handler
	history []model.Event
}

func NewBus() *Bus {
	return &Bus{
		subs:    make(map[string][]Handler),
		history: make([]model.Event, 0, 64),
	}
}

func (b *Bus) Subscribe(topic string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[topic] = append(b.subs[topic], handler)
}

func (b *Bus) Publish(e model.Event) int64 {
	b.mu.Lock()
	if e.Seq == 0 {
		b.seq++
		e.Seq = b.seq
	}
	handlers := make([]Handler, 0, 8)
	for _, topic := range []string{e.Kind, "all"} {
		handlers = append(handlers, b.subs[topic]...)
	}
	b.history = append(b.history, e)
	if len(b.history) > 256 {
		b.history = b.history[len(b.history)-256:]
	}
	b.mu.Unlock()
	for _, handler := range handlers {
		handler(e)
	}
	return e.Seq
}

func (b *Bus) LastSeq() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.seq
}

func (b *Bus) History(limit int) []model.Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if limit <= 0 || limit > len(b.history) {
		limit = len(b.history)
	}
	start := len(b.history) - limit
	out := make([]model.Event, limit)
	copy(out, b.history[start:])
	return out
}
