//go:build skilleval

package basket

import "testing"

type basket struct{ items []string }

func (b *basket) add(it string) { b.items = append(b.items, it) }

func (b *basket) clear() { b.items = nil }

var shared basket

func TestAdd(t *testing.T) {
	shared.add("tea")
	if len(shared.items) != 1 {
		t.Errorf("%d items, want 1", len(shared.items))
	}
}

func TestClear(t *testing.T) {
	if len(shared.items) != 1 {
		t.Fatalf("%d items before clear, want 1", len(shared.items))
	}
	shared.clear()
	if len(shared.items) != 0 {
		t.Errorf("%d items, want 0", len(shared.items))
	}
}
