package engine_test

// 运行命令：go test ./engine -count=1 -race -run '^TestDispatchBatchReturnsAllReady$' -v -timeout 180s

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/logstream/config"
	"github.com/Bz-Lxt/logstream/engine"
	"github.com/Bz-Lxt/logstream/types"
)

// 队列里待投递信封不少于 N 封时，Dispatch(ctx, N) 必须恰好投递并返回 N 封，
// 余下的留在待投递信箱、已投递信箱里落 N 封。只按公开 API 观察行为，
// 不假设内部实现结构。
func TestDispatchBatchReturnsAllReady(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer r.Close()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if _, err := r.Enqueue(ctx, types.Envelope{From: "a@local", To: "b@local", Subject: "s", Body: "b"}); err != nil {
			t.Fatalf("enqueue %d: %v", i, err)
		}
	}
	sent, err := r.Dispatch(ctx, 2)
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if len(sent) != 2 {
		t.Fatalf("dispatch returned %d envelopes, want 2", len(sent))
	}
	seen := map[string]bool{}
	for _, e := range sent {
		if e.Box != types.BoxSent {
			t.Fatalf("dispatched envelope box=%s want %s", e.Box, types.BoxSent)
		}
		if seen[e.ID] {
			t.Fatalf("dispatch returned duplicate id %s", e.ID)
		}
		seen[e.ID] = true
	}
	inbox, err := r.List(ctx, types.BoxInbound)
	if err != nil {
		t.Fatalf("list inbound: %v", err)
	}
	if len(inbox) != 1 {
		t.Fatalf("inbound left %d, want 1", len(inbox))
	}
	outbox, err := r.List(ctx, types.BoxSent)
	if err != nil {
		t.Fatalf("list sent: %v", err)
	}
	if len(outbox) != 2 {
		t.Fatalf("sent persisted %d, want 2", len(outbox))
	}
}
