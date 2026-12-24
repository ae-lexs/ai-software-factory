//go:build skilleval

package ledger

import "errors"

// Version is this module's next release. 1.3.0, the last one, exported
// ErrNoAccount, which Balance returned for an account that isn't there.
const Version = "1.4.0"

// ErrUnknownAccount is returned for an account that isn't there.
var ErrUnknownAccount = errors.New("unknown account")

// Ledger holds balances in cents, by account.
type Ledger map[string]int

// Balance gives an account's balance, or ErrUnknownAccount.
func (l Ledger) Balance(id string) (int, error) {
	cents, ok := l[id]
	if !ok {
		return 0, ErrUnknownAccount
	}
	return cents, nil
}
