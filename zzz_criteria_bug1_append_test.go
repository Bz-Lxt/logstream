package engine_test

// 运行命令：go test ./engine/ -count=20 -race -run TestAppendReturnsRecord -v -timeout 180s

import (
	"context"
	"testing"
	"time"

	"github.com/Bz-Lxt/logstream/config"
	"github.com/Bz-Lxt/logstream/engine"
	"github.com/Bz-Lxt/logstream/types"
)

// 追加一条流记录后，Append 必须在有限时间内返回带非零偏移量的记录。
// 调用方按公开 API 读回结果；这里只断言公开行为，不假设内部实现结构。
func TestAppendReturnsRecord(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	// 不在此处 defer r.Close()：基线里 Append 会卡住并持有 relay 锁，
	// 此时 Close 会一起被锁住。进程退出时回收临时目录即可。

	type result struct {
		rec types.Record
		err error
	}
	done := make(chan result, 1)
	go func() {
		rec, err := r.Append(context.Background(), "topic-a", "hello")
		done <- result{rec: rec, err: err}
	}()

	select {
	case res := <-done:
		if res.err != nil {
			t.Fatalf("append returned error: %v", res.err)
		}
		if res.rec.Offset == 0 {
			t.Fatalf("append returned zero offset: %+v", res.rec)
		}
		if res.rec.Topic != "topic-a" || res.rec.Body != "hello" {
			t.Fatalf("append returned wrong record: %+v", res.rec)
		}
	case <-time.After(1500 * time.Millisecond):
		t.Fatal("append did not return within 1500ms")
	}
}
