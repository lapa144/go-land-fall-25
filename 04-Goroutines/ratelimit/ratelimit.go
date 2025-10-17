//go:build !solution

package ratelimit

import (
	"context"
	"errors"
	"time"
)

type Limiter struct {
	max      int
	interval time.Duration
	reqCh    chan request
	stopCh   chan struct{}
	stopped  chan struct{}
}

type request struct {
	reply chan error
	ctx   context.Context
}

var ErrStopped = errors.New("limiter stopped")

func NewLimiter(maxCount int, interval time.Duration) *Limiter {
	l := &Limiter{
		max:      maxCount,
		interval: interval,
		reqCh:    make(chan request),
		stopCh:   make(chan struct{}, 1),
		stopped:  make(chan struct{}),
	}
	go l.run()

	return l
}

func (l *Limiter) run() {
	if l.interval <= 0 || l.max <= 0 {
		for {
			select {
			case req := <-l.reqCh:
				select {
				case req.reply <- nil:
				default:
				}
			case <-l.stopCh:
				close(l.stopped)
				return
			}
		}
	}

	step := l.interval / time.Duration(l.max)
	if step <= 0 {
		step = time.Nanosecond
	}

	ticker := time.NewTicker(step)
	defer ticker.Stop()

	queue := make([]request, 0)
	credit := 1

	grantOne := func() {
		for len(queue) > 0 {
			req := queue[0]
			queue = queue[1:]

			select {
			case <-req.ctx.Done():
				continue
			default:
			}

			select {
			case req.reply <- nil:
			default:
			}

			return
		}

		credit = 1
	}

	for {
		select {
		case <-ticker.C:
			grantOne()

		case req := <-l.reqCh:
			if credit > 0 {
				select {
				case <-req.ctx.Done():

				default:
					credit = 0

					select {
					case req.reply <- nil:
					default:
					}
				}
			} else {
				queue = append(queue, req)
			}

		case <-l.stopCh:
			for _, r := range queue {
				select {
				case r.reply <- ErrStopped:
				default:
				}
			}

			close(l.stopped)

			return
		}
	}
}

func (l *Limiter) Acquire(ctx context.Context) error {
	select {
	case <-l.stopped:
		return ErrStopped
	default:
	}

	reply := make(chan error, 1)

	select {
	case <-l.stopped:
		return ErrStopped
	case l.reqCh <- request{reply: reply, ctx: ctx}:
	}

	select {
	case err := <-reply:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-l.stopped:
		return ErrStopped
	}
}

func (l *Limiter) Stop() {
	select {
	case <-l.stopped:
		return
	default:
	}

	select {
	case l.stopCh <- struct{}{}:
	default:
	}

	<-l.stopped
}
