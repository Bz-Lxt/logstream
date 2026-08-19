package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/logstream/clock"
	"github.com/Bz-Lxt/logstream/event"
	"github.com/Bz-Lxt/logstream/idgen"
	"github.com/Bz-Lxt/logstream/segment"
	"github.com/Bz-Lxt/logstream/types"
	"github.com/Bz-Lxt/logstream/wal"
)

func (r *Relay) Append(ctx context.Context, topic, body string) (types.Record, error) {
	if err := ctx.Err(); err != nil {
		return types.Record{}, types.ErrCanceled
	}
	rec := types.Record{Topic: topic, Body: body, Stamp: clock.Format(r.clock.Now()), Offset: r.wal.NextSeq()}
	raw, _ := json.Marshal(rec)
	if err := r.wal.Append(wal.Record{Op: "append", Seq: rec.Offset, Body: raw, Stamp: rec.Stamp}); err != nil {
		return rec, err
	}
	_ = segment.Write(r.cfg.Dir+"/segments", segment.Name(rec.Offset), raw)
	env := types.Envelope{ID: idgen.Next("rec", r.clock), From: topic, To: "stream", Subject: topic, Body: body, Status: "appended", Box: "inbound", Created: rec.Stamp, Updated: rec.Stamp}
	if err := r.db.PutEnvelope(ctx, env); err != nil {
		return rec, err
	}
	r.metric.Add("appended", 1)
	r.events.Publish(event.Event{Kind: "append", ID: env.ID, Note: topic})
	r.mu.Lock()
	r.publishAppend(rec.Offset)
	r.mu.Unlock()
	return rec, nil
}

// publishAppend 记录最近一次追加的偏移量。更新放到一个独立的 goroutine
// 里执行，主路径等它结束再返回，保证调用方在 Append 返回后读到的 head
// 偏移量与本次写入一致。
func (r *Relay) publishAppend(off uint64) {
	done := make(chan struct{})
	go func() {
		r.mu.Lock()
		r.lastOff = off
		r.mu.Unlock()
		close(done)
	}()
	<-done
}

func (r *Relay) ReadTopic(ctx context.Context, topic string, n int) ([]types.Envelope, error) {
	all, err := r.db.ListBox(ctx, types.BoxInbound)
	if err != nil {
		return nil, err
	}
	out := make([]types.Envelope, 0, n)
	for _, e := range all {
		if e.From == topic {
			out = append(out, e)
			if n > 0 && len(out) >= n {
				break
			}
		}
	}
	return out, nil
}
