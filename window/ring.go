package window

type Ring struct {
	buf  []uint64
	head int
	len  int
}

func NewRing(n int) *Ring {
	if n < 2 {
		n = 8
	}
	return &Ring{buf: make([]uint64, n)}
}

func (r *Ring) Push(v uint64) {
	r.buf[r.head] = v
	r.head = (r.head + 1) % len(r.buf)
	if r.len < len(r.buf) {
		r.len++
	}
}

func (r *Ring) Slice() []uint64 {
	out := make([]uint64, r.len)
	start := r.head - r.len
	if start < 0 {
		start += len(r.buf)
	}
	for i := 0; i < r.len; i++ {
		out[i] = r.buf[(start+i)%len(r.buf)]
	}
	return out
}

func (r *Ring) Sum() uint64 {
	var n uint64
	for _, v := range r.Slice() {
		n += v
	}
	return n
}

func (r *Ring) Cap() int { return len(r.buf) }
