package engine_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Bz-Lxt/logstream/config"
	"github.com/Bz-Lxt/logstream/engine"
	"github.com/Bz-Lxt/logstream/types"
)

// TestEnqueueRejectsMissingSender 确认缺少发件人的信封不会被当成有效信件入队。
func TestEnqueueRejectsMissingSender(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open relay: %v", err)
	}
	defer r.Close()
	_, err = r.Enqueue(context.Background(), types.Envelope{
		From:    "",
		To:      "b@local",
		Subject: "hi",
		Body:    "x",
	})
	if !errors.Is(err, types.ErrInvalid) {
		t.Fatalf("envelope with empty sender must be rejected as ErrInvalid, got err=%v", err)
	}
}

// TestEnqueueRejectsMissingRecipient 确认缺少收件人的信封不会被当成有效信件入队。
func TestEnqueueRejectsMissingRecipient(t *testing.T) {
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open relay: %v", err)
	}
	defer r.Close()
	_, err = r.Enqueue(context.Background(), types.Envelope{
		From:    "a@local",
		To:      "",
		Subject: "hi",
		Body:    "x",
	})
	if !errors.Is(err, types.ErrInvalid) {
		t.Fatalf("envelope with empty recipient must be rejected as ErrInvalid, got err=%v", err)
	}
}
