package heapq

type Item struct {
	Key   string
	Score int
}

type Heap struct{ items []Item }

func (h *Heap) Len() int { return len(h.items) }

func (h *Heap) Push(it Item) {
	h.items = append(h.items, it)
	h.up(len(h.items) - 1)
}

func (h *Heap) Pop() (Item, bool) {
	if len(h.items) == 0 {
		return Item{}, false
	}
	it := h.items[0]
	last := h.items[len(h.items)-1]
	h.items = h.items[:len(h.items)-1]
	if len(h.items) > 0 {
		h.items[0] = last
		h.down(0)
	}
	return it, true
}

func (h *Heap) up(i int) {
	for i > 0 {
		p := (i - 1) / 2
		if h.items[p].Score <= h.items[i].Score {
			break
		}
		h.items[p], h.items[i] = h.items[i], h.items[p]
		i = p
	}
}

func (h *Heap) down(i int) {
	n := len(h.items)
	for {
		l := 2*i + 1
		if l >= n {
			break
		}
		min := l
		if r := l + 1; r < n && h.items[r].Score < h.items[l].Score {
			min = r
		}
		if h.items[i].Score <= h.items[min].Score {
			break
		}
		h.items[i], h.items[min] = h.items[min], h.items[i]
		i = min
	}
}
