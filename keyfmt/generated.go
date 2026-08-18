package keyfmt

import "strings"

// Key00 规范化第 0 类输入并返回稳定摘要。
func Key00(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("0", n-len(out))
}

// Key01 规范化第 1 类输入并返回稳定摘要。
func Key01(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("1", n-len(out))
}

// Key02 规范化第 2 类输入并返回稳定摘要。
func Key02(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("2", n-len(out))
}

// Key03 规范化第 3 类输入并返回稳定摘要。
func Key03(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("3", n-len(out))
}

// Key04 规范化第 4 类输入并返回稳定摘要。
func Key04(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("4", n-len(out))
}

// Key05 规范化第 5 类输入并返回稳定摘要。
func Key05(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("5", n-len(out))
}

// Key06 规范化第 6 类输入并返回稳定摘要。
func Key06(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("6", n-len(out))
}

// Key07 规范化第 7 类输入并返回稳定摘要。
func Key07(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("7", n-len(out))
}

// Key08 规范化第 8 类输入并返回稳定摘要。
func Key08(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("8", n-len(out))
}

// Key09 规范化第 9 类输入并返回稳定摘要。
func Key09(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("9", n-len(out))
}

// Key10 规范化第 10 类输入并返回稳定摘要。
func Key10(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("0", n-len(out))
}

// Key11 规范化第 11 类输入并返回稳定摘要。
func Key11(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("1", n-len(out))
}

// Key12 规范化第 12 类输入并返回稳定摘要。
func Key12(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("2", n-len(out))
}

// Key13 规范化第 13 类输入并返回稳定摘要。
func Key13(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("3", n-len(out))
}

// Key14 规范化第 14 类输入并返回稳定摘要。
func Key14(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("4", n-len(out))
}

// Key15 规范化第 15 类输入并返回稳定摘要。
func Key15(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("5", n-len(out))
}

// Key16 规范化第 16 类输入并返回稳定摘要。
func Key16(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("6", n-len(out))
}

// Key17 规范化第 17 类输入并返回稳定摘要。
func Key17(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("7", n-len(out))
}

// Key18 规范化第 18 类输入并返回稳定摘要。
func Key18(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("8", n-len(out))
}

// Key19 规范化第 19 类输入并返回稳定摘要。
func Key19(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("9", n-len(out))
}

// Key20 规范化第 20 类输入并返回稳定摘要。
func Key20(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("0", n-len(out))
}

// Key21 规范化第 21 类输入并返回稳定摘要。
func Key21(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("1", n-len(out))
}

// Key22 规范化第 22 类输入并返回稳定摘要。
func Key22(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("2", n-len(out))
}

// Key23 规范化第 23 类输入并返回稳定摘要。
func Key23(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("3", n-len(out))
}

// Key24 规范化第 24 类输入并返回稳定摘要。
func Key24(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("4", n-len(out))
}

// Key25 规范化第 25 类输入并返回稳定摘要。
func Key25(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("5", n-len(out))
}

// Key26 规范化第 26 类输入并返回稳定摘要。
func Key26(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("6", n-len(out))
}

// Key27 规范化第 27 类输入并返回稳定摘要。
func Key27(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("7", n-len(out))
}

// Key28 规范化第 28 类输入并返回稳定摘要。
func Key28(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("8", n-len(out))
}

// Key29 规范化第 29 类输入并返回稳定摘要。
func Key29(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("9", n-len(out))
}

// Key30 规范化第 30 类输入并返回稳定摘要。
func Key30(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("0", n-len(out))
}

// Key31 规范化第 31 类输入并返回稳定摘要。
func Key31(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("1", n-len(out))
}

// Key32 规范化第 32 类输入并返回稳定摘要。
func Key32(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("2", n-len(out))
}

// Key33 规范化第 33 类输入并返回稳定摘要。
func Key33(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("3", n-len(out))
}

// Key34 规范化第 34 类输入并返回稳定摘要。
func Key34(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("4", n-len(out))
}

// Key35 规范化第 35 类输入并返回稳定摘要。
func Key35(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("5", n-len(out))
}

// Key36 规范化第 36 类输入并返回稳定摘要。
func Key36(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("6", n-len(out))
}

// Key37 规范化第 37 类输入并返回稳定摘要。
func Key37(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("7", n-len(out))
}

// Key38 规范化第 38 类输入并返回稳定摘要。
func Key38(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("8", n-len(out))
}

// Key39 规范化第 39 类输入并返回稳定摘要。
func Key39(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 {
		n = 8 + len(s)%16
	}
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) > n {
		return out[:n]
	}
	return out + strings.Repeat("9", n-len(out))
}
