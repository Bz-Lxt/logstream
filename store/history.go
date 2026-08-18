package store

import (
	"context"

	"github.com/Bz-Lxt/logstream/types"
)

func (db *DB) Recent(ctx context.Context, limit int) ([]types.Envelope, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT id,sender,recipient,subject,body,status,box,tries,defer_to,reason,created,updated
		FROM envelopes ORDER BY created DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Envelope
	for rows.Next() {
		var e types.Envelope
		if err := rows.Scan(&e.ID, &e.From, &e.To, &e.Subject, &e.Body, &e.Status, &e.Box, &e.Tries, &e.DeferTo, &e.Reason, &e.Created, &e.Updated); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
