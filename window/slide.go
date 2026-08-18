package window

func Mean(xs []uint64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var n uint64
	for _, x := range xs {
		n += x
	}
	return float64(n) / float64(len(xs))
}

func Max(xs []uint64) uint64 {
	var m uint64
	for _, x := range xs {
		if x > m {
			m = x
		}
	}
	return m
}

func Min(xs []uint64) uint64 {
	if len(xs) == 0 {
		return 0
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m
}
