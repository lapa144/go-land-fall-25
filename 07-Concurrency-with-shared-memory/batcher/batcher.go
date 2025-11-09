//go:build !solution

package batcher

import (
	"sync"

	"gitlab.com/slon/shad-go/07-Concurrency-with-shared-memory/batcher/slow"
)

type batch struct {
	done chan struct{}
	val  any
}

type Batcher struct {
	mu       sync.Mutex
	sv       *slow.Value
	inflight *batch
	next     *batch
}

func NewBatcher(v *slow.Value) *Batcher { return &Batcher{sv: v} }

func (b *Batcher) Store(x any) { b.sv.Store(x) }

func (b *Batcher) Load() any {
	b.mu.Lock()

	if cur := b.inflight; cur != nil {
		if b.next == nil {
			b.next = &batch{done: make(chan struct{})}
		}

		n := b.next
		b.mu.Unlock()
		<-n.done

		return n.val
	}

	cur := &batch{done: make(chan struct{})}
	b.inflight = cur
	b.mu.Unlock()

	for {
		val := b.sv.Load()

		b.mu.Lock()

		cur.val = val
		close(cur.done)

		if n := b.next; n != nil {
			b.inflight = n
			b.next = nil
			cur = n

			b.mu.Unlock()

			continue
		}

		b.inflight = nil
		b.mu.Unlock()

		return val
	}
}
