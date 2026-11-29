// Package feed is the single source of truth: one live data source that all
// three transports (REST poll, gRPC stream, SSE push) read from. The point of
// the project is that the *source* is identical; only how we expose it differs.
package feed

import (
	"context"
	"math"
	"math/rand"
	"sync"
	"time"
)

// Reading is one sample from the feed.
type Reading struct {
	Seq            int64   `json:"seq"`
	Value          float64 `json:"value"`
	ProducedUnixMs int64   `json:"producedUnixMs"`
}

// Feed produces a new Reading on a fixed interval and lets callers either read
// the latest value (pull) or subscribe to every new value (push).
type Feed struct {
	mu       sync.RWMutex
	latest   Reading
	subs     map[chan Reading]struct{}
	interval time.Duration
}

// New creates a Feed that emits a reading every interval.
func New(interval time.Duration) *Feed {
	return &Feed{
		subs:     make(map[chan Reading]struct{}),
		interval: interval,
	}
}

// Run produces readings until ctx is cancelled. Run it in its own goroutine.
func (f *Feed) Run(ctx context.Context) {
	t := time.NewTicker(f.interval)
	defer t.Stop()

	var seq int64
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			seq++
			r := Reading{
				Seq:            seq,
				Value:          100 + 10*math.Sin(float64(seq)/10) + rand.Float64(),
				ProducedUnixMs: time.Now().UnixMilli(),
			}

			f.mu.Lock()
			f.latest = r
			for ch := range f.subs {
				// Non-blocking send: a slow subscriber drops a reading rather
				// than stalling the whole feed. Backpressure, made visible.
				select {
				case ch <- r:
				default:
				}
			}
			f.mu.Unlock()
		}
	}
}

// Latest returns the most recent reading. This is what a REST poll serves.
func (f *Feed) Latest() Reading {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.latest
}

// Subscribe returns a channel that receives every new reading, plus a cancel
// func to unsubscribe. This is what the gRPC stream and SSE push serve.
func (f *Feed) Subscribe() (<-chan Reading, func()) {
	ch := make(chan Reading, 8)

	f.mu.Lock()
	f.subs[ch] = struct{}{}
	f.mu.Unlock()

	var once sync.Once
	cancel := func() {
		once.Do(func() {
			f.mu.Lock()
			delete(f.subs, ch)
			close(ch)
			f.mu.Unlock()
		})
	}
	return ch, cancel
}
