//go:build !solution

package consistenthash

import (
	"hash/maphash"
	"sort"
	"strconv"
	"sync"
)

type Node interface {
	ID() string
}

type ConsistentHash[N Node] struct {
	replicas   int
	seed       maphash.Seed
	ring       []uint64
	vnode      map[uint64]string
	nodes      map[string]*N
	nodeHashes map[string][]uint64
	mu         sync.RWMutex
}

func New[N Node]() *ConsistentHash[N] {
	return &ConsistentHash[N]{
		replicas:   200,
		seed:       maphash.MakeSeed(),
		ring:       make([]uint64, 0),
		vnode:      make(map[uint64]string),
		nodes:      make(map[string]*N),
		nodeHashes: make(map[string][]uint64),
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

	hashes := make([]uint64, 0, h.replicas)
	for i := 0; i < h.replicas; i++ {
		x := h.hash64(id + "#" + strconv.Itoa(i))
		for {
			owner, ok := h.vnode[x]
			if !ok || owner == id {
				break
			}
			x = mix64(x + 1)
		}
		h.vnode[x] = id
		h.ring = append(h.ring, x)
		hashes = append(hashes, x)
	}
	h.nodeHashes[id] = hashes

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

	k := h.hash64(key)
	i := sort.Search(len(h.ring), func(i int) bool { return h.ring[i] >= k })
	if i == len(h.ring) {
		i = 0
	}

	id := h.vnode[h.ring[i]]
	return h.nodes[id]
}

func (h *ConsistentHash[N]) removeByIDLocked(id string) {
	hashes, ok := h.nodeHashes[id]
	if !ok {
		return
	}

	delete(h.nodeHashes, id)
	delete(h.nodes, id)

	rm := make(map[uint64]struct{}, len(hashes))
	for _, x := range hashes {
		delete(h.vnode, x)
		rm[x] = struct{}{}
	}

	nring := h.ring[:0]
	for _, x := range h.ring {
		if _, bad := rm[x]; bad {
			continue
		}
		nring = append(nring, x)
	}
	h.ring = nring
}

func (h *ConsistentHash[N]) hash64(s string) uint64 {
	return maphash.String(h.seed, s)
}

func mix64(x uint64) uint64 {
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}
