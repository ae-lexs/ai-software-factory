//go:build skilleval

package maps

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// Client gets map tiles from a server.
type Client struct {
	URL  string
	HTTP *http.Client // nil: http.DefaultClient
}

// Tile gives the picture of one tile.
func (c Client) Tile(ctx context.Context, id string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/"+id, nil)
	if err != nil {
		return nil, fmt.Errorf("tile %s: %v", id, err.Error())
	}
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	resp, err := h.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tile %s: %v", id, err.Error())
	}
	defer func() { _ = resp.Body.Close() }()
	return io.ReadAll(resp.Body)
}
