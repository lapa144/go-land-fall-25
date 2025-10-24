//go:build !solution

package batcher

import "gitlab.com/slon/shad-go/06-Concurrency-with-shared-memory/batcher/slow"

type Batcher struct{}

func NewBatcher(v *slow.Value) *Batcher {
	return nil
}
