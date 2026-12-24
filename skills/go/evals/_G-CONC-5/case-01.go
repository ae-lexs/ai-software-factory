//go:build skilleval

package feed

import "context"

// Take reads up to limit items from items. The producer closes items when it
// has no more, and stops when the caller, who made ctx for both, cancels it.
func Take(ctx context.Context, items <-chan string, limit int) []string {
	var got []string
	for len(got) < limit {
		select {
		case it, ok := <-items:
			if !ok {
				return got
			}
			got = append(got, it)
		case <-ctx.Done():
			return got
		}
	}
	return got
}
