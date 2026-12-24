// Package skilleval runs a skill's evals and checks that each skill's
// recorded result is current and passes (factory#84).
//
// A skill's evals are plain files under skills/<name>/evals/ (no YAML,
// ADR-001 D4), the format #150 shares:
//
//	task.txt         what the agent is asked of each input file
//	bar.txt          "recall <0..1>" and "false-flags <n>", one a line
//	<case>/          one folder a case: its input files, case-<nn>.<ext>, and
//	                 expect.txt, the labels, which never go in the prompt
//	result.txt       written by Run, never by hand
//	NONE             in place of all of it: one line, the issue that will add
//	                 the skill's evals or the reason it has none
//
// Run needs a model, so it runs on a maintainer's machine or in a coordinator
// run, never in CI. Check needs none: it fails a skill whose SKILL.md or cases
// changed since its result was recorded, or whose result misses its bar, so a
// changed skill fails CI until its eval runs again and passes.
package skilleval

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Help is factory skill-eval --help.
const Help = `factory skill-eval: run a skill's evals, and check every skill's result (factory#84).

  factory skill-eval check [--root DIR]
  factory skill-eval run SKILL_DIR [--without-skill] [--limit SECONDS] -- AGENT...

check reads every folder of DIR (default: skills) that holds a SKILL.md. Each
needs evals/NONE (one line: the issue that will add its evals, or the reason it
has none, and nothing else in evals/), or evals/ in the format below with a
result.txt whose fingerprint is the skill's current one and whose verdict
passes its bar. So a skill whose SKILL.md or cases changed since its eval ran
fails, until run records a passing result again. A skill with evals/NONE has
no eval, so a change to it doesn't fail: check names those skills. It needs no
model: the repo's Go tests run it over skills/ (internal/skilleval), in the go
check.

run puts each input file of each case to AGENT, a command run with no shell in
an empty folder, the prompt on stdin: SKILL.md (left out with --without-skill),
evals/task.txt, the file's name and its text, and the answer format. The
answer is judged only by its lines "FINDING: <ID>", one ID a line and nothing
else on it, or the one line "FINDING: none": the IDs must be exactly the ones
the case's expect.txt gives for the file. An answer with no such line, or with
any other line that holds the word FINDING (in any case or markup), and an
AGENT that fails, prints nothing or runs past --limit (default 300 s a file),
give that file no verdict, which fails the run. Recall is the share of
expected IDs reported; a false flag is a reported ID that wasn't expected. The
run passes when every file has a verdict and both meet evals/bar.txt. It
prints one line a file and writes evals/result.txt; with --without-skill it
only prints (the comparison #150 measures).

The format of SKILL_DIR/evals/:
  task.txt     what the agent is asked of each input file, the same for all
  bar.txt      two lines: "recall <0..1>" and "false-flags <n>"
  <case>/      a folder a case: expect.txt and one or more input files.
               expect.txt has one line an input file, "<file>: <ID> [<ID>...]"
               or "<file>: none", and no other line. Only expect.txt says what
               a file is expected to give; it and the folder's name never go
               in the prompt. An input file is named case-<nn>.<ext>
               (case-01.go), any other name is refused, as the name does go in
               the prompt. Not checked, so for the author and the review:
               number the files in shuffled order, so that a number says
               nothing about the answer, and leave no comment or name in a
               file that hints at it
  result.txt   written by run; the fingerprint is SHA-256 over SKILL.md and
               every file under evals/ but result.txt

Exit 0: check, every skill passes; run, the run passes. Exit 1: a skill fails
the check (each one named), or the run fails. Exit 2: usage, or SKILL_DIR's
evals can't be read.
`

// Opts are what Run needs: the agent command, whether to leave the skill out
// of the prompt, the limit per input file, and the clock.
type Opts struct {
	Agent   []string
	Wall    Wall
	Without bool
	Limit   time.Duration
	Now     func() time.Time
}

// Wall and ErrWall are stubs for the red run (#242).
type Wall func(hide []string) (prefix []string, err error)

var ErrWall = errors.New("the child isn't walled off from the labels")

// CaseResult is one input file's verdict.
type CaseResult struct {
	Name          string // <case>/<file>
	Expected, Got []string
	NoVerdict     string // why there is none; empty when there is one
	Pass          bool
}

// Result is one run.
type Result struct {
	Cases      []CaseResult
	Recall     float64
	FalseFlags int
	Pass       bool
}

type input struct {
	name, path string
	want       []string
}

type bar struct {
	recall     float64
	falseFlags int
}

