package bufpool

import "sync"

type Pool struct {
	p    sync.Pool
	size int
}

func New(size int) *Pool {
	if size < 64 {
		size = 64
	}
	return &Pool{size: size, p: sync.Pool{New: func() any { return make([]byte, 0, size) }}}
}

func (p *Pool) Get() []byte {
	b := p.p.Get().([]byte)
	return b[:0]
}

func (p *Pool) Put(b []byte) {
	if cap(b) > p.size*8 {
		return
	}
	p.p.Put(b[:0])
}

func (p *Pool) Size() int { return p.size }
