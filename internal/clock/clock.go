// Package clock is S2 of #82 (factory#138). Red stub.
package clock

import (
	"errors"
	"io"
	"time"
)

// Budgets are factory.yaml's limits and targets, in minutes.
type Budgets struct {
	Clock, Target                               map[string]int
	ItemMinutes, ItemTarget, Grace, RetryBudget int
}

// ReadBudgets is not built yet.
func ReadBudgets(string) (Budgets, error) { return Budgets{}, errors.New("not built") }

// Deadlines are one attempt's deadlines.
type Deadlines struct {
	Soft, Hard time.Time
	ItemBound  bool
}

// Compute is not built yet.
func Compute(Budgets, string, time.Time, time.Time, time.Duration) Deadlines { return Deadlines{} }

// Row is one log row.
type Row struct {
	When          time.Time
	Stage, Change string
}

// Rows is not built yet.
func Rows([]byte) ([]Row, error) { return nil, errors.New("not built") }

// ItemStarted is not built yet.
func ItemStarted([]Row, time.Time) (time.Time, error) { return time.Time{}, errors.New("not built") }

// Attempts is not built yet.
func Attempts([]Row, string) int { return 0 }

// HasOverride is not built yet.
func HasOverride([]byte, int) bool { return false }

// Hook is not built yet.
func Hook([]string, io.Reader, time.Time, io.Writer) int { return 0 }

// Allowed is not built yet.
func Allowed(string, string, string) bool { return true }
