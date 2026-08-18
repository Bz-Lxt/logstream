package shard

func Index(key string, n int) int {
	if n <= 0 {
		return 0
	}
	h := 0
	for i := 0; i < len(key); i++ {
		h = h*31 + int(key[i])
	}
	if h < 0 {
		h = -h
	}
	return h % n
}
