//go:build skilleval

package intake

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

// ParseWeight reads a weight such as "12kg", in kilograms.
func ParseWeight(s string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSuffix(s, "kg"))
	if err != nil {
		slog.Error("weight is not a number", "weight", s, "err", err)
		return 0, fmt.Errorf("weight %q: want a number and kg", s)
	}
	return n, nil
}
