package wal

func Intact(recs []Record) bool {
	var prev uint64
	for _, rec := range recs {
		if rec.Seq < prev {
			return false
		}
		prev = rec.Seq
	}
	return true
}
