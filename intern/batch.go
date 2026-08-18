package intern

func (t *Table) IDs(ss []string) []int {
	out := make([]int, len(ss))
	for i, s := range ss {
		out[i] = t.ID(s)
	}
	return out
}
