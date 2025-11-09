//go:build !solution

package rwmutex

// A RWMutex is a reader/writer mutual exclusion lock.
// The lock can be held by an arbitrary number of readers or a single writer.
// The zero value for a RWMutex is an unlocked mutex.
//
// If a goroutine holds a RWMutex for reading and another goroutine might
// call Lock, no goroutine should expect to be able to acquire a read lock
// until the initial read lock is released. In particular, this prohibits
// recursive read locking. This is to ensure that the lock eventually becomes
// available; a blocked Lock call excludes new readers from acquiring the
// lock.
<<<<<<< HEAD
type RWMutex struct {
	rw chan struct{}
	mx chan struct{}
	r  int
}

// New creates *RWMutex.
func New() *RWMutex {
	m := &RWMutex{
		rw: make(chan struct{}, 1),
		mx: make(chan struct{}, 1),
		r:  0,
	}
	m.rw <- struct{}{}

	m.mx <- struct{}{}

	return m
=======
type RWMutex struct{}

// New creates *RWMutex.
func New() *RWMutex {
	return nil
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// RLock locks rw for reading.
//
// It should not be used for recursive read locking; a blocked Lock
// call excludes new readers from acquiring the lock. See the
// documentation on the RWMutex type.
func (rw *RWMutex) RLock() {
<<<<<<< HEAD
	<-rw.mx

	rw.r++
	if rw.r == 1 {
		<-rw.rw
	}

	rw.mx <- struct{}{}
=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// RUnlock undoes a single RLock call;
// it does not affect other simultaneous readers.
// It is a run-time error if rw is not locked for reading
// on entry to RUnlock.
func (rw *RWMutex) RUnlock() {
<<<<<<< HEAD
	<-rw.mx

	rw.r--
	if rw.r == 0 {
		rw.rw <- struct{}{}
	}

	rw.mx <- struct{}{}
=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// Lock locks rw for writing.
// If the lock is already locked for reading or writing,
// Lock blocks until the lock is available.
func (rw *RWMutex) Lock() {
<<<<<<< HEAD
	<-rw.rw
=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}

// Unlock unlocks rw for writing. It is a run-time error if rw is
// not locked for writing on entry to Unlock.
//
// As with Mutexes, a locked RWMutex is not associated with a particular
// goroutine. One goroutine may RLock (Lock) a RWMutex and then
// arrange for another goroutine to RUnlock (Unlock) it.
func (rw *RWMutex) Unlock() {
<<<<<<< HEAD
	rw.rw <- struct{}{}
=======
>>>>>>> 929cfc5e1664bafdf20a58da7f3a9f4a3a7079e3
}
