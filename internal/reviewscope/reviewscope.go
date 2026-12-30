// Package reviewscope is S4 of #82 (factory#140): the reviewer child's read
// scope, made structural. Per review attempt the coordinator builds a review
// folder holding only the handed set (D2) and a settings overlay that denies
// Read and Edit on the notes repo, the coordinator scratch and the factory
// clone, and allows Edit and Write only in the folder's out/ (D3). The OS
// sandbox for the reviewer's Bash (D1, #51) comes from `run-attempt --sandbox
// reviewer`, which adds its block to this overlay. No path is stored in the
// repo: every root comes from the local config file.
package reviewscope

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/prbody"
	"github.com/ae-lexs/ai-software-factory/internal/sandbox"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Help is `factory review-folder --help`.
const Help = `factory review-folder: build one review attempt's handed set and its overlay (factory#140, #82 D7).
  factory review-folder MANIFEST --attempt N --head SHA --repo-dir DIR --root DIR
                        [--pr-body FILE] [--check FILE]...
It makes ROOT/review-<id>-<N>/ (refused if it, or its .partial staging
folder, exists) with the parts stages.review.scope in factory.yaml names:
  spec      spec.md, from the manifest's folder
  pr-body   pr-body.md, a copy of --pr-body (the coordinator fetched it);
            refused when a claim in it has no evidence link and no stated
            reason (scripts/pr-body-check.sh --help, factory#294)
  diff      diff.patch, git diff origin/main...SHA in DIR
  head      head/, the tree at SHA (git ls-tree and cat-file): regular files
            and their folders only, byte for byte; no .git, no symlink, no
            submodule, and the tree's own .gitattributes doesn't apply
  earlier   earlier/, the item's earlier reviews (review.md, review-N.md,
            review-N.log in the manifest's folder)
  checks    checks/, gate-<SHA>.log from the manifest's folder and each --check
and always deny.txt (a copy of PUBLIC_ARTIFACT_DENY_FILE: pass it to
run-attempt as --deny-file), an empty out/, and overlay.json:
  permissions.allow  Read, Grep, Glob, Bash, and Edit and Write in out/ only
  permissions.deny   Read and Edit on the notes repo (FACTORY_NOTES_REPO), the
                     coordinator scratch (FACTORY_SCRATCH_ROOT) and the factory
                     clone, as // absolute paths, each as given and resolved
  defaultMode        dontAsk
Launch the reviewer with run-attempt --overlay <folder>/overlay.json
--workdir <folder>/out --sandbox reviewer --deny-file <folder>/deny.txt.
The roots and the deny file come from the local config file only, never the
caller's environment. ROOT must not be, hold or sit in a denied root.
Prints the folder's path. Exit 0; 2 usage; 3 refused (config, scope, an input
that can't be read, a commit that isn't there, an existing folder): a refusal
before staging writes nothing; one after leaves only <folder>.partial, named.
`

// Parts are the names stages.review.scope may list (D5), in build order.
var Parts = []string{"spec", "pr-body", "diff", "head", "earlier", "checks"}

// ReadScope reads stages.review.scope from the factory.yaml at path. A
// missing, empty or non-list value, a name outside Parts, and a name twice
// are errors naming the key (exit 3).
func ReadScope(path string) ([]string, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the clone's factory.yaml
	if err != nil {
		return nil, fmt.Errorf("can't read %s: %w", path, err)
	}
	var f struct {
		Stages map[string]map[string]any `yaml:"stages"`
	}
	if err = yamlio.Decode(b, &f); err != nil {
		return nil, fmt.Errorf("%s: stages.review.scope can't be read: %w", path, err)
	}
	v, ok := f.Stages["review"]["scope"]
	if !ok || v == nil {
		return nil, fmt.Errorf("%s: stages.review.scope is not set", path)
	}
	items, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s: stages.review.scope is not a list of part names", path)
	}
	var names []string
	for _, it := range items {
		s, ok := it.(string)
		if !ok {
			return nil, fmt.Errorf("%s: stages.review.scope holds %v, not a part name", path, it)
		}
		names = append(names, s)
	}
	if err = checkScope(names); err != nil {
		return nil, fmt.Errorf("%s: stages.review.scope %w", path, err)
	}
	return names, nil
}

