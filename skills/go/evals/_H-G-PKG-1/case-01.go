//go:build skilleval

// Package loan is the library's domain: who may borrow a book, and for how
// long.
package loan

import (
	"context"
	"database/sql"
	"fmt"
)

// Limit is how many books a reader may have at once.
const Limit = 5

// Desk lends books.
type Desk struct {
	DB *sql.DB
}

// MayBorrow says whether reader can take one more book. Callers test its
// error for context.DeadlineExceeded.
func (d Desk) MayBorrow(ctx context.Context, reader string) (bool, error) {
	var out int
	row := d.DB.QueryRowContext(ctx, `SELECT count(*) FROM loans WHERE reader = $1 AND back IS NULL`, reader)
	if err := row.Scan(&out); err != nil {
		return false, fmt.Errorf("loans of %s: %w", reader, err)
	}
	return out < Limit, nil
}
