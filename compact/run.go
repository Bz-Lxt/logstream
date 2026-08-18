package compact

func RunLength(xs []byte) []byte {
	if len(xs) == 0 {
		return nil
	}
	var out []byte
	cur := xs[0]
	n := 1
	for i := 1; i < len(xs); i++ {
		if xs[i] == cur && n < 255 {
			n++
			continue
		}
		out = append(out, byte(n), cur)
		cur = xs[i]
		n = 1
	}
	out = append(out, byte(n), cur)
	return out
}

func RunExpand(xs []byte) []byte {
	var out []byte
	for i := 0; i+1 < len(xs); i += 2 {
		n := int(xs[i])
		for j := 0; j < n; j++ {
			out = append(out, xs[i+1])
		}
	}
	return out
}
