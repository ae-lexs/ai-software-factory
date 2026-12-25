//go:build skilleval

// Package loan is the library's domain: who may borrow a book, and for how
// long.
package loan

import (
	"context"
	"fmt"
)

// Limit is how many books a reader may have at once.
const Limit = 5

// Loans is what the domain needs from the storage. Package postgres, which
// imports this one, implements it.
type Loans interface {
	Out(ctx context.Context, reader string) (int, error)
}

// Desk lends books.
type Desk struct {
	Loans Loans
}

// MayBorrow says whether reader can take one more book. Callers test its
// error for context.DeadlineExceeded.
func (d Desk) MayBorrow(ctx context.Context, reader string) (bool, error) {
	out, err := d.Loans.Out(ctx, reader)
	if err != nil {
		return false, fmt.Errorf("loans of %s: %w", reader, err)
	}
	return out < Limit, nil
}