func checkScope(names []string) error {
	if len(names) == 0 {
		return errors.New("is empty")
	}
	seen := map[string]bool{}
	for _, n := range names {
		if !slices.Contains(Parts, n) {
			return fmt.Errorf("names %q, not one of %s", n, strings.Join(Parts, ", "))
		}
		if seen[n] {
			return fmt.Errorf("names %s twice", n)
		}
		seen[n] = true
	}
	return nil
}

// Roots are the denied roots (D3), as the local config gives them.
type Roots struct{ Notes, Scratch, Clone string }

type root struct{ name, path, real string }

// realOf resolves p's symlinks; a path that doesn't exist yet resolves
// through its parent.
func realOf(p string) (string, error) {
	r, err := filepath.EvalSymlinks(p)
	if err == nil {
		return r, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	parent, err := filepath.EvalSymlinks(filepath.Dir(p))
	if err != nil {
		return "", err
	}
	return filepath.Join(parent, filepath.Base(p)), nil
}

// resolveRoots checks each root is an absolute path to an existing folder and
// returns them with their real paths.
func resolveRoots(r Roots) ([]*root, error) {
	rs := []*root{
		{name: "the notes repo (FACTORY_NOTES_REPO)", path: r.Notes},
		{name: "the coordinator scratch (FACTORY_SCRATCH_ROOT)", path: r.Scratch},
		{name: "the factory clone", path: r.Clone},
	}
	for _, x := range rs {
		if x.path == "" {
			return nil, fmt.Errorf("%s is not set", x.name)
		}
		if !filepath.IsAbs(x.path) {
			return nil, fmt.Errorf("%s %s is not an absolute path", x.name, x.path)
		}
		fi, err := os.Stat(x.path)
		if err != nil || !fi.IsDir() {
			return nil, fmt.Errorf("%s %s is not a folder", x.name, x.path)
		}
		if x.real, err = filepath.EvalSymlinks(x.path); err != nil {
			return nil, fmt.Errorf("%s %s can't be resolved: %w", x.name, x.path, err)
		}
	}
	return rs, nil
}

// Overlay is the review overlay for folder (D3). The folder must be absolute
// and must not be, hold or sit in a denied root.
func Overlay(folder string, r Roots) ([]byte, error) {
	if !filepath.IsAbs(folder) {
		return nil, fmt.Errorf("the review folder %s is not an absolute path", folder)
	}
	rf, err := realOf(folder)
	if err != nil {
		return nil, fmt.Errorf("the review folder %s can't be resolved: %w", folder, err)
	}
	rs, err := resolveRoots(r)
	if err != nil {
		return nil, err
	}
	var deny []string
	for _, x := range rs {
		if sandbox.Overlap(rf, x.real) {
			return nil, fmt.Errorf("the review folder %s overlaps %s %s", folder, x.name, x.path)
		}
		for _, p := range []string{x.real, filepath.Clean(x.path)} {
			for _, tool := range []string{"Read", "Edit"} {
				rule := tool + "(/" + p + "/**)"
				if !slices.Contains(deny, rule) {
					deny = append(deny, rule)
				}
			}
		}
	}
	out := rf + "/out/**"
	o := map[string]any{"permissions": map[string]any{
		"allow":       []string{"Read", "Grep", "Glob", "Bash", "Edit(/" + out + ")", "Write(/" + out + ")"},
		"deny":        deny,
		"defaultMode": "dontAsk",
	}}
	return json.MarshalIndent(o, "", "  ")
}

// Inputs are one review attempt's inputs.
type Inputs struct {
	Manifest            string   // the item's manifest; its folder holds spec.md, earlier reviews, the gate log
	Attempt             int      // the review attempt, from 1
	Head, RepoDir, Root string   // the head SHA, the target repo's clone, where review folders go
	PRBody              string   // the PR body the coordinator fetched (needed when pr-body is in scope)
	Checks              []string // check results the coordinator ran (CI summary, link checks)
	DenyFile            string   // PUBLIC_ARTIFACT_DENY_FILE from the config file
	Scope               []string // stages.review.scope
	Roots               Roots
}

var (
	shaRE     = regexp.MustCompile(`^[0-9a-f]{40}$`)
	earlierRE = regexp.MustCompile(`^review(-[1-9][0-9]*)?\.(md|log)$`)
)

func regular(what, p string) error {
	fi, err := os.Stat(p)
	if err != nil {
		return fmt.Errorf("%s %s can't be read: %w", what, p, err)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s %s is not a regular file", what, p)
	}
	return nil
}

func git(dir string, args ...string) ([]byte, error) {
	var errb bytes.Buffer
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...) //nolint:gosec,noctx // G204: git, arguments as words
	cmd.Stderr = &errb
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(errb.String()))
	}
	return out, nil
}

