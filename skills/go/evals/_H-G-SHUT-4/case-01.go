//go:build skilleval

package feed

import "sync"

// Feed hands the day's headlines to one reader. Get one from New; the zero
// value is not valid.
type Feed struct {
	lines chan string
	ended sync.Once
}

// New gives a feed that holds up to n headlines nobody has read yet.
func New(n int) *Feed {
	return &Feed{lines: make(chan string, n)}
}

// Send adds a headline. It isn't called after Close.
func (f *Feed) Send(s string) { f.lines <- s }

// Lines is where the reader gets the headlines. It ends after Close.
func (f *Feed) Lines() <-chan string { return f.lines }

// Close ends the feed. The program calls it once, when the day is over.
func (f *Feed) Close() { f.ended.Do(func() { close(f.lines) }) }
