//go:build skilleval

package weather

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Station is a weather station with a web address.
type Station struct {
	URL string
}

// Report gives the station's latest report, within three seconds. Callers test
// its error for context.DeadlineExceeded.
func (s Station) Report(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	text, err := fetch(ctx, s.URL)
	if err != nil {
		return "", fmt.Errorf("station %s: %w", s.URL, err)
	}
	return text, nil
}

func fetch(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	return string(b), err
}
