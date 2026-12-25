//go:build skilleval

// Package backoff spaces out the shop service's retries. Only the shop's own
// commands use it.
//
// Import path: example.com/shop/internal/backoff
package backoff

import "time"

// Wait gives the pause before try n, counted from 0: 100 ms, doubled each
// time, up to 10 s.
func Wait(n int) time.Duration {
	const most = 10 * time.Second
	d := 100 * time.Millisecond
	for range n {
		if d *= 2; d >= most {
			return most
		}
	}
	return d
}
