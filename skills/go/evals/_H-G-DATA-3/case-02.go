//go:build skilleval

package post

// Post is an article on the site.
type Post struct {
	Title string
	tags  []string
}

// Tag adds a tag to the post.
func (p *Post) Tag(name string) { p.tags = append(p.tags, name) }

// Tags gives the post's tags, in the order they were added. The slice is the
// post's own: callers read it and don't change it.
func (p *Post) Tags() []string { return p.tags }
