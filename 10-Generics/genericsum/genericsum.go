//go:build !solution

package genericsum

import (
	"cmp"
	"math/cmplx"
	"reflect"
	"sort"
	"sync"
)

func Min[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}

	return b
}

func SortSlice[S ~[]E, E cmp.Ordered](a S) {
	sort.Slice(a, func(i, j int) bool { return a[i] < a[j] })
}

func MapsEqual[K comparable, V comparable](a, b map[K]V) bool {
	if len(a) != len(b) {
		return false
	}

	for k, va := range a {
		vb, ok := b[k]
		if !ok || vb != va {
			return false
		}
	}

	return true
}

func SliceContains[S ~[]E, E comparable](s S, v E) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}

	return false
}

func MergeChans[T any](chs ...<-chan T) <-chan T {
	out := make(chan T)
	if len(chs) == 0 {
		close(out)
		return out
	}

	var wg sync.WaitGroup
	wg.Add(len(chs))

	for _, ch := range chs {
		ch := ch

		go func() {
			defer wg.Done()

			if ch == nil {
				return
			}

			for v := range ch {
				out <- v
			}
		}()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~complex64 | ~complex128
}

func IsHermitianMatrix[T Number](m [][]T) bool {
	n := len(m)
	for i := 0; i < n; i++ {
		if len(m[i]) != n {
			return false
		}
	}

	var zero T

	k := reflect.TypeOf(zero).Kind()
	if k == reflect.Complex64 || k == reflect.Complex128 {
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				a := reflect.ValueOf(m[i][j]).Complex()

				b := reflect.ValueOf(m[j][i]).Complex()
				if a != cmplx.Conj(b) {
					return false
				}
			}
		}

		return true
	}

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if m[i][j] != m[j][i] {
				return false
			}
		}
	}

	return true
}
