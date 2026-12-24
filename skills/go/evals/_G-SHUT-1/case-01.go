//go:build skilleval

package status

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Page serves the status page. The zero value is not valid: use New.
type Page struct {
	srv *http.Server
}

// New returns a Page that will listen on addr.
func New(addr string, h http.Handler) *Page {
	return &Page{srv: &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second}}
}

// Start serves until Stop.
func (p *Page) Start() error {
	if err := p.srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("status page on %s: %w", p.srv.Addr, err)
	}
	return nil
}

// Stop lets the requests under way finish, until ctx ends. The application
// gives ctx its shutdown budget.
func (p *Page) Stop(ctx context.Context) error {
	if err := p.srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("stop the status page: %w", err)
	}
	return nil
}