// plan is what Build checked and will copy.
type plan struct {
	folder, spec    string
	overlay         []byte
	checks, earlier []string
}

// check validates every input before anything is written.
func check(in Inputs) (plan, error) {
	var p plan
	if in.Attempt < 1 {
		return p, fmt.Errorf("the attempt is %d; attempts count from 1", in.Attempt)
	}
	if !shaRE.MatchString(in.Head) {
		return p, fmt.Errorf("the head %q is not 40 lower-case hex digits", in.Head)
	}
	if err := checkScope(in.Scope); err != nil {
		return p, fmt.Errorf("the scope %w", err)
	}
	has := func(s string) bool { return slices.Contains(in.Scope, s) }
	mb, err := os.ReadFile(in.Manifest)
	if err != nil {
		return p, fmt.Errorf("can't read the manifest: %w", err)
	}
	fm, err := manifest.Frontmatter(in.Manifest, mb)
	if err != nil {
		return p, err
	}
	var m struct {
		ID any `yaml:"id"`
	}
	if err = yamlio.Decode(fm, &m); err != nil {
		return p, fmt.Errorf("the manifest's frontmatter can't be read: %w", err)
	}
	id, ok := m.ID.(int)
	if !ok || id <= 0 {
		return p, fmt.Errorf("the manifest's id is %v, not a positive issue number", m.ID)
	}
	work := filepath.Dir(in.Manifest)
	if !filepath.IsAbs(in.Root) {
		return p, fmt.Errorf("--root %s is not an absolute path", in.Root)
	}
	if fi, serr := os.Stat(in.Root); serr != nil || !fi.IsDir() {
		return p, fmt.Errorf("--root %s is not a folder", in.Root)
	}
	rootReal, err := filepath.EvalSymlinks(in.Root)
	if err != nil {
		return p, err
	}
	p.folder = filepath.Join(rootReal, fmt.Sprintf("review-%d-%d", id, in.Attempt))
	if p.overlay, err = Overlay(p.folder, in.Roots); err != nil {
		return p, err
	}
	// ROOT itself must not be, hold or sit in a denied root (review 1 F4).
	rs, err := resolveRoots(in.Roots)
	if err != nil {
		return p, err
	}
	for _, x := range rs {
		if sandbox.Overlap(rootReal, x.real) {
			return p, fmt.Errorf("--root %s overlaps %s %s", in.Root, x.name, x.path)
		}
	}
	for _, f := range []string{p.folder, p.folder + ".partial"} {
		if _, serr := os.Lstat(f); serr == nil {
			return p, fmt.Errorf("%s exists already; each attempt gets a new folder", f)
		}
	}
	if err = regular("PUBLIC_ARTIFACT_DENY_FILE", in.DenyFile); err != nil {
		return p, err
	}
	if _, err = git(in.RepoDir, "cat-file", "-e", in.Head+"^{commit}"); err != nil {
		return p, fmt.Errorf("the head %s is not a commit in %s: %w", in.Head, in.RepoDir, err)
	}
	p.spec = filepath.Join(work, "spec.md")
	if has("spec") {
		if err = regular("spec.md", p.spec); err != nil {
			return p, err
		}
	}
	if has("pr-body") {
		if in.PRBody == "" {
			return p, errors.New("the scope names pr-body, but no --pr-body was given")
		}
		if err = regular("--pr-body", in.PRBody); err != nil {
			return p, err
		}
		if err = claims(in.PRBody); err != nil {
			return p, err
		}
	}
	if has("diff") {
		if _, err = git(in.RepoDir, "rev-parse", "--verify", "--quiet", "origin/main^{commit}"); err != nil {
			return p, fmt.Errorf("origin/main can't be read in %s: %w", in.RepoDir, err)
		}
	}
	if has("checks") {
		names := map[string]bool{}
		gate := filepath.Join(work, "gate-"+in.Head+".log")
		if fi, serr := os.Lstat(gate); serr == nil {
			// Checked here, before staging, and never followed (review 1 F5).
			if !fi.Mode().IsRegular() {
				return p, fmt.Errorf("the gate log %s is not a regular file", gate)
			}
			p.checks = append(p.checks, gate)
			names[filepath.Base(gate)] = true
		} else if !errors.Is(serr, os.ErrNotExist) {
			return p, fmt.Errorf("the gate log %s can't be read: %w", gate, serr)
		}
		for _, c := range in.Checks {
			if err = regular("--check", c); err != nil {
				return p, err
			}
			if names[filepath.Base(c)] {
				return p, fmt.Errorf("--check %s: checks/ already holds a file named %s", c, filepath.Base(c))
			}
			names[filepath.Base(c)] = true
			p.checks = append(p.checks, c)
		}
	} else if len(in.Checks) > 0 {
		return p, errors.New("--check given, but the scope doesn't name checks")
	}
	if has("earlier") {
		ents, rerr := os.ReadDir(work)
		if rerr != nil {
			return p, fmt.Errorf("the work folder %s can't be read: %w", work, rerr)
		}
		for _, e := range ents {
			if e.Type().IsRegular() && earlierRE.MatchString(e.Name()) {
				p.earlier = append(p.earlier, filepath.Join(work, e.Name()))
			}
		}
	}
	return p, nil
}

