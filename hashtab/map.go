package hashtab

type pair struct {
	k string
	v uint64
	u bool
}

type Map struct {
	slots []pair
	n     int
}

func New(cap int) *Map {
	if cap < 8 {
		cap = 8
	}
	return &Map{slots: make([]pair, cap)}
}

func (m *Map) hash(k string) int {
	h := 0
	for i := 0; i < len(k); i++ {
		h = h*131 + int(k[i])
	}
	if h < 0 {
		h = -h
	}
	return h % len(m.slots)
}

func (m *Map) Set(k string, v uint64) {
	if m.n*2 >= len(m.slots) {
		m.grow()
	}
	i := m.hash(k)
	for {
		if !m.slots[i].u || m.slots[i].k == k {
			if !m.slots[i].u {
				m.n++
			}
			m.slots[i] = pair{k: k, v: v, u: true}
			return
		}
		i = (i + 1) % len(m.slots)
	}
}

func (m *Map) Get(k string) (uint64, bool) {
	i := m.hash(k)
	for n := 0; n < len(m.slots); n++ {
		if !m.slots[i].u {
			return 0, false
		}
		if m.slots[i].k == k {
			return m.slots[i].v, true
		}
		i = (i + 1) % len(m.slots)
	}
	return 0, false
}

func (m *Map) grow() {
	old := m.slots
	m.slots = make([]pair, len(old)*2)
	m.n = 0
	for _, p := range old {
		if p.u {
			m.Set(p.k, p.v)
		}
	}
}

func (m *Map) Len() int { return m.n }
