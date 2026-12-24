//go:build skilleval

package app

import (
	"context"
	"errors"
)

// Part is something the application starts and stops.
type Part interface {
	Stop(ctx context.Context) error
}

// App is the running application. It started the database first, then the
// queue, which uses the database, then the HTTP server, which uses both.
type App struct {
	Database, Queue, Server Part
}

// Stop stops every part, and reports each that fails. ctx holds the budget.
func (a App) Stop(ctx context.Context) error {
	return errors.Join(
		a.Database.Stop(ctx),
		a.Queue.Stop(ctx),
		a.Server.Stop(ctx),
	)
}
