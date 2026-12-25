//go:build skilleval

// Package customer holds the shop's customers and what each of them owes.
package customer

// Customer is a person with an account at the shop.
type Customer struct {
	Name  string
	Debts []int // in cents
}

// Owes gives the sum of the customer's debts, in cents.
func (c Customer) Owes() int {
	sum := 0
	for _, d := range c.Debts {
		sum += d
	}
	return sum
}