func cp(src, dst string) error {
	b, err := os.ReadFile(src) //nolint:gosec // G304: an input Build checked
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o600) //nolint:gosec // G703: dst is inside the staging folder Build made
}

// Build makes Root/review-<id>-<attempt>/ and returns its real path. Every
// input is checked before anything is written; the folder is staged as
// <folder>.partial and renamed into place only when complete.
func Build(in Inputs) (string, error) {
	p, err := check(in)
	if err != nil {
		return "", err
	}
	stage := p.folder + ".partial"
	if err = os.Mkdir(stage, 0o750); err != nil {
		return "", err
	}
	if err = fill(in, p, stage); err != nil {
		return "", fmt.Errorf("%w (the partial folder %s is left for inspection)", err, stage)
	}
	if err = os.Rename(stage, p.folder); err != nil {
		return "", fmt.Errorf("%w (the partial folder %s is left for inspection)", err, stage)
	}
	return p.folder, nil
}

func fill(in Inputs, p plan, stage string) error {
	has := func(s string) bool { return slices.Contains(in.Scope, s) }
	if has("spec") {
		if err := cp(p.spec, filepath.Join(stage, "spec.md")); err != nil {
			return err
		}
	}
	if has("pr-body") {
		if err := cp(in.PRBody, filepath.Join(stage, "pr-body.md")); err != nil {
			return err
		}
	}
	if has("diff") {
		d, err := git(in.RepoDir, "diff", "origin/main..."+in.Head)
		if err != nil {
			return err
		}
		if err = os.WriteFile(filepath.Join(stage, "diff.patch"), d, 0o600); err != nil {
			return err
		}
	}
	if has("head") {
		if err := exportTree(in.RepoDir, in.Head, filepath.Join(stage, "head")); err != nil {
			return err
		}
	}
	for _, part := range []struct {
		name  string
		files []string
	}{{"earlier", p.earlier}, {"checks", p.checks}} {
		if !has(part.name) {
			continue
		}
		if err := os.Mkdir(filepath.Join(stage, part.name), 0o750); err != nil {
			return err
		}
		for _, f := range part.files {
			if err := cp(f, filepath.Join(stage, part.name, filepath.Base(f))); err != nil {
				return err
			}
		}
	}
	if err := cp(in.DenyFile, filepath.Join(stage, "deny.txt")); err != nil {
		return err
	}
	if err := os.Mkdir(filepath.Join(stage, "out"), 0o750); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stage, "overlay.json"), append(p.overlay, '\n'), 0o600)
}

