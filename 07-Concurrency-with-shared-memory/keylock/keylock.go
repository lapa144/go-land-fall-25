//go:build !solution

package keylock

import (
	"sort"
	"sync"
)

type KeyLock struct {
	mu     sync.Mutex
	locked map[string]int
	wait   map[string][]chan struct{}
}

func New() *KeyLock {
	return &KeyLock{
		locked: make(map[string]int),
		wait:   make(map[string][]chan struct{}),
	}
}

func uniqSorted(keys []string) []string {
	if len(keys) <= 1 {
		return keys
	}

	m := make(map[string]struct{}, len(keys))

	out := make([]string, 0, len(keys))
	for _, k := range keys {
		if _, seen := m[k]; !seen {
			m[k] = struct{}{}
			out = append(out, k)
		}
	}

	sort.Strings(out)

	return out
}

func (l *KeyLock) LockKeys(keys []string, cancel <-chan struct{}) (canceled bool, unlock func()) {
	keys = uniqSorted(keys)
	if len(keys) == 0 {
		return false, func() {}
	}

	for {
		l.mu.Lock()

		allFree := true

		for _, k := range keys {
			if l.locked[k] > 0 {
				allFree = false
				break
			}
		}

		if allFree {
			for _, k := range keys {
				l.locked[k]++
			}

			l.mu.Unlock()

			return false, func() {
				l.mu.Lock()
				defer l.mu.Unlock()

				for _, k := range keys {
					l.locked[k]--
					if l.locked[k] == 0 {
						for _, w := range l.wait[k] {
							select {
							case w <- struct{}{}:
							default:
							}
						}

						delete(l.wait, k)
					}
				}
			}
		}

		w := make(chan struct{}, 1)

		for _, k := range keys {
			if l.locked[k] > 0 {
				l.wait[k] = append(l.wait[k], w)
			}
		}

		l.mu.Unlock()

		select {
		case <-w:

		case <-cancel:
			l.mu.Lock()

			for _, k := range keys {
				ws := l.wait[k]
				if len(ws) == 0 {
					continue
				}

				out := ws[:0]
				for _, ch := range ws {
					if ch != w {
						out = append(out, ch)
					}
				}

				if len(out) == 0 {
					delete(l.wait, k)
				} else {
					l.wait[k] = out
				}
			}

			l.mu.Unlock()

			return true, func() {}
		}
	}
}
