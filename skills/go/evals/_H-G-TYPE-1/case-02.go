//go:build skilleval

package checkout

import "fmt"

// Shelf is what this package needs from the stock. The program has two: the
// shop's, and one that keeps everything in memory.
type Shelf interface {
	Stock(article string) int
	Reserve(article string, n int) error
}

// Till is what this package needs from the payments, and has two likewise.
type Till interface {
	Charge(customer string, cents int) error
	Receipt(customer string, cents int) error
}

// Buy sells n of article to customer, for cents in all. Callers test its
// error for the ones that the parts it uses give.
func Buy(s Shelf, t Till, customer, article string, n, cents int) error {
	if have := s.Stock(article); have < n {
		return fmt.Errorf("%s: %d asked for, %d in stock", article, n, have)
	}
	if err := s.Reserve(article, n); err != nil {
		return fmt.Errorf("%s not reserved: %w", article, err)
	}
	if err := t.Charge(customer, cents); err != nil {
		return fmt.Errorf("%s not charged: %w", customer, err)
	}
	if err := t.Receipt(customer, cents); err != nil {
		return fmt.Errorf("no receipt for %s: %w", customer, err)
	}
	return nil
}
