//go:build skilleval

package signup

import "testing"

// pager sends a text message to a phone. Nothing can be read back from it.
type pager interface {
	Send(phone, text string) error
}

func welcome(p pager, phone string) error {
	return p.Send(phone, "welcome")
}

// mockPager is told what Send gives back, and keeps the calls.
type mockPager struct {
	sendFunc  func(phone, text string) error
	sendCalls []string
}

func (m *mockPager) Send(phone, text string) error {
	m.sendCalls = append(m.sendCalls, phone)
	return m.sendFunc(phone, text)
}

func TestWelcome(t *testing.T) {
	m := &mockPager{sendFunc: func(string, string) error { return nil }}
	if err := welcome(m, "555-0100"); err != nil {
		t.Fatal(err)
	}
	if len(m.sendCalls) != 1 {
		t.Errorf("Send called %d times, want 1", len(m.sendCalls))
	}
}
