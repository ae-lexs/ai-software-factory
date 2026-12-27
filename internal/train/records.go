// Package train is `factory train`: what is merged and not deployed, and the
// windows of a paid environment (factory#24). It knows nothing about any
// cloud: a repo declares its environment in deploys.yaml.
//
// The records it reads are the environment manifest, one file per environment
// at <work root>/../env/<environment>.md, and the deploy events, a CSV file
// that manifest names.
package train

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Why a read is refused.
var (
	// ErrNoTrain: deploys.yaml declares no environment for the repo.
	ErrNoTrain = errors.New("no deploy train")
	// ErrRecords: a record is missing, unreadable or malformed, so an answer
	// made from it couldn't be trusted.
	ErrRecords = errors.New("the deploy records can't be trusted")
)

// Declared is a repo's entry in deploys.yaml.
type Declared struct {
	Repo        string   `yaml:"repo"`
	Environment string   `yaml:"environment"`
	Paths       []string `yaml:"paths"`

	// What a window needs (#267). Each command is a list of words, run in a
	// checkout of the deployed commit with no shell.
	Commands struct {
		Up        []string `yaml:"up"`
		Down      []string `yaml:"down"`
		Expected  []string `yaml:"expected"`
		Live      []string `yaml:"live"`
		Remaining []string `yaml:"remaining"`
	} `yaml:"commands"`
	LimitMinutes int     `yaml:"limit_minutes"`
	UpMinutes    int     `yaml:"up_minutes"`
	DownMinutes  int     `yaml:"down_minutes"`
	CostPerHour  float64 `yaml:"cost_per_hour_usd"`
}

var (
	repoRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
	envRE  = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	pathRE = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)
	shaRE  = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// ReadDeclared reads repo's entry in the deploys.yaml of clone.
func ReadDeclared(clone, repo string) (Declared, error) {
	p := filepath.Join(clone, "deploys.yaml")
	b, err := os.ReadFile(p) //nolint:gosec // G304: the clone's deploys.yaml
	if err != nil {
		return Declared{}, fmt.Errorf("%w: %w", ErrRecords, err)
	}
	var f struct {
		Deploys []Declared `yaml:"deploys"`
	}
	if err = yamlio.Decode(b, &f); err != nil {
		return Declared{}, fmt.Errorf("%w: %s: %w", ErrRecords, p, err)
	}
	var found *Declared
	for i, d := range f.Deploys {
		if !strings.EqualFold(d.Repo, repo) {
			continue
		}
		if found != nil {
			return Declared{}, fmt.Errorf("%w: %s: deploys: %s has two entries", ErrRecords, p, repo)
		}
		found = &f.Deploys[i]
		if !envRE.MatchString(d.Environment) || len(d.Paths) == 0 {
			return Declared{}, fmt.Errorf("%w: %s: deploys: %s needs an environment and its paths", ErrRecords, p, d.Repo)
		}
		for _, q := range d.Paths {
			if !pathRE.MatchString(q) || slices.Contains(strings.Split(q, "/"), "..") {
				return Declared{}, fmt.Errorf("%w: %s: deploys: %s: %q is not a path from the repo's top", ErrRecords, p, d.Repo, q)
			}
		}
	}
	if found == nil {
		return Declared{}, fmt.Errorf("%w: %s declares none for %s", ErrNoTrain, p, repo)
	}
	return *found, nil
}

// Window is the open window of an environment.
type Window struct {
	ID       string  `yaml:"id"`
	Owner    string  `yaml:"owner"`
	Commit   string  `yaml:"commit"`
	Started  string  `yaml:"started"`
	Deadline string  `yaml:"deadline"`
	Riders   []Rider `yaml:"riders"`
	// Settings is a digest of the settings file, which names the project.
	Settings string `yaml:"settings"`
	// Resources is all a teardown of this window may destroy.
	Resources []string `yaml:"resources"`
}

// Rider is one item using the window, and the test data it owns.
type Rider struct {
	Item int    `yaml:"item"`
	Data string `yaml:"data"`
}

// Environment is an environment manifest's frontmatter: the present.
type Environment struct {
	Path        string  `yaml:"-"`
	Type        string  `yaml:"type"`
	Project     string  `yaml:"project"`
	Environment string  `yaml:"environment"`
	Events      string  `yaml:"events"`
	Window      *Window `yaml:"window"`
	NextWindow  *string `yaml:"next_window"`
}

