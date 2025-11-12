//go:build !solution

package pubsub

import (
	"context"
	"errors"
	"sync"
)

var _ Subscription = (*MySubscription)(nil)

type MySubscription struct {
	ps   *MyPubSub
	subj string
	cb   MsgHandler

	mu     sync.Mutex
	cond   *sync.Cond
	q      []interface{}
	closed bool

	once sync.Once
}

var _ PubSub = (*MyPubSub)(nil)

type MyPubSub struct {
	mu     sync.Mutex
	closed bool
	subs   map[string]map[*MySubscription]struct{}
	wg     sync.WaitGroup
}

func NewPubSub() PubSub {
	newPubSub := &MyPubSub{
		subs: make(map[string]map[*MySubscription]struct{}),
	}

	return newPubSub
}

func (p *MyPubSub) Subscribe(subj string, cb MsgHandler) (Subscription, error) {
	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		return nil, errors.New("pubsub closed")
	}

	s := &MySubscription{
		ps:   p,
		subj: subj,
		cb:   cb,
	}
	s.cond = sync.NewCond(&s.mu)

	if p.subs == nil {
		p.subs = make(map[string]map[*MySubscription]struct{})
	}

	if p.subs[subj] == nil {
		p.subs[subj] = make(map[*MySubscription]struct{})
	}

	p.subs[subj][s] = struct{}{}

	p.wg.Add(1)
	p.mu.Unlock()

	go func(s *MySubscription) {
		defer p.wg.Done()

		for {
			s.mu.Lock()

			for len(s.q) == 0 && !s.closed {
				s.cond.Wait()
			}

			if len(s.q) == 0 && s.closed {
				s.mu.Unlock()
				return
			}

			msg := s.q[0]
			s.q = s.q[1:]
			s.mu.Unlock()

			s.cb(msg)
		}
	}(s)

	return s, nil
}

func (p *MyPubSub) Publish(subj string, msg interface{}) error {
	p.mu.Lock()

	if p.closed {
		p.mu.Unlock()
		return errors.New("pubsub closed")
	}

	m := p.subs[subj]
	if len(m) == 0 {
		p.mu.Unlock()
		return nil
	}

	list := make([]*MySubscription, 0, len(m))
	for s := range m {
		list = append(list, s)
	}

	p.mu.Unlock()

	for _, s := range list {
		s.mu.Lock()

		if !s.closed {
			s.q = append(s.q, msg)
			s.cond.Signal()
		}

		s.mu.Unlock()
	}

	return nil
}

func (s *MySubscription) Unsubscribe() {
	s.once.Do(func() {
		s.ps.mu.Lock()

		if m, ok := s.ps.subs[s.subj]; ok {
			delete(m, s)

			if len(m) == 0 {
				delete(s.ps.subs, s.subj)
			}
		}

		s.ps.mu.Unlock()

		s.mu.Lock()

		s.closed = true
		if s.cond != nil {
			s.cond.Signal()
		}

		s.mu.Unlock()
	})
}

func (p *MyPubSub) Close(ctx context.Context) error {
	p.mu.Lock()
	alreadyClosed := p.closed
	p.closed = true

	var all []*MySubscription

	if !alreadyClosed {
		for _, set := range p.subs {
			for s := range set {
				all = append(all, s)
			}
		}
	}

	p.mu.Unlock()

	for _, s := range all {
		s.mu.Lock()

		if !s.closed {
			s.closed = true
			if s.cond != nil {
				s.cond.Signal()
			}
		}

		s.mu.Unlock()
	}

	done := make(chan struct{})

	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
