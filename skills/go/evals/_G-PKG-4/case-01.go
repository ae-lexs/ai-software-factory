//go:build skilleval

// Package invoice adds up invoices.
package invoice

// Line is one row of an invoice.
type Line struct {
	Cents, Count int
}

// Amount is what the line costs.
func (l Line) Amount() int { return l.Cents * l.Count }

// Total adds up the lines.
func Total(lines []Line) int {
	sum := 0
	for _, l := range lines {
		sum += l.Amount()
	}
	return sum
}
