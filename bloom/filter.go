package bloom

type Filter struct {
	bits []uint64
	k    int
}

func New(n, k int) *Filter {
	if n < 8 {
		n = 8
	}
	if k < 1 {
		k = 3
	}
	return &Filter{bits: make([]uint64, n), k: k}
}

func hash(s string, seed int) uint64 {
	var h uint64 = 14695981039346656037 ^ uint64(seed)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

func (f *Filter) Add(s string) {
	for i := 0; i < f.k; i++ {
		h := hash(s, i)
		idx := int(h % uint64(len(f.bits)*64))
		f.bits[idx/64] |= 1 << uint(idx%64)
	}
}

func (f *Filter) MayHave(s string) bool {
	for i := 0; i < f.k; i++ {
		h := hash(s, i)
		idx := int(h % uint64(len(f.bits)*64))
		if f.bits[idx/64]&(1<<uint(idx%64)) == 0 {
			return false
		}
	}
	return true
}

func (f *Filter) Size() int { return len(f.bits) * 64 }
