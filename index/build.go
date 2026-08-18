package index

func FromOffsets(offs []uint64, name string) *Table {
	t := New()
	for _, o := range offs {
		t.Add(Entry{Offset: o, Name: name})
	}
	return t
}
