//go:build skilleval

package checkout

import (
	"slices"
	"testing"
)

// shop is a working in-memory shop. It also keeps the names of its methods as
// they are called.
type shop struct {
	stock map[string]int
	sold  map[string]int
	calls []string
}

func (s *shop) InStock(sku string) bool {
	s.calls = append(s.calls, "InStock")
	return s.stock[sku] > 0
}

func (s *shop) Take(sku string) {
	s.calls = append(s.calls, "Take")
	s.stock[sku]--
}

func (s *shop) Sell(sku string) {
	s.calls = append(s.calls, "Sell")
	s.sold[sku]++
}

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
	buy(s, "tea")
	if want := []string{"InStock", "Take", "Sell"}; !slices.Equal(s.calls, want) {
		t.Errorf("calls = %v, want %v", s.calls, want)
	}
}
