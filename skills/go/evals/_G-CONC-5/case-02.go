//go:build skilleval

package feed

// Take reads up to limit items from items, then closes it, which tells the
// producer on the other end to stop.
func Take(items chan string, limit int) []string {
	var got []string
	for it := range items {
		got = append(got, it)
		if len(got) == limit {
			close(items)
			break
		}
	}
	return got
}
