//go:build !solution

package dupcall

import (
	"context"
	"fmt"
	"sync"
)

type Call struct {
	mu sync.Mutex
	fl *flight
}
type flight struct {
	done    chan struct{}
	res     any
	err     error
	waiters int
	cancel  context.CancelFunc
}

func NewCall() *Call { return &Call{} }

func (o *Call) Do(
	ctx context.Context,
	cb func(context.Context) (interface{}, error),
) (result interface{}, err error) {
	o.mu.Lock()

	if o.fl != nil {
		o.fl.waiters++
		fl := o.fl
		o.mu.Unlock()

		return o.wait(ctx, fl)
	}

	fl := &flight{done: make(chan struct{}), waiters: 1}
	runCtx, cancel := context.WithCancel(context.Background())
	fl.cancel = cancel
	o.fl = fl
	o.mu.Unlock()

	go func() {
		defer func() {
			if v := recover(); v != nil {
				fl.err = fmt.Errorf("panic: %v", v)
			}

			close(fl.done)
			o.mu.Lock()
			o.fl = nil
			o.mu.Unlock()
		}()

		fl.res, fl.err = cb(runCtx)
	}()

	return o.wait(ctx, fl)
}

func (o *Call) wait(ctx context.Context, fl *flight) (any, error) {
	select {
	case <-fl.done:
		return fl.res, fl.err
	case <-ctx.Done():
		o.mu.Lock()

		fl.waiters--
		last := fl.waiters == 0

		o.mu.Unlock()

		if last {
			fl.cancel()
		}

		return nil, ctx.Err()
	}
}
