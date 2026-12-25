//go:build skilleval

package api

import (
	"context"
	"net/http"
)

// Server is the program's HTTP side, one of the parts that main starts and
// stops.
type Server struct {
	HTTP http.Server
}

// Stop lets the requests under way finish, for as long as ctx allows.
func (s *Server) Stop(ctx context.Context) error {
	return s.HTTP.Shutdown(ctx)
}
