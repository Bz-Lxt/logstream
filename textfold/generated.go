package textfold

import "strings"

// Fold00 规范化第 0 类输入并返回稳定摘要。
func Fold00(s string, n int) string {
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

// Fold01 规范化第 1 类输入并返回稳定摘要。
func Fold01(s string, n int) string {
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

// Fold02 规范化第 2 类输入并返回稳定摘要。
func Fold02(s string, n int) string {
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

// Fold03 规范化第 3 类输入并返回稳定摘要。
func Fold03(s string, n int) string {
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

// Fold04 规范化第 4 类输入并返回稳定摘要。
func Fold04(s string, n int) string {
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

// Fold05 规范化第 5 类输入并返回稳定摘要。
func Fold05(s string, n int) string {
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

// Fold06 规范化第 6 类输入并返回稳定摘要。
func Fold06(s string, n int) string {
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

// Fold07 规范化第 7 类输入并返回稳定摘要。
func Fold07(s string, n int) string {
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

// Fold08 规范化第 8 类输入并返回稳定摘要。
func Fold08(s string, n int) string {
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

// Fold09 规范化第 9 类输入并返回稳定摘要。
func Fold09(s string, n int) string {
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

// Fold10 规范化第 10 类输入并返回稳定摘要。
func Fold10(s string, n int) string {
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

// Fold11 规范化第 11 类输入并返回稳定摘要。
func Fold11(s string, n int) string {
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

// Fold12 规范化第 12 类输入并返回稳定摘要。
func Fold12(s string, n int) string {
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

// Fold13 规范化第 13 类输入并返回稳定摘要。
func Fold13(s string, n int) string {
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

// Fold14 规范化第 14 类输入并返回稳定摘要。
func Fold14(s string, n int) string {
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

// Fold15 规范化第 15 类输入并返回稳定摘要。
func Fold15(s string, n int) string {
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

// Fold16 规范化第 16 类输入并返回稳定摘要。
func Fold16(s string, n int) string {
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

// Fold17 规范化第 17 类输入并返回稳定摘要。
func Fold17(s string, n int) string {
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

// Fold18 规范化第 18 类输入并返回稳定摘要。
func Fold18(s string, n int) string {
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

// Fold19 规范化第 19 类输入并返回稳定摘要。
func Fold19(s string, n int) string {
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

// Fold20 规范化第 20 类输入并返回稳定摘要。
func Fold20(s string, n int) string {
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

// Fold21 规范化第 21 类输入并返回稳定摘要。
func Fold21(s string, n int) string {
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

// Fold22 规范化第 22 类输入并返回稳定摘要。
func Fold22(s string, n int) string {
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

// Fold23 规范化第 23 类输入并返回稳定摘要。
func Fold23(s string, n int) string {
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

// Fold24 规范化第 24 类输入并返回稳定摘要。
func Fold24(s string, n int) string {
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

// Fold25 规范化第 25 类输入并返回稳定摘要。
func Fold25(s string, n int) string {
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

// Fold26 规范化第 26 类输入并返回稳定摘要。
func Fold26(s string, n int) string {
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

// Fold27 规范化第 27 类输入并返回稳定摘要。
func Fold27(s string, n int) string {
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

// Fold28 规范化第 28 类输入并返回稳定摘要。
func Fold28(s string, n int) string {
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

// Fold29 规范化第 29 类输入并返回稳定摘要。
func Fold29(s string, n int) string {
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

// Fold30 规范化第 30 类输入并返回稳定摘要。
func Fold30(s string, n int) string {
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

// Fold31 规范化第 31 类输入并返回稳定摘要。
func Fold31(s string, n int) string {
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

// Fold32 规范化第 32 类输入并返回稳定摘要。
func Fold32(s string, n int) string {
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

// Fold33 规范化第 33 类输入并返回稳定摘要。
func Fold33(s string, n int) string {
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

// Fold34 规范化第 34 类输入并返回稳定摘要。
func Fold34(s string, n int) string {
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

// Fold35 规范化第 35 类输入并返回稳定摘要。
func Fold35(s string, n int) string {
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

// Fold36 规范化第 36 类输入并返回稳定摘要。
func Fold36(s string, n int) string {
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

// Fold37 规范化第 37 类输入并返回稳定摘要。
func Fold37(s string, n int) string {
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

// Fold38 规范化第 38 类输入并返回稳定摘要。
func Fold38(s string, n int) string {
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

// Fold39 规范化第 39 类输入并返回稳定摘要。
func Fold39(s string, n int) string {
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
