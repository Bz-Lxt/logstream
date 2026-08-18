package heapq

func TopK(items []Item, k int) []Item {
	h := &Heap{}
	for _, it := range items {
		h.Push(it)
		if h.Len() > k {
			h.Pop()
		}
	}
	out := make([]Item, 0, h.Len())
	for {
		it, ok := h.Pop()
		if !ok {
			break
		}
		out = append(out, it)
	}
	return out
}
