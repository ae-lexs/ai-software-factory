//go:build skilleval

// Package retry repeats a call that failed. Its import path is
// example.com/shop/internal/retry, in the module of the shop's server, and the
// server is the only program that uses it.
package retry

import (
	"errors"
	"fmt"
)

// Do calls f until it works, at most n times. Callers test its error for the ones
// that f gives.
func Do(n int, f func() error) error {
	err := errors.New("not tried")
	for range n {
		if err = f(); err == nil {
			return nil
		}
	}
	return fmt.Errorf("after %d tries: %w", n, err)
}
