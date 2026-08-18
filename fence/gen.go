package fence

type Gen struct {
	n uint64
}

func (g *Gen) Next() uint64 {
	g.n++
	return g.n
}

func (g *Gen) Current() uint64 { return g.n }

func After(a, b uint64) bool { return a > b }

func Same(a, b uint64) bool { return a == b }
