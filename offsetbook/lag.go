package offsetbook

func TotalLag(b *Book, heads map[string]uint64) uint64 {
	var n uint64
	for t, h := range heads {
		if h > b.Get(t) {
			n += h - b.Get(t)
		}
	}
	return n
}
