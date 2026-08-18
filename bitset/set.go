package bitset

type Set struct{ w []uint64 }

func New(n int) *Set {
	if n < 64 {
		n = 64
	}
	return &Set{w: make([]uint64, (n+63)/64)}
}

func (s *Set) Add(i int) {
	if i < 0 {
		return
	}
	for i/64 >= len(s.w) {
		s.w = append(s.w, 0)
	}
	s.w[i/64] |= 1 << uint(i%64)
}

func (s *Set) Has(i int) bool {
	if i < 0 || i/64 >= len(s.w) {
		return false
	}
	return s.w[i/64]&(1<<uint(i%64)) != 0
}

func (s *Set) Remove(i int) {
	if i < 0 || i/64 >= len(s.w) {
		return
	}
	s.w[i/64] &^= 1 << uint(i%64)
}

func (s *Set) Count() int {
	n := 0
	for _, w := range s.w {
		x := w
		for x != 0 {
			x &= x - 1
			n++
		}
	}
	return n
}
