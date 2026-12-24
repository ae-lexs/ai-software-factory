//go:build skilleval

package rates

// WithDiscount gives the prices with pct percent off, and leaves base as it is.
func WithDiscount(base map[string]int, pct int) map[string]int {
	out := base
	for sku, cents := range out {
		out[sku] = cents * (100 - pct) / 100
	}
	return out
}
