package seqset

func Gaps(have []uint64, from, to uint64) []uint64 {
	m := map[uint64]struct{}{}
	for _, n := range have {
		m[n] = struct{}{}
	}
	var out []uint64
	for n := from; n < to; n++ {
		if _, ok := m[n]; !ok {
			out = append(out, n)
		}
	}
	return out
}