// exportTree writes the tree at sha into dst from `git ls-tree` and `git
// cat-file --batch`: regular files (modes 100644 and 100755) and their
// folders only. A symlink or a submodule is skipped, a path that would leave
// dst is an error, and no attribute applies: `git archive` would apply the
// tree's own .gitattributes (export-ignore drops a file, export-subst
// rewrites one), so the PR under review would shape its own head/ (review 1
// F1).
func exportTree(repo, sha, dst string) error {
	list, err := git(repo, "ls-tree", "-r", "-z", "--full-tree", sha)
	if err != nil {
		return err
	}
	type blob struct{ id, path string }
	var blobs []blob
	for _, rec := range strings.Split(string(list), "\x00") {
		if rec == "" {
			continue
		}
		meta, path, ok := strings.Cut(rec, "\t")
		f := strings.Fields(meta)
		if !ok || len(f) != 3 {
			return fmt.Errorf("git ls-tree record %q can't be read", rec)
		}
		if f[1] != "blob" || (f[0] != "100644" && f[0] != "100755") {
			continue
		}
		name := filepath.Clean(path)
		if filepath.IsAbs(name) || name == "." || name == ".." || strings.HasPrefix(name, "../") {
			return fmt.Errorf("git ls-tree path %q leaves the tree", path)
		}
		blobs = append(blobs, blob{f[2], name})
	}
	if err = os.Mkdir(dst, 0o750); err != nil {
		return err
	}
	var in bytes.Buffer
	for _, b := range blobs {
		in.WriteString(b.id + "\n")
	}
	var errb bytes.Buffer
	cmd := exec.Command("git", "-C", repo, "cat-file", "--batch") //nolint:gosec,noctx // G204: git, fixed arguments
	cmd.Stdin, cmd.Stderr = &in, &errb
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("git cat-file --batch: %w: %s", err, strings.TrimSpace(errb.String()))
	}
	r := bufio.NewReader(bytes.NewReader(out))
	for _, b := range blobs {
		hdr, rerr := r.ReadString('\n')
		if rerr != nil {
			return fmt.Errorf("git cat-file --batch ended early at %s", b.path)
		}
		h := strings.Fields(hdr)
		if len(h) != 3 || h[0] != b.id || h[1] != "blob" {
			return fmt.Errorf("git cat-file --batch answered %q for %s", strings.TrimSpace(hdr), b.path)
		}
		size, perr := strconv.ParseInt(h[2], 10, 64)
		if perr != nil || size < 0 {
			return fmt.Errorf("git cat-file --batch size %q for %s", h[2], b.path)
		}
		if err = writeEntry(filepath.Join(dst, b.path), r, size); err != nil {
			return err
		}
		if _, err = r.Discard(1); err != nil { // the newline after each object
			return err
		}
	}
	return nil
}

func writeEntry(p string, r io.Reader, size int64) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: inside dst, checked by the caller
	if err != nil {
		return err
	}
	n, cerr := io.CopyN(f, r, size)
	if cerr == nil && n != size {
		cerr = io.ErrUnexpectedEOF
	}
	return errors.Join(cerr, f.Close())
}

// Opts are Run's.
type Opts struct {
	Clone string
	Env   config.Env
}

// fileOnly are the config keys read from the config file alone, as in
// run-attempt: a caller's environment never moves a denied root.
var fileOnly = map[string]bool{"PUBLIC_ARTIFACT_DENY_FILE": true, "FACTORY_NOTES_REPO": true, "FACTORY_SCRATCH_ROOT": true}

