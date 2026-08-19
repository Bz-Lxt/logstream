package engine_test

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/logstream/config"
	"github.com/Bz-Lxt/logstream/engine"
	"github.com/Bz-Lxt/logstream/types"
)

// 取一个恒为空的信箱的最新快照必须优雅返回未找到，不能让进程崩溃。
func TestHeadEmptyMailboxNoCrash(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer r.Close()
	var (
		snap engine.Snapshot
		got  error
	)
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Fatalf("Head on empty mailbox crashed instead of returning ErrNotFound: %v", rec)
			}
		}()
		snap, got = r.Head(context.Background(), "outbound")
	}()
	if got != types.ErrNotFound {
		t.Fatalf("want ErrNotFound on empty mailbox, got %v", got)
	}
	_ = snap
}
