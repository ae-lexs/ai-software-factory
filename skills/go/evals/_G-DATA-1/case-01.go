//go:build skilleval

package rates

import "maps"

// WithDiscount gives the prices with pct percent off, and leaves base as it is.
func WithDiscount(base map[string]int, pct int) map[string]int {
	out := maps.Clone(base)
	for sku, cents := range out {
		out[sku] = cents * (100 - pct) / 100
	}
	return out
}
