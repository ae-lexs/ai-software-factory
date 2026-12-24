//go:build skilleval

// Package order is the shop's domain: what an order is, and when it can ship.
package order

import (
	"encoding/json"
	"net/http"
)

// Order is what a customer bought.
type Order struct {
	Paid    bool
	Address string
}

// CanShip says whether the order in the request's body can leave the
// warehouse.
func CanShip(r *http.Request) bool {
	var o Order
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		return false
	}
	return o.Paid && o.Address != ""
}
