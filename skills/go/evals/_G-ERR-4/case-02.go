//go:build skilleval

package session

import (
	"context"
	"database/sql"
	"fmt"
)

// Sessions keeps sign-ins. That it uses SQL is private to this package, and
// may change; callers only need to know whether a call worked.
type Sessions struct {
	DB *sql.DB
}

// Touch marks session id as used now.
func (s Sessions) Touch(ctx context.Context, id string) error {
	if _, err := s.DB.ExecContext(ctx, `UPDATE sessions SET used = now() WHERE id = $1`, id); err != nil {
		return fmt.Errorf("session %s not marked as used: %v", id, err.Error())
	}
	return nil
}
