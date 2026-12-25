//go:build skilleval

// Package utils turns titles into the last part of a page's address.
package utils

import "strings"

// Slug gives the address part for title: lower case, words joined by dashes.
func Slug(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), "-")
}
