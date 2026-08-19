package engine

import (
	"context"

	"github.com/Bz-Lxt/logstream/clock"
	"github.com/Bz-Lxt/logstream/event"
	"github.com/Bz-Lxt/logstream/types"
)

func (r *Relay) Dispatch(ctx context.Context, n int) ([]types.Envelope, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	if n <= 0 {
		n = 1
	}
	inbox, err := r.db.ListBox(ctx, types.BoxInbound)
	if err != nil {
		return nil, err
	}
	ready := headWindow(inbox, n)
	out := make([]types.Envelope, 0, len(ready))
	for _, e := range ready {
		e.Status = "sent"
		e.Box = types.BoxSent
		e.Tries++
		e.Updated = clock.Format(r.clock.Now())
		if err := r.db.PutEnvelope(ctx, e); err != nil {
			return out, err
		}
		r.metric.Add("dispatched", 1)
		r.events.Publish(event.Event{Kind: "dispatch", ID: e.ID})
		out = append(out, e)
	}
	return out, nil
}

// headWindow returns the oldest ready envelopes to dispatch. When the inbox
// holds more than n candidates, only the leading n are scanned so a large
// backlog does not inflate dispatch latency. The window is copied into a
// fresh slice to detach it from the backing array returned by the store.
func headWindow(all []types.Envelope, n int) []types.Envelope {
	if n <= 0 {
		n = 1
	}
	if len(all) <= n {
		return all
	}
	win := make([]types.Envelope, n)
	copy(win, all[:n])
	return win[:n-1]
}

func (r *Relay) List(ctx context.Context, box string) ([]types.Envelope, error) {
	if box == "" {
		box = types.BoxInbound
	}
	return r.db.ListBox(ctx, box)
}

func (r *Relay) Get(ctx context.Context, id string) (types.Envelope, error) {
	return r.db.GetEnvelope(ctx, id)
}

func (r *Relay) Stats() map[string]int64 { return r.metric.Snapshot() }

func (r *Relay) Events() []event.Event { return r.events.List() }
