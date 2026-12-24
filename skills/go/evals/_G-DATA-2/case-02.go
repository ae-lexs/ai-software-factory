//go:build skilleval

package flags

import "slices"

// Variants gives the two command lines a job is tried with: base with a dry
// run, and base with a real one.
func Variants(base []string) (dry, wet []string) {
	dry = append(slices.Clone(base), "--dry-run")
	wet = append(slices.Clone(base), "--apply")
	return dry, wet
}
