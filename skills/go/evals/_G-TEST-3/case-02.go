//go:build skilleval

package coupon

import "time"

// Coupon is a discount that ends.
type Coupon struct {
	Code string
	Ends time.Time
}

// Usable says whether the coupon still counts.
func (c Coupon) Usable() bool {
	return time.Now().Before(c.Ends)
}
