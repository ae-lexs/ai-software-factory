//go:build skilleval

// Package slug turns titles into the last part of a page's address.
package slug

import "strings"

// From gives the address part for title: lower case, words joined by dashes.
func From(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), "-")
}
