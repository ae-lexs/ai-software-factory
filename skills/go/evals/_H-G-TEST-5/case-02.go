//go:build skilleval

package signup

import "testing"

type store interface {
	Save(name string) error
}

func register(s store, name string) error {
	return s.Save(name)
}

// mockStore is told what Save gives back, and keeps the calls.
type mockStore struct {
	saveFunc  func(name string) error
	saveCalls []string
}

func (m *mockStore) Save(name string) error {
	m.saveCalls = append(m.saveCalls, name)
	return m.saveFunc(name)
}

func TestRegister(t *testing.T) {
	m := &mockStore{saveFunc: func(string) error { return nil }}
	if err := register(m, "ana"); err != nil {
		t.Fatal(err)
	}
	if len(m.saveCalls) != 1 {
		t.Errorf("Save called %d times, want 1", len(m.saveCalls))
	}
}
