package codec

func PutUvarint(n uint64) []byte {
	var out []byte
	for n >= 0x80 {
		out = append(out, byte(n)|0x80)
		n >>= 7
	}
	out = append(out, byte(n))
	return out
}

func Uvarint(b []byte) (uint64, int) {
	var n uint64
	var s uint
	for i, c := range b {
		if c < 0x80 {
			return n | uint64(c)<<s, i+1
		}
		n |= uint64(c&0x7f) << s
		s += 7
		if s > 63 {
			return 0, -1
		}
	}
	return 0, 0
}

func PutUvarintN(nums []uint64) []byte {
	var out []byte
	for _, n := range nums {
		out = append(out, PutUvarint(n)...)
	}
	return out
}