type evals struct {
	task   string
	bar    bar
	inputs []input
}

const resultFile = "result.txt"

var idRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// inputRE is an input file's name. The name goes into the prompt, so it can't
// say whether the file is a good or a bad example.
var inputRE = regexp.MustCompile(`^case-[0-9]{2,}\.[A-Za-z0-9]+$`)

// Fingerprint is SHA-256 over the skill's SKILL.md and every file under
// evals/ but result.txt, in path order, each after its path and its length.
// A link or any other file that isn't regular is an error.
func Fingerprint(dir string) (string, error) {
	files := []string{"SKILL.md"}
	err := filepath.WalkDir(filepath.Join(dir, "evals"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s isn't a regular file", p)
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		if rel = filepath.ToSlash(rel); rel != "evals/"+resultFile {
			files = append(files, rel)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	slices.Sort(files)
	h := sha256.New()
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f))) //nolint:gosec // G304: a file of the skill being checked
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", f, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// load reads a skill's evals/, every problem named.
func load(dir string) (evals, []string) {
	var e evals
	var bad []string
	ev := filepath.Join(dir, "evals")
	task, err := os.ReadFile(filepath.Join(ev, "task.txt")) //nolint:gosec // G304: the skill's own file
	switch {
	case err != nil:
		bad = append(bad, "evals/task.txt: "+short(err))
	case strings.TrimSpace(string(task)) == "":
		bad = append(bad, "evals/task.txt is empty")
	}
	e.task = strings.TrimSpace(string(task))
	b, err := readBar(filepath.Join(ev, "bar.txt"))
	if err != nil {
		bad = append(bad, "evals/bar.txt: "+err.Error())
	}
	e.bar = b
	ents, err := os.ReadDir(ev)
	if err != nil {
		return e, append(bad, "evals/: "+short(err))
	}
	for _, d := range ents {
		switch {
		case d.IsDir():
			in, errs := readCase(ev, d.Name())
			e.inputs = append(e.inputs, in...)
			bad = append(bad, errs...)
		case !slices.Contains([]string{"task.txt", "bar.txt", resultFile}, d.Name()):
			bad = append(bad, "evals/"+d.Name()+": not a file of the format (task.txt, bar.txt, result.txt or a case folder)")
		}
	}
	if len(e.inputs) == 0 && len(bad) == 0 {
		bad = append(bad, "evals/ has no case")
	}
	return e, bad
}

func readBar(p string) (bar, error) {
	raw, err := os.ReadFile(p) //nolint:gosec // G304: the skill's own file
	if err != nil {
		return bar{}, errors.New(short(err))
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(lines) != 2 {
		return bar{}, errors.New(`want two lines, "recall <0..1>" and "false-flags <n>"`)
	}
	var b bar
	r, ok := strings.CutPrefix(lines[0], "recall ")
	v, err := strconv.ParseFloat(r, 64)
	if !ok || err != nil || v < 0 || v > 1 {
		return bar{}, fmt.Errorf("line 1 %q isn't \"recall <0..1>\"", lines[0])
	}
	b.recall = v
	f, ok := strings.CutPrefix(lines[1], "false-flags ")
	n, err := strconv.Atoi(f)
	if !ok || err != nil || n < 0 {
		return bar{}, fmt.Errorf("line 2 %q isn't \"false-flags <n>\"", lines[1])
	}
	b.falseFlags = n
	return b, nil
}

// readCase reads one case folder: every input file has a neutral name and
// exactly one line of expect.txt, and every line names an input file.
func readCase(ev, c string) ([]input, []string) {
	dir := filepath.Join(ev, c)
	where := "evals/" + c + "/expect.txt"
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, []string{"evals/" + c + "/: " + short(err)}
	}
	var files []string
	for _, d := range ents {
		switch {
		case d.Name() == "expect.txt":
		case !d.Type().IsRegular():
			return nil, []string{"evals/" + c + "/" + d.Name() + ": not a regular file"}
		case !inputRE.MatchString(d.Name()):
			return nil, []string{"evals/" + c + "/" + d.Name() + ": an input file is named case-<nn>.<ext>, as the model sees the name"}
		default:
			files = append(files, d.Name())
		}
	}
	raw, err := os.ReadFile(filepath.Join(dir, "expect.txt")) //nolint:gosec // G304: the skill's own file
	if err != nil {
		return nil, []string{where + ": " + short(err)}
	}
	if len(files) == 0 {
		return nil, []string{"evals/" + c + "/ has no input file"}
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	want := map[string][]string{}
	var bad []string
	for i, l := range lines {
		f, rest, ok := strings.Cut(l, ": ")
		if !ok {
			bad = append(bad, fmt.Sprintf("%s: line %d %q isn't \"<file>: <ID>...\" or \"<file>: none\"", where, i+1, l))
			continue
		}
		ids, err := parseIDs(rest)
		switch {
		case err != nil:
			bad = append(bad, fmt.Sprintf("%s: line %d: %v", where, i+1, err))
		case !slices.Contains(files, f):
			bad = append(bad, fmt.Sprintf("%s: line %d names %s, which isn't in the folder", where, i+1, f))
		case want[f] != nil:
			bad = append(bad, fmt.Sprintf("%s: %s has two lines", where, f))
		default:
			want[f] = ids
		}
	}
	var in []input
	for _, f := range files {
		ids, ok := want[f]
		if !ok {
			bad = append(bad, fmt.Sprintf("%s: no line for %s", where, f))
			continue
		}
		in = append(in, input{c + "/" + f, filepath.Join(dir, f), ids})
	}
	return in, bad
}

// parseIDs reads "none" or one or more IDs; "none" is an empty, non-nil list.
func parseIDs(s string) ([]string, error) {
	if s == "none" {
		return []string{}, nil
	}
	ids := strings.Fields(s)
	if len(ids) == 0 {
		return nil, errors.New("no ID and not \"none\"")
	}
	for _, id := range ids {
		if !idRE.MatchString(id) || id == "none" {
			return nil, fmt.Errorf("%q isn't an ID", id)
		}
	}
	slices.Sort(ids)
	return slices.Compact(ids), nil
}

// Run runs the skill's evals with the agent and judges each answer. It
// writes evals/result.txt unless o.Without. An error means the evals can't be
// read or the result can't be written; a failed run is Result.Pass false.
func Run(ctx context.Context, dir string, o Opts, out io.Writer) (Result, error) {
	if len(o.Agent) == 0 {
		return Result{}, errors.New("no agent command")
	}
	e, bad := load(dir)
	if len(bad) > 0 {
		return Result{}, errors.New(strings.Join(bad, "\n"))
	}
	fp, err := Fingerprint(dir)
	if err != nil {
		return Result{}, err
	}
	text := ""
	if !o.Without {
		b, err := os.ReadFile(filepath.Join(dir, "SKILL.md")) //nolint:gosec // G304: the skill being run
		if err != nil {
			return Result{}, err
		}
		text = string(b)
	}
	var r Result
	for _, in := range e.inputs {
		src, err := os.ReadFile(in.path) //nolint:gosec // G304: the skill's own case
		if err != nil {
			return Result{}, err
		}
		got, why := ask(ctx, o, prompt(text, e.task, path.Base(in.name), string(src)))
		c := CaseResult{Name: in.name, Expected: in.want, Got: got, NoVerdict: why}
		c.Pass = why == "" && slices.Equal(got, in.want)
		r.Cases = append(r.Cases, c)
		fmt.Fprintln(out, caseLine(c))
	}
	r.score(e.bar)
	fmt.Fprintln(out, totalsLine(r))
	fmt.Fprintln(out, verdictLine(r))
	if o.Without {
		return r, nil
	}
	var b strings.Builder
	now := o.Now
	if now == nil {
		now = time.Now
	}
	fmt.Fprintf(&b, "# written by factory skill-eval run; never by hand\nfingerprint %s\nagent %s\ntime %s\n", fp, strings.Join(o.Agent, " "), now().UTC().Format(time.RFC3339))
	for _, c := range r.Cases {
		b.WriteString(caseLine(c) + "\n")
	}
	b.WriteString(totalsLine(r) + "\n" + verdictLine(r) + "\n")
	return r, os.WriteFile(filepath.Join(dir, "evals", resultFile), []byte(b.String()), 0o600)
}

func prompt(skill, task, name, src string) string {
	var b strings.Builder
	if skill != "" {
		b.WriteString("You have this skill:\n\n" + skill + "\n\n---\n\n")
	}
	fmt.Fprintf(&b, "%s\n\nThe file %s:\n\n%s\n\n---\n\nAnswer with one line \"FINDING: <ID>\" for each ID you report, with nothing else on the line, or the single line \"FINDING: none\" if you report none. No other line may contain the word FINDING.\n", task, name, src)
	return b.String()
}

// ask runs the agent once, with no shell, in an empty folder, and reads its
// FINDING lines. why says why there is no verdict.
func ask(ctx context.Context, o Opts, p string) (got []string, why string) {
	limit := o.Limit
	if limit <= 0 {
		limit = 300 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	tmp, err := os.MkdirTemp("", "skilleval-")
	if err != nil {
		return nil, "no folder to run in: " + short(err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	cmd := exec.CommandContext(ctx, o.Agent[0], o.Agent[1:]...) //nolint:gosec // G204: the agent command the caller named
	cmd.Dir = tmp
	cmd.Stdin = strings.NewReader(p)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	switch {
	case ctx.Err() != nil:
		return nil, fmt.Sprintf("past the %s limit", limit)
	case err != nil:
		return nil, "the agent failed: " + short(err)
	case strings.TrimSpace(stdout.String()) == "":
		return nil, "the agent printed nothing"
	}
	return read(stdout.String())
}

// findingRE is the one form of a finding line: FINDING, a colon, a space and
// one ID or "none", with nothing else on the line but spaces around it.
var findingRE = regexp.MustCompile(`^FINDING: (\S+)$`)

// read reads an answer's findings. Only the exact form counts. Any other line
// that names a finding, in any case or markup, makes the answer unreadable,
// and so does an answer with no finding line at all: "FINDING: none" is how
// an agent reports none, so an error message or an answer cut short is never
// a clean file (#84 review 1 F1, F2). why says why there is no verdict.
func read(answer string) (got []string, why string) {
	got = []string{}
	none, lines := false, 0
	for l := range strings.SplitSeq(answer, "\n") {
		l = strings.TrimSpace(l)
		if !strings.Contains(strings.ToUpper(l), "FINDING") {
			continue
		}
		m := findingRE.FindStringSubmatch(l)
		if m == nil || (m[1] != "none" && !idRE.MatchString(m[1])) {
			return nil, fmt.Sprintf("a line names a finding but isn't \"FINDING: <ID>\" or \"FINDING: none\": %q", l)
		}
		lines++
		if m[1] == "none" {
			none = true
		} else {
			got = append(got, m[1])
		}
	}
	switch {
	case lines == 0:
		return nil, "the answer has no FINDING line (\"FINDING: none\" reports none)"
	case none && len(got) > 0:
		return nil, "the answer reports none and an ID"
	}
	slices.Sort(got)
	return slices.Compact(got), ""
}

// score sets recall, false flags and the verdict against b.
func (r *Result) score(b bar) {
	want, hit := 0, 0
	r.FalseFlags = 0
	verdicts := true
	for _, c := range r.Cases {
		want += len(c.Expected)
		for _, id := range c.Got {
			if slices.Contains(c.Expected, id) {
				hit++
			} else {
				r.FalseFlags++
			}
		}
		verdicts = verdicts && c.NoVerdict == ""
	}
	r.Recall = 1
	if want > 0 {
		r.Recall = float64(hit) / float64(want)
	}
	r.Pass = verdicts && r.Recall >= b.recall && r.FalseFlags <= b.falseFlags
}

func ids(l []string) string {
	if len(l) == 0 {
		return "none"
	}
	return strings.Join(l, ",")
}

func caseLine(c CaseResult) string {
	got, v := ids(c.Got), "fail"
	if c.NoVerdict != "" {
		got = "-"
	}
	if c.Pass {
		v = "pass"
	}
	l := fmt.Sprintf("case %s expected %s got %s %s", c.Name, ids(c.Expected), got, v)
	if c.NoVerdict != "" {
		l += " (no verdict: " + oneLine(c.NoVerdict) + ")"
	}
	return l
}

func totalsLine(r Result) string {
	return fmt.Sprintf("recall %.4f false-flags %d", r.Recall, r.FalseFlags)
}

func verdictLine(r Result) string {
	if r.Pass {
		return "verdict pass"
	}
	return "verdict fail"
}

// NotEvaluated names the skills under root that have evals/NONE: Check
// passes them with no eval (#84 review 1 F3).
func NotEvaluated(root string) ([]string, error) {
	ents, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("the skills folder: %w", err)
	}
	var names []string
	for _, d := range ents {
		if _, err := os.Stat(filepath.Join(root, d.Name(), "evals", "NONE")); d.IsDir() && err == nil {
			names = append(names, d.Name())
		}
	}
	return names, nil
}

// Check checks every skill under root, and names each one that fails.
func Check(root string) error {
	ents, err := os.ReadDir(root)
	if err != nil {
		return fmt.Errorf("the skills folder: %w", err)
	}
	var bad []string
	n := 0
	for _, d := range ents {
		if !d.IsDir() {
			continue
		}
		dir := filepath.Join(root, d.Name())
		if _, err := os.Stat(filepath.Join(dir, "SKILL.md")); err != nil {
			continue
		}
		n++
		for _, p := range checkOne(dir) {
			bad = append(bad, d.Name()+": "+p)
		}
	}
	if n == 0 {
		bad = append(bad, "no folder with a SKILL.md in "+root)
	}
	if len(bad) > 0 {
		return errors.New(strings.Join(bad, "\n"))
	}
	return nil
}

func checkOne(dir string) []string {
	ev := filepath.Join(dir, "evals")
	if _, err := os.Stat(ev); errors.Is(err, fs.ErrNotExist) {
		return []string{"no evals/ and no evals/NONE"}
	}
	if raw, err := os.ReadFile(filepath.Join(ev, "NONE")); err == nil { //nolint:gosec // G304: the skill's own file
		ents, _ := os.ReadDir(ev)
		lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
		switch {
		case len(ents) != 1:
			return []string{"evals/NONE: with it, evals/ holds nothing else"}
		case len(lines) != 1 || strings.TrimSpace(lines[0]) == "":
			return []string{"evals/NONE: want one line, the issue that will add the evals or the reason there are none"}
		}
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return []string{"evals/NONE: " + short(err)}
	}
	e, bad := load(dir)
	if len(bad) > 0 {
		return bad
	}
	raw, err := os.ReadFile(filepath.Join(ev, resultFile)) //nolint:gosec // G304: the skill's own file
	if err != nil {
		return []string{"evals/result.txt: " + short(err) + "; run factory skill-eval run"}
	}
	fp, err := Fingerprint(dir)
	if err != nil {
		return []string{"its fingerprint: " + short(err)}
	}
	r, recorded, err := readResult(string(raw))
	switch {
	case err != nil:
		return []string{"evals/result.txt: " + err.Error()}
	case recorded != fp:
		return []string{"changed since its eval ran (SKILL.md or evals/); run factory skill-eval run, and record a passing result"}
	}
	if len(r.Cases) != len(e.inputs) {
		return []string{"evals/result.txt doesn't match the cases; run factory skill-eval run"}
	}
	for i, in := range e.inputs {
		c := r.Cases[i]
		if c.Name != in.name || !slices.Equal(c.Expected, in.want) || c.Pass != (c.NoVerdict == "" && slices.Equal(c.Got, c.Expected)) {
			return []string{"evals/result.txt doesn't match the cases at " + in.name + "; run factory skill-eval run"}
		}
	}
	r.score(e.bar)
	if !r.Pass {
		return []string{fmt.Sprintf("its eval fails: %s against the bar recall %.4f, false-flags %d", totalsLine(r), e.bar.recall, e.bar.falseFlags)}
	}
	if !strings.Contains(string(raw), "\n"+verdictLine(r)+"\n") {
		return []string{"evals/result.txt: its verdict line doesn't match its cases"}
	}
	return nil
}

var caseRE = regexp.MustCompile(`^case (\S+) expected (\S+) got (\S+) (pass|fail)( \(no verdict: .*\))?$`)

// readResult reads result.txt's fingerprint and case lines.
func readResult(s string) (Result, string, error) {
	var r Result
	fp := ""
	for l := range strings.SplitSeq(strings.TrimSuffix(s, "\n"), "\n") {
		if v, ok := strings.CutPrefix(l, "fingerprint "); ok {
			fp = v
			continue
		}
		if !strings.HasPrefix(l, "case ") {
			continue
		}
		m := caseRE.FindStringSubmatch(l)
		if m == nil {
			return r, "", fmt.Errorf("can't read the line %q", l)
		}
		c := CaseResult{Name: m[1], Pass: m[4] == "pass"}
		var err error
		if c.Expected, err = readIDs(m[2]); err != nil {
			return r, "", err
		}
		if m[5] != "" {
			c.NoVerdict = strings.TrimSuffix(strings.TrimPrefix(m[5], " (no verdict: "), ")")
		} else if c.Got, err = readIDs(m[3]); err != nil {
			return r, "", err
		}
		r.Cases = append(r.Cases, c)
	}
	if fp == "" {
		return r, "", errors.New("no fingerprint line")
	}
	return r, fp, nil
}

func readIDs(s string) ([]string, error) {
	if s == "none" {
		return []string{}, nil
	}
	l := strings.Split(s, ",")
	for _, id := range l {
		if !idRE.MatchString(id) {
			return nil, fmt.Errorf("%q isn't an ID", id)
		}
	}
	return l, nil
}

func short(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err.Error()
	}
	return err.Error()
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
