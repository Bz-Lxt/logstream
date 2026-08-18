package skiplist

import "math/rand"

type node struct {
	key  string
	val  uint64
	next []*node
}

type List struct {
	head *node
	max  int
}

func New() *List {
	return &List{head: &node{next: make([]*node, 8)}, max: 8}
}

func (l *List) level() int {
	n := 1
	for n < l.max && rand.Intn(2) == 0 {
		n++
	}
	return n
}

func (l *List) Set(key string, val uint64) {
	update := make([]*node, l.max)
	x := l.head
	for i := l.max - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
		update[i] = x
	}
	if x.next[0] != nil && x.next[0].key == key {
		x.next[0].val = val
		return
	}
	lvl := l.level()
	n := &node{key: key, val: val, next: make([]*node, lvl)}
	for i := 0; i < lvl; i++ {
		n.next[i] = update[i].next[i]
		update[i].next[i] = n
	}
}

func (l *List) Get(key string) (uint64, bool) {
	x := l.head
	for i := l.max - 1; i >= 0; i-- {
		for x.next[i] != nil && x.next[i].key < key {
			x = x.next[i]
		}
	}
	x = x.next[0]
	if x != nil && x.key == key {
		return x.val, true
	}
	return 0, false
}
