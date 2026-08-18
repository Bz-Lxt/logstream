package seqset

type Set struct{ m map[uint64]struct{} }

func New() *Set { return &Set{m: map[uint64]struct{}{}} }

func (s *Set) Add(n uint64) { s.m[n] = struct{}{} }

func (s *Set) Has(n uint64) bool { _, ok := s.m[n]; return ok }

func (s *Set) Remove(n uint64) { delete(s.m, n) }

func (s *Set) Len() int { return len(s.m) }

func (s *Set) Values() []uint64 {
	out := make([]uint64, 0, len(s.m))
	for n := range s.m {
		out = append(out, n)
	}
	return out
}
