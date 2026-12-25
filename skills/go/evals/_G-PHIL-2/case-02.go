//go:build skilleval

package settings

import "fmt"

// CheckKey says whether k can be the name of a setting: letters, digits and
// underscores, not starting with a digit.
func CheckKey(k string) error {
	if k == "" {
		return fmt.Errorf("setting name is empty")
	}
	for i, r := range k {
		letter := r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		digit := r >= '0' && r <= '9'
		if !letter && (!digit || i == 0) {
			return fmt.Errorf("setting name %q is not valid", k)
		}
	}
	return nil
}
