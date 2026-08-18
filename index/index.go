package index

type Entry struct {
	Offset uint64
	Size   int
	Name   string
}

type Table struct{ items []Entry }

func New() *Table { return &Table{} }

func (t *Table) Add(e Entry) { t.items = append(t.items, e) }

func (t *Table) Find(offset uint64) (Entry, bool) {
	for _, e := range t.items {
		if e.Offset == offset {
			return e, true
		}
	}
	return Entry{}, false
}

func (t *Table) All() []Entry {
	out := make([]Entry, len(t.items))
	copy(out, t.items)
	return out
}
