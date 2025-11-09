//go:build !solution

package batcher

import (
	"sync"

	"gitlab.com/slon/shad-go/07-Concurrency-with-shared-memory/batcher/slow"
)

type batch struct {
	done chan struct{}
	val  any
	ver  uint64
}
type Batcher struct {
	mu       sync.Mutex
	sv       *slow.Value
	inflight *batch
	ver      uint64
}

func NewBatcher(v *slow.Value) *Batcher {
	return &Batcher{sv: v}
}

func (b *Batcher) Store(x any) {
	b.sv.Store(x)
	b.mu.Lock()
	b.ver++
	b.mu.Unlock()
}

func (b *Batcher) Load() any {
	b.mu.Lock()
	target := b.ver

	if cur := b.inflight; cur != nil && cur.ver >= target {
		done := cur.done

		b.mu.Unlock()
		<-done

		return cur.val
	}

	bt := &batch{done: make(chan struct{}), ver: target}
	b.inflight = bt
	b.mu.Unlock()

	val := b.sv.Load()

	b.mu.Lock()

	bt.val = val
	close(bt.done)

	if b.inflight == bt {
		b.inflight = nil
	}

	b.mu.Unlock()

	return val
}
