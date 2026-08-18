package cursor

func Lag(c Cursor, head uint64) uint64 {
	if head < c.Offset {
		return 0
	}
	return head - c.Offset
}
