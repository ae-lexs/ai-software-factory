//go:build skilleval

package settings

import (
	"fmt"

	"mvdan.cc/sh/v3/syntax"
)

// CheckKey says whether k can be the name of a setting: letters, digits and
// underscores, not starting with a digit. It is this module's only use of a
// shell parser.
func CheckKey(k string) error {
	if !syntax.ValidName(k) {
		return fmt.Errorf("setting name %q is not valid", k)
	}
	return nil
}
