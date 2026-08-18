package quota

func Remaining(limit, used int) int {
	if used >= limit {
		return 0
	}
	return limit - used
}
