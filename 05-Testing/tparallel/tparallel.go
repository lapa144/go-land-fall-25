//go:build !solution

package tparallel

<<<<<<< HEAD
import "sync"

type T struct {
	parent *T

	par      chan struct{}
	gate     chan struct{}
	funcDone chan struct{}
	done     chan struct{}

	children sync.WaitGroup
	parOnce  sync.Once
}

func newT(parent *T, gate chan struct{}) *T {
	return &T{
		parent:   parent,
		par:      make(chan struct{}),
		gate:     gate,
		funcDone: make(chan struct{}),
		done:     make(chan struct{}),
	}
}

func (t *T) Parallel() {
	t.parOnce.Do(func() { close(t.par) })
	<-t.gate
}

func (t *T) Run(subtest func(t *T)) {
	child := newT(t, t.funcDone)

	go func() {
		subtest(child)
		close(child.funcDone)
		child.children.Wait()
		close(child.done)
	}()

	select {
	case <-child.par:
		t.children.Add(1)

		go func() {
			<-child.done
			t.children.Done()
		}()
	case <-child.done:
	}
}

func Run(topTests []func(t *T)) {
	seqDone := make(chan struct{})
	tests := make([]*T, 0, len(topTests))

	for _, fn := range topTests {
		tt := newT(nil, seqDone)
		tests = append(tests, tt)

		go func(tt *T, fn func(t *T)) {
			fn(tt)
			close(tt.funcDone)
			tt.children.Wait()
			close(tt.done)
		}(tt, fn)

		select {
		case <-tt.par:
		case <-tt.done:
		}
	}

	close(seqDone)

	for _, tt := range tests {
		<-tt.done
	}
=======
type T struct{}

func (t *T) Parallel() {
	panic("implement me")
}

func (t *T) Run(subtest func(t *T)) {
	panic("implement me")
}

func Run(topTests []func(t *T)) {
	panic("implement me")
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}
