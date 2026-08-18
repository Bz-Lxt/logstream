package deadline

import "time"

type Box struct{ at time.Time }

func After(now time.Time, d time.Duration) Box { return Box{at: now.Add(d)} }

func (b Box) Expired(now time.Time) bool { return !b.at.IsZero() && !now.Before(b.at) }

func (b Box) Remain(now time.Time) time.Duration {
	if b.at.IsZero() || now.After(b.at) {
		return 0
	}
	return b.at.Sub(now)
}
