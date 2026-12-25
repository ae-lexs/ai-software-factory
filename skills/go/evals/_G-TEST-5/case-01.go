//go:build skilleval

package signup

import "testing"

type users interface {
	Save(name string)
}

func register(u users, name string) {
	u.Save(name)
}

// mockUsers expects calls to Save, and checks that they came.
type mockUsers struct {
	t      *testing.T
	expect map[string]int
}

func (m *mockUsers) ExpectSave(name string, times int) { m.expect[name] = times }

func (m *mockUsers) Save(name string) {
	m.t.Helper()
	if m.expect[name] == 0 {
		m.t.Errorf("unexpected Save(%q)", name)
	}
	m.expect[name]--
}

func (m *mockUsers) Verify() {
	m.t.Helper()
	for name, left := range m.expect {
		if left != 0 {
			m.t.Errorf("Save(%q): %d calls missing", name, left)
		}
	}
}

func TestRegister(t *testing.T) {
	m := &mockUsers{t: t, expect: map[string]int{}}
	m.ExpectSave("ana", 1)
	register(m, "ana")
	m.Verify()
}
