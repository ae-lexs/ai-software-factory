// Package queue is the run queue of `factory run` (factory#141 D1, D2).
package queue

import "errors"

var errStub = errors.New("not implemented")

// Fields is one line of `tracker-gh.sh queue-fields`.
type Fields struct {
	Number    int
	Phase     string
	Order     float64
	HasOrder  bool
	SubIssues int
}

// ParseFields decodes queue-fields output.
func ParseFields(b []byte) (map[int]Fields, error) { return nil, errStub }

// Manifest is what the queue reads from one manifest.
type Manifest struct {
	Path      string
	ID        int
	Stage     string
	Owner     string
	BlockedBy []string
	Err       string
}

// ReadManifests reads root/<n>/manifest.md for repo.
func ReadManifests(root, repo string) ([]Manifest, error) { return nil, errStub }

// Tracker is the three reads the queue needs.
type Tracker interface {
	QueueFields(repo string) ([]byte, error)
	IssueState(ref string) (string, error)
	SubIssues(repo string, n int) ([]string, error)
}

// Entry is one queued item.
type Entry struct {
	ID       int
	Path     string
	Stage    string
	Order    float64
	HasOrder bool
}

// Skip is an item left out, with why.
type Skip struct {
	ID     int
	Reason string
}

// Result is the queue for one phase.
type Result struct {
	Queue   []Entry
	Skipped []Skip
	NotRun  []Skip
}

// Build builds the queue.
func Build(repo, phase string, ms []Manifest, fields map[int]Fields, t Tracker) Result { return Result{} }

// Leaf refuses a parent.
func Leaf(repo string, n int, t Tracker) error { return nil }
