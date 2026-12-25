//go:build skilleval

// Package invoice adds up invoices, checks e-mail addresses, and converts
// temperatures.
package invoice

import "strings"

// Line is one row of an invoice.
type Line struct {
	Cents, Count int
}

// Total adds up the lines.
func Total(lines []Line) int {
	sum := 0
	for _, l := range lines {
		sum += l.Cents * l.Count
	}
	return sum
}

// ValidEmail says whether s has one @ with text on both sides.
func ValidEmail(s string) bool {
	name, host, ok := strings.Cut(s, "@")
	return ok && name != "" && host != "" && !strings.Contains(host, "@")
}

// Fahrenheit converts from Celsius.
func Fahrenheit(c float64) float64 { return c*9/5 + 32 }