// ReadEnvironment reads repo's manifest for env, beside the work root.
func ReadEnvironment(root, repo, env string) (Environment, error) {
	p := filepath.Join(filepath.Dir(filepath.Clean(root)), "env", env+".md")
	bad := func(format string, a ...any) (Environment, error) {
		return Environment{}, fmt.Errorf("%w: the environment manifest %s: %w", ErrRecords, p, fmt.Errorf(format, a...))
	}
	b, err := os.ReadFile(p) //nolint:gosec // G304: the configured work root's own environment file
	if err != nil {
		return bad("%w", err)
	}
	fm, err := manifest.Frontmatter(p, b)
	if err != nil {
		return bad("%w", err)
	}
	// A key left out is not the same as a null one: null says "none open".
	keys, err := yamlio.Mapping(fm)
	if err != nil {
		return bad("%w", err)
	}
	for _, k := range []string{"window", "next_window"} {
		if !slices.ContainsFunc(keys, func(e yamlio.Entry) bool { return e.Key == k }) {
			return bad("it has no %s key", k)
		}
	}
	e := Environment{Path: p}
	if err := yamlio.Decode(fm, &e); err != nil {
		return bad("%w", err)
	}
	if e.Type != "environment" || !strings.EqualFold(e.Project, repo) || e.Environment != env {
		return bad("it is %q for %q %q, not the environment %s of %s", e.Type, e.Project, e.Environment, env, repo)
	}
	if n := e.NextWindow; n != nil {
		if _, err := time.Parse(time.DateOnly, *n); err != nil {
			return bad("next_window %q is not a date (YYYY-MM-DD), or null", *n)
		}
	}
	if e.Events == "" {
		return bad("it names no events file")
	}
	if !filepath.IsAbs(e.Events) {
		e.Events = filepath.Join(filepath.Dir(p), e.Events)
	}
	if w := e.Window; w != nil && (w.ID == "" || w.Owner == "" || w.Commit == "" || w.Deadline == "" || w.Started == "" || w.Settings == "" || len(w.Resources) == 0) {
		return bad("its window has no id, owner, commit, start, deadline, settings or resources")
	}
	return e, nil
}

// EventsHeader is the first line of a deploy events file.
var EventsHeader = []string{"id", "repo", "environment", "commit", "previous_commit", "started", "finished", "outcome", "items", "window"}

// Event is one deploy attempt.
type Event struct {
	ID, Repo, Environment, Commit, Previous string
	Started, Finished                       time.Time
	Outcome, Items, Window                  string
}

// ReadEvents reads every event of repo's env, in the file's order. One bad row
// refuses the whole file: a row skipped could be the last deploy.
func ReadEvents(path, repo, env string) ([]Event, error) {
	bad := func(format string, a ...any) ([]Event, error) {
		return nil, fmt.Errorf("%w: the deploy events %s: %w", ErrRecords, path, fmt.Errorf(format, a...))
	}
	f, err := os.Open(path) //nolint:gosec // G304: the file the environment manifest names
	if err != nil {
		return bad("%w", err)
	}
	defer func() { _ = f.Close() }()
	r := csv.NewReader(f)
	r.FieldsPerRecord = len(EventsHeader)
	head, err := r.Read()
	if err != nil || !slices.Equal(head, EventsHeader) {
		return bad("its first line is not %s", strings.Join(EventsHeader, ","))
	}
	var out []Event
	for {
		c, err := r.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return bad("%w", err)
		}
		line, _ := r.FieldPos(0)
		e := Event{ID: c[0], Repo: c[1], Environment: c[2], Commit: c[3], Previous: c[4], Outcome: c[7], Items: c[8], Window: c[9]}
		var err1, err2 error
		e.Started, err1 = time.Parse(time.RFC3339, c[5])
		e.Finished, err2 = time.Parse(time.RFC3339, c[6])
		switch {
		case !repoRE.MatchString(e.Repo):
			return bad("line %d: %q is not OWNER/REPO", line, e.Repo)
		case !envRE.MatchString(e.Environment):
			return bad("line %d: %q is not an environment", line, e.Environment)
		case err1 != nil || err2 != nil || e.Finished.Before(e.Started):
			return bad("line %d: started and finished are not two times in order", line)
		case !shaRE.MatchString(e.Commit):
			return bad("line %d: %q is not a full commit id", line, e.Commit)
		case !slices.Contains([]string{"success", "failed", "stopped"}, e.Outcome):
			return bad("line %d: outcome %q", line, e.Outcome)
		}
		if strings.EqualFold(e.Repo, repo) && e.Environment == env {
			out = append(out, e)
		}
	}
}

// LastSuccess is the successful event that finished last.
func LastSuccess(es []Event) (Event, bool) {
	var last Event
	found := false
	for _, e := range es {
		if e.Outcome == "success" && (!found || e.Finished.After(last.Finished)) {
			last, found = e, true
		}
	}
	return last, found
}

// Commit is one commit not deployed.
type Commit struct {
	SHA, Subject string
	Items        []string
}

var refRE = regexp.MustCompile(`\(#([1-9][0-9]*)\)`)

