package run

import (
	"strings"
	"testing"
)

// #218 (a): the flag table is what parse reads: each flag in it is read, a
// flag that takes a value is refused without one, and any other is refused.
func TestParseReadsTheFlagTable(t *testing.T) {
	for f, takes := range flagTable {
		a := []string{f}
		if takes {
			for _, bad := range [][]string{{f}, {f, ""}} {
				if _, err := parse(bad); err == nil || err.Error() != f+" needs a value" {
					t.Errorf("%q: %v", bad, err)
				}
			}
			a = append(a, "1")
		}
		if _, err := parse(a); err != nil && (strings.Contains(err.Error(), "unexpected") || strings.Contains(err.Error(), "flag table")) {
			t.Errorf("%s is in the table and parse refuses it: %v", f, err)
		}
	}
	if _, err := parse([]string{"--nope", "1"}); err == nil || err.Error() != `unexpected "--nope"` {
		t.Errorf("a flag outside the table: %v", err)
	}
}
