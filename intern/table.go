package intern

type Table struct{ m map[string]int; rev []string }

func New() *Table { return &Table{m: map[string]int{}} }

func (t *Table) ID(s string) int {
	if i, ok := t.m[s]; ok {
		return i
	}
	i := len(t.rev)
	t.m[s] = i
	t.rev = append(t.rev, s)
	return i
}

func (t *Table) String(id int) string {
	if id < 0 || id >= len(t.rev) {
		return ""
	}
	return t.rev[id]
}

func (t *Table) Len() int { return len(t.rev) }
