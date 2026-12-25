//go:build skilleval

package api

import (
	"context"
	"net/http"
	"time"
)

// Server is the program's HTTP side, one of the parts that main starts and
// stops.
type Server struct {
	HTTP http.Server
}

// Stop lets the requests under way finish, for up to ten seconds.
func (s *Server) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.HTTP.Shutdown(ctx)
}
