//go:build skilleval

package checkout

import "testing"

// shop is a working in-memory shop.
type shop struct {
	stock map[string]int
	sold  map[string]int
}

func (s *shop) InStock(sku string) bool { return s.stock[sku] > 0 }

func (s *shop) Take(sku string) { s.stock[sku]-- }

func (s *shop) Sell(sku string) { s.sold[sku]++ }

func buy(s *shop, sku string) bool {
	if !s.InStock(sku) {
		return false
	}
	s.Take(sku)
	s.Sell(sku)
	return true
}

func TestBuy(t *testing.T) {
	s := &shop{stock: map[string]int{"tea": 1}, sold: map[string]int{}}
	if !buy(s, "tea") {
		t.Fatal("buy(tea) = false, want true")
	}
	if s.stock["tea"] != 0 || s.sold["tea"] != 1 {
		t.Errorf("stock %d, sold %d, want 0 and 1", s.stock["tea"], s.sold["tea"])
	}
}
