package shard

func Split(keys []string, n int) [][]string {
	if n <= 0 {
		n = 1
	}
	out := make([][]string, n)
	for _, k := range keys {
		i := Index(k, n)
		out[i] = append(out[i], k)
	}
	return out
}
