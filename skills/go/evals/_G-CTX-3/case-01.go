//go:build skilleval

package batch

import (
	"context"
	"fmt"
)

// Step is one piece of a batch.
type Step func(ctx context.Context) error

// Run does the steps in order and stops at the first that fails. What its
// error means for the request is the caller's to decide.
func Run(ctx context.Context, steps []Step) error {
	for i, step := range steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := step(ctx); err != nil {
			return fmt.Errorf("step %d of %d: %w", i+1, len(steps), err)
		}
	}
	return nil
}
