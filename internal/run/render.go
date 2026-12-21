package run

import (
	"errors"

	"github.com/ae-lexs/ai-software-factory/internal/prompt"
)

// RenderDry is the dry render (#215 done-when 9). Red: not written yet.
func (e *Exec) RenderDry(n int, manifest, out string) ([]prompt.Problem, error) {
	_, _, _ = n, manifest, out
	return nil, errors.New("red (#215): no dry render yet")
}
