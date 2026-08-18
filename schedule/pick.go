package schedule

func Pick(ready []string, n int) []string {
	if n <= 0 || len(ready) == 0 {
		return nil
	}
	if n > len(ready) {
		n = len(ready)
	}
	out := make([]string, n)
	copy(out, ready[:n])
	return out
}
