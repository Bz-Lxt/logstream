package engine

import (
	"context"

	"github.com/Bz-Lxt/logstream/catalog"
	"github.com/Bz-Lxt/logstream/types"
)

// Snapshot 聚合一个信箱里最新一条信封及其可读标签。
type Snapshot struct {
	Mail  types.Envelope `json:"mail"`
	Label string         `json:"label"`
}

// Head 返回指定信箱里最新一条信封的快照。box 为空时默认取 inbound。
// 信箱为空时返回 ErrNotFound。
func (r *Relay) Head(ctx context.Context, box string) (Snapshot, error) {
	if box == "" {
		box = types.BoxInbound
	}
	all, err := r.db.ListBox(ctx, box)
	if err != nil {
		return Snapshot{}, err
	}
	head := latest(all)
	if head == nil {
		return Snapshot{}, types.ErrNotFound
	}
	return Snapshot{Mail: *head, Label: catalog.Describe(head.Box)}, nil
}

// latest 取信封切片里最后一条的指针；切片为空时返回 nil。
func latest(all []types.Envelope) *types.Envelope {
	if len(all) == 0 {
		return nil
	}
	return &all[len(all)-1]
}
