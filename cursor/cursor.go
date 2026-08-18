package cursor

type Cursor struct {
	Topic  string
	Offset uint64
}

func Advance(c Cursor, n uint64) Cursor {
	c.Offset += n
	return c
}

func Behind(c Cursor, head uint64) bool { return c.Offset < head }
