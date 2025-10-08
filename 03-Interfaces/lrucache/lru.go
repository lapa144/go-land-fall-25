//go:build !solution

package lrucache

import "container/list"

type entry struct {
	key, value int
}

type lruCache struct {
	cap   int
	ll    *list.List
	index map[int]*list.Element
}

func New(capacity int) Cache {
	return &lruCache{
		cap:   capacity,
		ll:    list.New(),
		index: make(map[int]*list.Element, capacity),
	}
}

func (c *lruCache) Get(key int) (int, bool) {
	elem, ok := c.index[key]
	if !ok {
		return 0, false
	}

	ent := elem.Value.(*entry)
	c.ll.MoveToFront(elem)

	return ent.value, true
}

func (c *lruCache) Set(key, value int) {
	if c.cap == 0 {
		return
	}

	if elem, ok := c.index[key]; ok {
		ent := elem.Value.(*entry)
		ent.value = value

		c.ll.MoveToFront(elem)

		return
	}

	if len(c.index) >= c.cap {
		tail := c.ll.Back()
		old := tail.Value.(*entry)
		delete(c.index, old.key)
		c.ll.Remove(tail)
	}

	ent := &entry{key: key, value: value}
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
