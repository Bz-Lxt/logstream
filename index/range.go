package index

func Between(items []Entry, from, to uint64) []Entry {
	out := make([]Entry, 0)
	for _, e := range items {
		if e.Offset >= from && (to == 0 || e.Offset < to) {
			out = append(out, e)
		}
	}
	return out
}
