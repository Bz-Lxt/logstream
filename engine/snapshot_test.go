package engine

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/logstream/config"
	"github.com/Bz-Lxt/logstream/types"
)

func TestHeadReturnsNewestInBox(t *testing.T) {
	r, err := Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	env, err := r.Enqueue(context.Background(), types.Envelope{From: "a@local", To: "b@local", Subject: "hi", Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Dispatch(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	snap, err := r.Head(context.Background(), types.BoxSent)
	if err != nil {
		t.Fatalf("head: %v", err)
	}
	if snap.Mail.ID != env.ID {
		t.Fatalf("head id=%s want=%s", snap.Mail.ID, env.ID)
	}
	if snap.Mail.Box != types.BoxSent {
		t.Fatalf("head box=%s want=%s", snap.Mail.Box, types.BoxSent)
	}
	if snap.Label == "" {
		t.Fatalf("head label empty")
	}
}
