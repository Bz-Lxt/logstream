package offsetbook

type Book struct{ m map[string]uint64 }

func New() *Book { return &Book{m: map[string]uint64{}} }

func (b *Book) Commit(topic string, off uint64) {
	if off > b.m[topic] {
		b.m[topic] = off
	}
}

func (b *Book) Get(topic string) uint64 { return b.m[topic] }

func (b *Book) Behind(topic string, head uint64) bool { return b.m[topic] < head }

func (b *Book) Topics() []string {
	out := make([]string, 0, len(b.m))
	for k := range b.m {
		out = append(out, k)
	}
	return out
}
