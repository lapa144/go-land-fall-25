//go:build !solution

package lrucache

import "container/list"

func New(capacity int) Cache {
	cache := &lruCache{
		cap:   capacity,
		ll:    list.New(),
		index: make(map[int]*list.Element, capacity),
	}

	return cache
}

type entry struct {
	key   int
	value int
}
type lruCache struct {
	cap   int
	ll    *list.List
	index map[int]*list.Element
}

func (c *lruCache) Get(key int) (int, bool) {
	if elem, ok := c.index[key]; ok {
		ent := elem.Value.(*entry)
		c.ll.MoveToFront(elem)

		return ent.value, true
	}

	return 0, false
}

func (c *lruCache) Set(key int, value int) {
	if c.cap == 0 {
		return
	}

	if elem, ok := c.index[key]; ok {
		elem.Value = &entry{key, value}
		c.ll.MoveToFront(elem)

		return
	}

	if len(c.index) >= c.cap {
		tail := c.ll.Back()
		old := tail.Value.(*entry)
		c.ll.Remove(tail)
		delete(c.index, old.key)
	}

	ent := &entry{key, value}
	elem := c.ll.PushFront(ent)
	c.index[key] = elem
}

func (c *lruCache) Range(f func(key, value int) bool) {
	for e := c.ll.Back(); e != nil; e = e.Prev() {
		ent := e.Value.(*entry)
		if !f(ent.key, ent.value) {
			return
		}
	}
}

func (c *lruCache) Clear() {
	c.ll = list.New()
	c.index = make(map[int]*list.Element, c.cap)
}
