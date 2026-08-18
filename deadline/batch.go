package deadline

import "time"

func Soonest(boxes []Box, now time.Time) time.Duration {
	var best time.Duration
	first := true
	for _, b := range boxes {
		r := b.Remain(now)
		if first || r < best {
			best = r
			first = false
		}
	}
	return best
}