type withoutKeys struct {
	config.Env
	keys map[string]bool
}

func (w withoutKeys) Getenv(k string) string {
	if w.keys[k] {
		return ""
	}
	return w.Env.Getenv(k)
}

var valued = map[string]bool{"--attempt": true, "--head": true, "--repo-dir": true, "--root": true, "--pr-body": true, "--check": true}

func parse(args []string) (Inputs, error) {
	var in Inputs
	vals := map[string]string{}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			pos = append(pos, a)
			continue
		}
		if !valued[a] {
			return in, fmt.Errorf("unknown flag %s", a)
		}
		if i+1 >= len(args) || args[i+1] == "" {
			return in, fmt.Errorf("%s needs a value", a)
		}
		i++
		if a == "--check" {
			in.Checks = append(in.Checks, args[i])
			continue
		}
		if _, dup := vals[a]; dup {
			return in, fmt.Errorf("%s given twice", a)
		}
		vals[a] = args[i]
	}
	if len(pos) != 1 {
		return in, errors.New("one MANIFEST is required")
	}
	for _, k := range []string{"--attempt", "--head", "--repo-dir", "--root"} {
		if vals[k] == "" {
			return in, fmt.Errorf("%s is required", k)
		}
	}
	n, err := strconv.Atoi(vals["--attempt"])
	if err != nil {
		return in, fmt.Errorf("--attempt %q is not a number", vals["--attempt"])
	}
	in.Manifest, in.Attempt = pos[0], n
	in.Head, in.RepoDir, in.Root, in.PRBody = vals["--head"], vals["--repo-dir"], vals["--root"], vals["--pr-body"]
	return in, nil
}

// claims refuses a pull request body with a claim that has no evidence link and
// no stated reason (#294): a reviewer isn't started on it.
func claims(path string) error {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the body the coordinator fetched
	if err != nil {
		return err
	}
	if !utf8.Valid(b) {
		return errors.New("the pull request body isn't UTF-8")
	}
	ps := prbody.Check(string(b)).Problems
	if len(ps) == 0 {
		return nil
	}
	why := make([]string, len(ps))
	for i, p := range ps {
		// The lines, not their words: this ends in the item's park comment.
		why[i] = p.Where()
	}
	return fmt.Errorf("the pull request body has %d problem(s) (#294; scripts/pr-body-check.sh quotes each line): %s", len(ps), strings.Join(why, "; "))
}

// Run is `factory review-folder`.
func Run(args []string, o Opts, stdout, stderr io.Writer) int {
	in, err := parse(args)
	if err != nil {
		fmt.Fprintf(stderr, "review-folder: %v (factory review-folder --help)\n", err)
		return config.Usage
	}
	refuse := func(err error) int {
		fmt.Fprintf(stderr, "review-folder: REFUSED %v\n", err)
		return config.Refused
	}
	cfg, err := config.Load(config.Path(o.Env), withoutKeys{o.Env, fileOnly})
	if err != nil {
		return refuse(fmt.Errorf("the local config: %w", err))
	}
	for _, k := range []string{"PUBLIC_ARTIFACT_DENY_FILE", "FACTORY_NOTES_REPO", "FACTORY_SCRATCH_ROOT"} {
		if cfg.Values[k] == "" {
			return refuse(fmt.Errorf("%s is not set in the local config %s (the environment's value is not used)", k, cfg.Path))
		}
	}
	in.DenyFile = cfg.Values["PUBLIC_ARTIFACT_DENY_FILE"]
	in.Roots = Roots{Notes: cfg.Values["FACTORY_NOTES_REPO"], Scratch: cfg.Values["FACTORY_SCRATCH_ROOT"], Clone: o.Clone}
	if in.Scope, err = ReadScope(filepath.Join(o.Clone, "factory.yaml")); err != nil {
		return refuse(err)
	}
	dir, err := Build(in)
	if err != nil {
		return refuse(err)
	}
	fmt.Fprintln(stdout, dir)
	return config.OK
}
