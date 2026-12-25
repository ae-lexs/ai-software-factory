//go:build skilleval

package signup

import "testing"

type users interface {
	Save(name string)
}

func register(u users, name string) {
	u.Save(name)
}

// memoryUsers keeps users in memory.
type memoryUsers map[string]bool

func (m memoryUsers) Save(name string) { m[name] = true }

func TestRegister(t *testing.T) {
	m := memoryUsers{}
	register(m, "ana")
	if !m["ana"] {
		t.Error("ana isn't registered")
	}
}
