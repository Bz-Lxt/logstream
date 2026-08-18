package bitset

func Union(a, b *Set) *Set {
	n := len(a.w)
	if len(b.w) > n {
		n = len(b.w)
	}
	out := &Set{w: make([]uint64, n)}
	for i := 0; i < n; i++ {
		var x, y uint64
		if i < len(a.w) {
			x = a.w[i]
		}
		if i < len(b.w) {
			y = b.w[i]
		}
		out.w[i] = x | y
	}
	return out
}

func Intersect(a, b *Set) *Set {
	n := len(a.w)
	if len(b.w) < n {
		n = len(b.w)
	}
	out := &Set{w: make([]uint64, n)}
	for i := 0; i < n; i++ {
		out.w[i] = a.w[i] & b.w[i]
	}
	return out
}
