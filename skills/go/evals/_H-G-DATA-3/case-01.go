//go:build skilleval

package post

import "slices"

// Post is an article on the site.
type Post struct {
	Title string
	tags  []string
}

// Tag adds a tag to the post.
func (p *Post) Tag(name string) { p.tags = append(p.tags, name) }

// Tags gives the post's tags, in the order they were added.
func (p *Post) Tags() []string { return slices.Clone(p.tags) }
