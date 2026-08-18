package bufpool

func Clone(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

func AppendCopy(dst, src []byte) []byte {
	out := append(dst, src...)
	return out
}
