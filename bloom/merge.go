package bloom

func Merge(a, b *Filter) *Filter {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	n := len(a.bits)
	if len(b.bits) < n {
		n = len(b.bits)
	}
	out := New(n, a.k)
	for i := 0; i < n; i++ {
		out.bits[i] = a.bits[i] | b.bits[i]
	}
	return out
}
