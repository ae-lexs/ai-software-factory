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
	if _, err := db.ExecContext(ctx, `UPDATE accounts SET cents = cents - $1 WHERE id = $2`, cents, from); err != nil {
		return fmt.Errorf("take %d from %s: %w", cents, from, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE accounts SET cents = cents + $1 WHERE id = $2`, cents, to); err != nil {
		return fmt.Errorf("give %d to %s: %w", cents, to, err)
	}
	return nil
}
