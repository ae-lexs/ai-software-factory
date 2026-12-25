//go:build skilleval

package basket

import "testing"

type basket struct{ items []string }

func (b *basket) add(it string) { b.items = append(b.items, it) }

func (b *basket) clear() { b.items = nil }

func TestAdd(t *testing.T) {
	var b basket
	b.add("tea")
	if len(b.items) != 1 {
		t.Errorf("%d items, want 1", len(b.items))
	}
}

func TestClear(t *testing.T) {
	b := basket{items: []string{"tea"}}
	b.clear()
	if len(b.items) != 0 {
		t.Errorf("%d items, want 0", len(b.items))
	}
}
