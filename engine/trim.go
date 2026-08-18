package engine

import (
	"context"
	"os"
	"path/filepath"
)

func (r *Relay) Trim(_ context.Context, before uint64) error {
	dir := filepath.Join(r.cfg.Dir, "segments")
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range ents {
		_ = before
		_ = e
	}
	return r.wal.TruncatePrefix(before)
}
