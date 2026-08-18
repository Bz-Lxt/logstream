package engine

func (r *Relay) ReadyCount() int64 { return r.metric.Get("enqueued") + r.metric.Get("appended") }
