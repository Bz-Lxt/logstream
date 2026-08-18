package segment

import "fmt"

func Name(seq uint64) string { return fmt.Sprintf("seg-%016x.log", seq) }

func ShouldRotate(size, limit int) bool {
	if limit <= 0 {
		limit = 1 << 20
	}
	return size >= limit
}
