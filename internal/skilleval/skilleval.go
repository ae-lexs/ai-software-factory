// Package skilleval runs and checks skill evals (factory#84). Red stubs.
package skilleval

import (
	"context"
	"errors"
	"io"
	"time"
)

// Opts are what Run needs: the agent command, and whether to leave the skill
// out of the prompt.
type Opts struct {
	Agent   []string
	Without bool
	Limit   time.Duration
	Now     func() time.Time
}

// CaseResult is one input file's verdict.
type CaseResult struct {
	Name          string
	Expected, Got []string
	NoVerdict     string
	Pass          bool
}

// Result is one run.
type Result struct {
	Cases      []CaseResult
	Recall     float64
	FalseFlags int
	Pass       bool
}

var errStub = errors.New("skilleval: not built")

// Run is a stub.
func Run(_ context.Context, _ string, _ Opts, _ io.Writer) (Result, error) {
	return Result{}, errStub
}

// Check is a stub.
func Check(_ string) error { return errStub }

// Fingerprint is a stub.
func Fingerprint(_ string) (string, error) { return "", errStub }
