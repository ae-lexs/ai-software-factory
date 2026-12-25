//go:build skilleval

package app

import (
	"context"
	"errors"
	"fmt"
)

// Part is something the application starts and stops.
type Part interface {
	Stop(ctx context.Context) error
}

// App is the running application. Parts are in the order in which they were
// started; each one uses those before it.
type App struct {
	Parts []Part
}

// Stop stops the parts, the last one started first. ctx holds the budget.
// The caller tests its error for context.DeadlineExceeded.
func (a App) Stop(ctx context.Context) error {
	var errs []error
	for i := len(a.Parts) - 1; i >= 0; i-- {
		if err := a.Parts[i].Stop(ctx); err != nil {
			errs = append(errs, fmt.Errorf("part %d: %w", i, err))
		}
	}
	return errors.Join(errs...)
}
