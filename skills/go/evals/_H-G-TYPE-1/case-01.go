//go:build skilleval

package checkout

import "fmt"

// Desk is what this package needs from the rest of the program, which has two:
// the shop's, and one that keeps everything in memory.
type Desk interface {
	Stock(article string) int
	Reserve(article string, n int) error
	Charge(customer string, cents int) error
	Receipt(customer string, cents int) error
}

// Buy sells n of article to customer, for cents in all. Callers test its
// error for the ones that the parts it uses give.
func Buy(d Desk, customer, article string, n, cents int) error {
	if have := d.Stock(article); have < n {
		return fmt.Errorf("%s: %d asked for, %d in stock", article, n, have)
	}
	if err := d.Reserve(article, n); err != nil {
		return fmt.Errorf("%s not reserved: %w", article, err)
	}
	if err := d.Charge(customer, cents); err != nil {
		return fmt.Errorf("%s not charged: %w", customer, err)
	}
	if err := d.Receipt(customer, cents); err != nil {
		return fmt.Errorf("no receipt for %s: %w", customer, err)
	}
	return nil
}
