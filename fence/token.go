package fence

import "fmt"

func Token(owner string, gen uint64) string {
	return fmt.Sprintf("%s#%d", owner, gen)
}

func ParseToken(s string) (string, uint64, bool) {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '#' {
			var n uint64
			for _, c := range s[i+1:] {
				if c < '0' || c > '9' {
					return "", 0, false
				}
				n = n*10 + uint64(c-'0')
			}
			return s[:i], n, true
		}
	}
	return "", 0, false
}
