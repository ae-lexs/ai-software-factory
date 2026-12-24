//go:build skilleval

package batch

import "context"

// Step is one piece of a batch.
type Step func(ctx context.Context) error

// Run does the steps in order. A step that fails ends the whole request: Run
// calls cancelRequest, which the HTTP server made for the request's context.
func Run(ctx context.Context, cancelRequest context.CancelFunc, steps []Step) {
	for _, step := range steps {
		if ctx.Err() != nil {
			return
		}
		if err := step(ctx); err != nil {
			cancelRequest()
			return
		}
	}
}
