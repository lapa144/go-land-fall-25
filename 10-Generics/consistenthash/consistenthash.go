//go:build !solution

package consistenthash

import (
	"sort"
	"strconv"
	"sync"
)

type Node interface {
	ID() string
}

type ConsistentHash[N Node] struct {
	replicas int
	ring     []uint64
	vnode    map[uint64]string
	nodes    map[string]*N
	mu       sync.RWMutex
}

func New[N Node]() *ConsistentHash[N] {
	return &ConsistentHash[N]{
		replicas: 200,
		ring:     make([]uint64, 0),
		vnode:    make(map[uint64]string),
		nodes:    make(map[string]*N),
	}
}

func (h *ConsistentHash[N]) AddNode(n *N) {
	if n == nil {
		return
	}
	id := (*n).ID()

	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.nodes[id]; ok {
		h.removeByIDLocked(id)
	}

	h.nodes[id] = n

	for i := 0; i < h.replicas; i++ {
		x := hash64(id + "#" + strconv.Itoa(i))
		h.vnode[x] = id
		h.ring = append(h.ring, x)
	}

	sort.Slice(h.ring, func(i, j int) bool { return h.ring[i] < h.ring[j] })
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
	defer h.mu.RUnlock()

	if len(h.ring) == 0 {
		return nil
	}

	k := hash64(key)
	i := sort.Search(len(h.ring), func(i int) bool { return h.ring[i] >= k })
	if i == len(h.ring) {
		i = 0
	}

	id := h.vnode[h.ring[i]]
	return h.nodes[id]
}

func (h *ConsistentHash[N]) removeByIDLocked(id string) {
	if _, ok := h.nodes[id]; !ok {
		return
	}
	delete(h.nodes, id)

	nring := h.ring[:0]
	for _, x := range h.ring {
		if h.vnode[x] == id {
			delete(h.vnode, x)
			continue
		}
		nring = append(nring, x)
	}
	h.ring = nring
}

func hash64(s string) uint64 {
	const offset uint64 = 14695981039346656037
	const prime uint64 = 1099511628211

	var x uint64 = offset
	for i := 0; i < len(s); i++ {
		x ^= uint64(s[i])
		x *= prime
	}

	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31

	return x
}
