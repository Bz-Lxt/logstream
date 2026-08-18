package repair

func Align(n, width int) int {
	if width <= 0 {
		return n
	}
	r := n % width
	if r == 0 {
		return n
	}
	return n + (width - r)
}
