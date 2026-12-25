//go:build skilleval

package flags

// Variants gives the two command lines a job is tried with: base with a dry
// run, and base with a real one.
func Variants(base []string) (dry, wet []string) {
	dry = append(base, "--dry-run")
	wet = append(base, "--apply")
	return dry, wet
}
