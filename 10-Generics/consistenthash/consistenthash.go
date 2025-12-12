//go:build !solution

package consistenthash

import (
	"encoding/binary"
	"hash/maphash"
	"sort"
	"strconv"
	"sync"
)

type Node interface {
	ID() string
}

type ConsistentHash[N Node] struct {
	keys   []uint64
	nodes  map[uint64]*N
	shards map[string][]uint64
	sorted bool
	mu     sync.RWMutex
}

const replicas = 256

var seed = maphash.MakeSeed()

var hashPool = sync.Pool{
	New: func() any {
		var h maphash.Hash
		h.SetSeed(seed)
		return &h
	},
}

func New[N Node]() *ConsistentHash[N] {
	return &ConsistentHash[N]{
		keys:   make([]uint64, 0),
		nodes:  make(map[uint64]*N),
		shards: make(map[string][]uint64),
		sorted: true,
	}
}

func (h *ConsistentHash[N]) AddNode(n *N) {
	if n == nil {
		return
	}

	id := (*n).ID()

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.shards[id]; ok {
		h.removeByIDLocked(id)
	}

	h.ensureCapacity(replicas)

	hashes := make([]uint64, 0, replicas)
	for i := 0; i < replicas; i++ {
		hv := hashWithSalt(id, uint64(i))
		for {
			if _, exists := h.nodes[hv]; !exists {
				break
			}

			hv = mix64(hv + 1)
		}

		h.keys = append(h.keys, hv)
		h.nodes[hv] = n
		hashes = append(hashes, hv)
	}

	h.shards[id] = hashes
	h.sorted = false
}

func (h *ConsistentHash[N]) RemoveNode(n *N) {
	if n == nil {
		return
	}

	id := (*n).ID()

	h.mu.Lock()
	defer h.mu.Unlock()

	h.removeByIDLocked(id)
}

func (h *ConsistentHash[N]) GetNode(key string) *N {
	h.mu.RLock()

	if len(h.keys) == 0 {
		h.mu.RUnlock()
		return nil
	}

	if !h.sorted {
		h.mu.RUnlock()
		h.mu.Lock()

		if len(h.keys) == 0 {
			h.mu.Unlock()
			return nil
		}

		if !h.sorted {
			sort.Slice(h.keys, func(i, j int) bool { return h.keys[i] < h.keys[j] })
			h.sorted = true
		}

		hv := hashWithSalt(key, 0)

		idx := sort.Search(len(h.keys), func(i int) bool { return h.keys[i] >= hv })
		if idx == len(h.keys) {
			idx = 0
		}

		res := h.nodes[h.keys[idx]]
		h.mu.Unlock()

		return res
	}

	hv := hashWithSalt(key, 0)

	idx := sort.Search(len(h.keys), func(i int) bool { return h.keys[i] >= hv })
	if idx == len(h.keys) {
		idx = 0
	}

	res := h.nodes[h.keys[idx]]
	h.mu.RUnlock()

	return res
}

func (h *ConsistentHash[N]) removeByIDLocked(id string) {
	hashes, ok := h.shards[id]
	if !ok || len(hashes) == 0 {
		return
	}

	delete(h.shards, id)

	for _, hv := range hashes {
		delete(h.nodes, hv)
	}

	if len(h.nodes) == 0 {
		h.keys = nil
		h.sorted = true

		return
	}

	dst := h.keys[:0]
	for _, hv := range h.keys {
		if _, ok := h.nodes[hv]; ok {
			dst = append(dst, hv)
		}
	}

	h.keys = dst
	h.sorted = false
}

func (h *ConsistentHash[N]) ensureCapacity(extra int) {
	if cap(h.keys)-len(h.keys) >= extra {
		return
	}

	newCap := len(h.keys) + extra*4
	buf := make([]uint64, len(h.keys), newCap)
	copy(buf, h.keys)
	h.keys = buf
}

func hashWithSalt(s string, salt uint64) uint64 {
	x := hashPool.Get().(*maphash.Hash)
	x.Reset()
	x.WriteString(s)

	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], salt)
	x.Write(b[:])

	res := x.Sum64()
	hashPool.Put(x)

	return res
}

func mix64(v uint64) uint64 {
	v ^= v >> 30
	v *= 0xbf58476d1ce4e5b9
	v ^= v >> 27
	v *= 0x94d049bb133111eb
	v ^= v >> 31

	return v
}

func _(_ ...any) {
	_ = strconv.IntSize
}
