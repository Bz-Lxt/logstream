package store

import "context"

func (db *DB) CountAll(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM envelopes`).Scan(&n)
	return n, err
}
