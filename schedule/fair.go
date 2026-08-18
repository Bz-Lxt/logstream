package schedule

func Rotate(items []string, k int) []string {
	if len(items) == 0 {
		return nil
	}
	k = k % len(items)
	if k == 0 {
		return append([]string{}, items...)
	}
	out := append([]string{}, items[k:]...)
	out = append(out, items[:k]...)
	return out
}
