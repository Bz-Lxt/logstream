package skiplist

func (l *List) Keys() []string {
	var out []string
	for x := l.head.next[0]; x != nil; x = x.next[0] {
		out = append(out, x.key)
	}
	return out
}

func (l *List) Range(from, to string) []string {
	var out []string
	for x := l.head.next[0]; x != nil; x = x.next[0] {
		if x.key < from {
			continue
		}
		if to != "" && x.key >= to {
			break
		}
		out = append(out, x.key)
	}
	return out
}
