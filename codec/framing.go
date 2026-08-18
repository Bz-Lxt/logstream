package codec

import "encoding/binary"

func Frame(payload []byte) []byte {
	out := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(out[:4], uint32(len(payload)))
	copy(out[4:], payload)
	return out
}

func Unframe(buf []byte) ([][]byte, int) {
	var out [][]byte
	i := 0
	for i+4 <= len(buf) {
		n := int(binary.BigEndian.Uint32(buf[i : i+4]))
		if n < 0 || i+4+n > len(buf) {
			return out, i
		}
		part := make([]byte, n)
		copy(part, buf[i+4:i+4+n])
		out = append(out, part)
		i += 4 + n
	}
	return out, i
}

func FrameSize(payload []byte) int { return 4 + len(payload) }
