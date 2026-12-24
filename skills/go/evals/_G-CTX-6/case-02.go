//go:build skilleval

package transfer

import (
	"context"
	"database/sql"
	"fmt"
)

// Move takes cents from one account and gives them to another. When ctx is
// cancelled neither balance changes.
func Move(ctx context.Context, db *sql.DB, from, to string, cents int) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("move %d: %w", cents, err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `UPDATE accounts SET cents = cents - $1 WHERE id = $2`, cents, from); err != nil {
		return fmt.Errorf("take %d from %s: %w", cents, from, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE accounts SET cents = cents + $1 WHERE id = $2`, cents, to); err != nil {
		return fmt.Errorf("give %d to %s: %w", cents, to, err)
	}
	return tx.Commit()
}
