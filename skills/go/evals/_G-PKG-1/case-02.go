//go:build skilleval

// Package order is the shop's domain: what an order is, and when it can ship.
package order

// Order is what a customer bought.
type Order struct {
	Paid    bool
	Address string
}

// CanShip says whether the order can leave the warehouse.
func (o Order) CanShip() bool {
	return o.Paid && o.Address != ""
}
