package segment

import "github.com/Bz-Lxt/logstream/digest"

func Checksum(body []byte) uint32 { return digest.CRC32(body) }

func Intact(body []byte, want uint32) bool { return Checksum(body) == want }
