//go:build skilleval

package coupon

import "time"

// Coupon is a discount that ends.
type Coupon struct {
	Code string
	Ends time.Time
}

// Usable says whether the coupon still counts at the time now.
func (c Coupon) Usable(now time.Time) bool {
	return now.Before(c.Ends)
}
