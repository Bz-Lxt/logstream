package hashtab

func (m *Map) Keys() []string {
	out := make([]string, 0, m.n)
	for _, p := range m.slots {
		if p.u {
			out = append(out, p.k)
		}
	}
	return out
}
