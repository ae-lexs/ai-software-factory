//go:build skilleval

package thumbs

import "strconv"

// Namer names the file of a thumbnail.
type Namer interface {
	Name(id, width int) string
}

// PathNamer names a thumbnail by its id and width. It is the program's one
// Namer.
type PathNamer struct {
	Dir string
}

// Name gives the thumbnail's path.
func (p PathNamer) Name(id, width int) string {
	return p.Dir + "/" + strconv.Itoa(id) + "-" + strconv.Itoa(width) + ".png"
}

// Index lists the paths of a picture's thumbnails.
func Index(n Namer, id int, widths []int) []string {
	paths := make([]string, 0, len(widths))
	for _, w := range widths {
		paths = append(paths, n.Name(id, w))
	}
	return paths
}