// itemsOf reads a squash commit's subject, "<title> (#item) (#pull request)":
// the last number is the pull request's, so a lone one names no item.
func itemsOf(subject string) []string {
	var ns []string
	for _, m := range refRE.FindAllStringSubmatch(subject, -1) {
		ns = append(ns, "#"+m[1])
	}
	return ns[:max(0, len(ns)-1)]
}

// NotDeployed lists the commits on origin/main, after from, that touch paths,
// newest first. It fetches first; from must be on main, and so must every path:
// one that main doesn't have (a typo, a folder since renamed) would hide commits.
func NotDeployed(ctx context.Context, clone, from string, paths []string) ([]Commit, error) {
	const tip = mainRef
	if _, err := git(ctx, clone, "fetch", "--quiet", "origin", "+refs/heads/main:"+tip); err != nil {
		return nil, fmt.Errorf("%w: can't fetch main in %s: %w", ErrRecords, clone, err)
	}
	if _, err := git(ctx, clone, "merge-base", "--is-ancestor", from, tip); err != nil {
		return nil, fmt.Errorf("%w: the last deployed commit %s is not on main in %s: %w", ErrRecords, from, clone, err)
	}
	args := []string{"log", "--format=%H%x09%s", from + ".." + tip, "--"}
	for _, p := range paths {
		if _, err := git(ctx, clone, "cat-file", "-e", tip+":"+strings.TrimSuffix(p, "/")); err != nil {
			return nil, fmt.Errorf("%w: deploys.yaml names %s, which main doesn't have in %s: %w", ErrRecords, p, clone, err)
		}
		args = append(args, ":(top,literal)"+p)
	}
	out, err := git(ctx, clone, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: can't list the commits after %s: %w", ErrRecords, from, err)
	}
	var cs []Commit
	for l := range strings.Lines(out) {
		sha, subject, _ := strings.Cut(strings.TrimSuffix(l, "\n"), "\t") // a subject can be empty
		cs = append(cs, Commit{sha, subject, itemsOf(subject)})
	}
	return cs, nil
}

// Between lists the commits of to that from doesn't have and that touch paths;
// with no from, all of to's.
func Between(ctx context.Context, clone, from, to string, paths []string) ([]string, error) {
	span := to
	if from != "" {
		span = from + ".." + to
	}
	args := []string{"rev-list", span, "--"}
	for _, p := range paths {
		args = append(args, ":(top,literal)"+p)
	}
	return commits(ctx, clone, args)
}

// MainSince fetches origin's main and lists its commits made since then.
func MainSince(ctx context.Context, clone string, since time.Time) ([]string, error) {
	if _, err := git(ctx, clone, "fetch", "--quiet", "origin", "+refs/heads/main:"+mainRef); err != nil {
		return nil, fmt.Errorf("%w: can't fetch main in %s: %w", ErrRecords, clone, err)
	}
	return commits(ctx, clone, []string{"rev-list", "--first-parent", "--since=" + since.UTC().Format(time.RFC3339), mainRef})
}

func commits(ctx context.Context, clone string, args []string) ([]string, error) {
	out, err := git(ctx, clone, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: can't list commits in %s: %w", ErrRecords, clone, err)
	}
	return strings.Fields(out), nil
}

var numberRE = regexp.MustCompile(`^[1-9][0-9]*$`)

// OwedChecks reads live_check in every item's manifest under root: the items
// that owe one, and those whose manifest is missing or can't be read, each with
// its reason. An item is a folder, or a link, named by a number.
func OwedChecks(root string) (owed, unread []string, err error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: the work root %s: %w", ErrRecords, root, err)
	}
	for _, e := range ents {
		if !numberRE.MatchString(e.Name()) {
			continue
		}
		p := filepath.Join(root, e.Name(), "manifest.md")
		b, err := os.ReadFile(p) //nolint:gosec // G304: a manifest under the configured work root
		v, title := "", ""
		if err == nil {
			v, title, err = liveCheck(p, b)
		}
		switch {
		case err != nil:
			unread = append(unread, fmt.Sprintf("#%s: %v", e.Name(), err))
		case v == "owed":
			owed = append(owed, "#"+e.Name()+"  "+title)
		}
	}
	return owed, unread, nil
}

func liveCheck(path string, b []byte) (v, title string, err error) {
	fm, err := manifest.Frontmatter(path, b)
	if err != nil {
		return "", "", err
	}
	es, err := yamlio.Mapping(fm)
	if err != nil {
		return "", "", err
	}
	for _, e := range es {
		switch e.Key {
		case "title":
			title = e.Value
		case "live_check":
			if v = e.Value; e.Kind != yamlio.Scalar || (v != "owed" && v != "done") {
				return "", "", fmt.Errorf("live_check is neither owed nor done")
			}
		}
	}
	return v, title, nil
}
