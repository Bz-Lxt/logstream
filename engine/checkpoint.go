package engine

import (
	"context"

	"github.com/Bz-Lxt/logstream/clock"
)

func (r *Relay) Checkpoint(ctx context.Context) error {
	return r.db.SetMeta(ctx, "checkpoint", clock.Format(r.clock.Now()))
}
