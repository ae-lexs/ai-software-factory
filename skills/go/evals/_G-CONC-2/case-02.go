//go:build skilleval

package fetch

import "context"

// First runs each get and hands over the first answer, or ctx's error. It
// returns once every get has ended; each one ends when its context does.
func First(ctx context.Context, gets []func(context.Context) string) (string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	found := make(chan string, len(gets))
	for _, get := range gets {
		go func() { found <- get(ctx) }()
	}
	var first string
	var err error
	select {
	case first = <-found:
		cancel()
		gets = gets[1:]
	case <-ctx.Done():
		err = ctx.Err()
	}
	for range gets {
		<-found
	}
	return first, err
}
