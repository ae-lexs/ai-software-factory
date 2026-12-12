// Package iteration is S3 of #82 (factory#139): the per-stage exit predicate,
// the "moved" record and N = 2. Red stub: every function is unimplemented.
package iteration

import (
	"errors"
	"io"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// The next step a run takes after an iteration.
const (
	NextDone  = "done"
	NextRetry = "retry"
	NextStop  = "stop"
)

// Kinds, Severities and Statuses are the review findings' fixed lists (D8).
var (
	Kinds      = []string{}
	Severities = []string{}
	Statuses   = []string{}
)

var errStub = errors.New("not implemented")

// Observation is what the checks said about one head.
type Observation struct {
	Pass     bool
	Failing  []string
	Blocking int
	Kinds    []string
}

// Input is one Decide call.
type Input struct {
	Stage, Head     string
	Obs             Observation
	ThisRun, Before []Record
	Budget          int
	Override        func(int) bool
}

// Record is one run (iteration) row.
type Record struct {
	K               int
	Stage, Head     string
	Pass            bool
	Failing         []string
	Blocking        int
	Kinds, Repeated []string
	Moved           bool
	Streak          int
	Next            string
}

func (r Record) String() string { return "" }

// ParseRecord reads a row's text.
func ParseRecord(string) (Record, error) { return Record{}, errStub }

// Decide is the moved rule, N = 2 and the attempt cap.
func Decide(Input) Record { return Record{} }

// Config is factory.yaml's part for this package.
type Config struct {
	Exit        map[string][]string
	RetryBudget int
}

// ReadConfig reads it.
func ReadConfig(string) (Config, error) { return Config{}, errStub }

// Finding is one review finding.
type Finding struct{ ID, Severity, Kind, Status string }

// ReviewFindings reads a review's findings.
func ReviewFindings([]byte, string) ([]Finding, error) { return nil, errStub }

// Blocking counts open critical and important findings.
func Blocking([]Finding) (int, []string) { return 0, nil }

// Checks are the checks' output.
type Checks interface {
	Gate(workDir, sha, repoDir, slug string) (bool, string, error)
	CI(repo, sha string) (bool, []string, error)
	Show(repoDir, sha, path string) ([]byte, bool, error)
	HasCommit(repoDir, sha string) error
}

// Opts are Run's seams.
type Opts struct {
	Clone      string
	Env        config.Env
	ConfigPath string
	Checks     Checks
	Log        func(manifest, stage, text string) error
	Now        func() time.Time
}

// Run is factory iteration.
func Run(args []string, o Opts, stdout, stderr io.Writer) int { return 1 }
