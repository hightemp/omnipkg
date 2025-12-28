package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"sync/atomic"
)

// Broker implements a minimal SSE broadcaster.
// It stores no history; consumers should fetch job state via REST.
type Broker struct {
	mu    sync.RWMutex
	subs  map[uint64]chan []byte
	next  atomic.Uint64
	drops atomic.Uint64
}

func NewBroker() *Broker {
	return &Broker{subs: map[uint64]chan []byte{}}
}

func (b *Broker) Subscribe(ctx context.Context, buf int) <-chan []byte {
	if buf <= 0 {
		buf = 64
	}
	id := b.next.Add(1)
	ch := make(chan []byte, buf)

	b.mu.Lock()
	b.subs[id] = ch
	b.mu.Unlock()

	go func() {
		<-ctx.Done()
		b.mu.Lock()
		if c, ok := b.subs[id]; ok {
			delete(b.subs, id)
			close(c)
		}
		b.mu.Unlock()
	}()

	return ch
}

func (b *Broker) Broadcast(event string, payload any) {
	if event == "" {
		event = "message"
	}
	data, err := json.Marshal(payload)
	if err != nil {
		// Best-effort: if marshal fails, send an error string.
		data = []byte(fmt.Sprintf("{\"error\":%q}", err.Error()))
	}
	frame := make([]byte, 0, len(event)+len(data)+32)
	frame = append(frame, []byte("event: ")...)
	frame = append(frame, []byte(event)...)
	frame = append(frame, '\n')
	frame = append(frame, []byte("data: ")...)
	frame = append(frame, data...)
	frame = append(frame, []byte("\n\n")...)

	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subs {
		select {
		case ch <- frame:
		default:
			b.drops.Add(1)
		}
	}
}
