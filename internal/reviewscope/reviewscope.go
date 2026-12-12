// Package reviewscope is S4 of #82 (factory#140). Red stub.
package reviewscope

import (
	"errors"
	"io"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// Parts are the names stages.review.scope may list (D5).
var Parts = []string{"spec", "pr-body", "diff", "head", "earlier", "checks"}

var errStub = errors.New("not implemented")

// ReadScope reads stages.review.scope.
func ReadScope(string) ([]string, error) { return nil, errStub }

// Roots are the denied roots (D3).
type Roots struct{ Notes, Scratch, Clone string }

// Overlay is the review overlay.
func Overlay(string, Roots) ([]byte, error) { return nil, errStub }

// Inputs are Build's inputs.
type Inputs struct {
	Manifest            string
	Attempt             int
	Head, RepoDir, Root string
	PRBody              string
	Checks              []string
	DenyFile            string
	Scope               []string
	Roots               Roots
}

// Build makes the review folder.
func Build(Inputs) (string, error) { return "", errStub }

// Opts are Run's.
type Opts struct {
	Clone string
	Env   config.Env
}

// Run is factory review-folder.
func Run([]string, Opts, io.Writer, io.Writer) int { return 1 }
