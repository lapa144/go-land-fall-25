//go:build !solution

package cond

// A Locker represents an object that can be locked and unlocked.
type Locker interface {
	Lock()
	Unlock()
}

// Cond implements a condition variable, a rendezvous point
// for goroutines waiting for or announcing the occurrence
// of an event.
//
// Each Cond has an associated Locker L (often a *sync.Mutex or *sync.RWMutex),
// which must be held when changing the condition and
// when calling the Wait method.
type Cond struct {
<<<<<<< HEAD
	L       Locker
	mx      chan struct{}
	waiters []chan struct{}
=======
	L Locker
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// New returns a new Cond with Locker l.
func New(l Locker) *Cond {
<<<<<<< HEAD
	mx := make(chan struct{}, 1)
	mx <- struct{}{}

	return &Cond{
		mx:      mx,
		waiters: nil,
		L:       l,
	}
=======
	return &Cond{L: l}
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// Wait atomically unlocks c.L and suspends execution
// of the calling goroutine. After later resuming execution,
// Wait locks c.L before returning. Unlike in other systems,
// Wait cannot return unless awoken by Broadcast or Signal.
//
// Because c.L is not locked when Wait first resumes, the caller
// typically cannot assume that the condition is true when
// Wait returns. Instead, the caller should Wait in a loop:
//
//	c.L.Lock()
//	for !condition() {
//	    c.Wait()
//	}
//	... make use of condition ...
//	c.L.Unlock()
func (c *Cond) Wait() {
<<<<<<< HEAD
	ch := make(chan struct{})

	<-c.mx

	c.waiters = append(c.waiters, ch)
	c.mx <- struct{}{}

	c.L.Unlock()
	<-ch
	c.L.Lock()
=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// Signal wakes one goroutine waiting on c, if there is any.
//
// It is allowed but not required for the caller to hold c.L
// during the call.
func (c *Cond) Signal() {
<<<<<<< HEAD
	<-c.mx

	if len(c.waiters) != 0 {
		ch := c.waiters[0]
		c.waiters = c.waiters[1:]

		close(ch)
	}

	c.mx <- struct{}{}
=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// Broadcast wakes all goroutines waiting on c.
//
// It is allowed but not required for the caller to hold c.L
// during the call.
func (c *Cond) Broadcast() {
<<<<<<< HEAD
	<-c.mx

	for _, w := range c.waiters {
		close(w)
	}

	c.waiters = nil
	c.mx <- struct{}{}
=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}
