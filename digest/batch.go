package digest

func SumAll(parts [][]byte) []string {
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, Sum(p))
	}
	return out
}
