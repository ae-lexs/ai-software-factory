// Package skilleval runs a skill's evals and checks that each skill's
// recorded result is current and passes (factory#84).
//
// A skill's evals are plain files (no YAML, ADR-001 D4), the format #150
// shares, under skills/<name>/evals/:
//
//	task.txt         what the agent is asked of each input file
//	bar.txt          "recall <0..1>" and "false-flags <n>", one a line
//	<case>/          one folder a case: its input files, case-<nn>.<ext>
//	NONE             in place of all of it: one line, the issue that will add
//	                 the skill's evals or the reason it has none
//
// and, outside the skill, under skill-labels/<name>/ beside skills/ (#242):
//
//	labels.txt       what each input file is expected to give
//	result.txt       written by Run, never by hand; it repeats the labels
//
// Neither goes in a prompt, and Run walls the child off from both, tries the
// wall, and doesn't start when the child could read them (wall.go).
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
has none, and nothing else in evals/), or evals/ and its labels in the format
below, with a result.txt whose fingerprint is the skill's current one and whose
verdict passes its bar. So a skill whose SKILL.md, cases or labels changed
since its eval ran fails, until run records a passing result again. A skill with evals/NONE has
no eval, so a change to it doesn't fail: check names those skills. It needs no
model: the repo's Go tests run it over skills/ (internal/skilleval), in the go
check.

run puts each input file of each case to AGENT, a command run with no shell in
an empty folder, the prompt on stdin: SKILL.md (left out with --without-skill),
evals/task.txt, the file's name and its text, and the answer format. The
answer is judged only by its lines "FINDING: <ID>", one ID a line and nothing
else on it, or the one line "FINDING: none": the IDs must be exactly the ones
the skill's labels.txt gives for the file. An answer with no such line, or with
any other line that holds the word FINDING (in any case or markup), and an
AGENT that fails, prints nothing or runs past --limit (default 300 s a file),
give that file no verdict, which fails the run. Recall is the share of
expected IDs reported; a false flag is a reported ID that wasn't expected. The
run passes when every file has a verdict and both meet evals/bar.txt. It
prints one line a file and writes result.txt; with --without-skill it only
prints (the comparison #150 measures).

run keeps the labels from AGENT (#242). It runs AGENT behind macOS's
sandbox-exec, which denies it and every process it starts the skill's folder,
its labels, and the git repo they are in: the git data and every worktree. So
AGENT itself can't live in that repo. Before the first file, run tries it: a
child launched the same way must read a control file and must fail to read
labels.txt, result.txt and the git data. If it reads one of them, or run can't
tell (another system, a sandbox inside a sandbox, git data that can't be read),
nothing is run: exit 3. Not covered: a copy of the labels somewhere else, such
as another clone, and a process outside the sandbox that AGENT asks to read for
it (Docker, a service).

The format of SKILL_DIR/evals/:
  task.txt     what the agent is asked of each input file, the same for all
  bar.txt      two lines: "recall <0..1>" and "false-flags <n>"
  <case>/      a folder a case: one or more input files, and nothing else. Its
               name never goes in the prompt. An input file is named case-<nn>.<ext>
               (case-01.go), any other name is refused, as the name does go in
               the prompt. Not checked, so for the author and the review:
               number the files in shuffled order, so that a number says
               nothing about the answer, and leave no comment or name in a
               file that hints at it

The labels, in skill-labels/<name>/ beside the folder that holds SKILL_DIR
(skills/go: skill-labels/go/). Labels beside the cases are refused:
  labels.txt   one line an input file, "<case>/<file>: <ID> [<ID>...]" or
               "<case>/<file>: none", and no other line
  result.txt   written by run; the fingerprint is SHA-256 over SKILL.md, every
               file under evals/ and labels.txt

Exit 0: check, every skill passes; run, the run passes. Exit 1: a skill fails
the check (each one named), or the run fails. Exit 2: usage, or SKILL_DIR's
evals can't be read. Exit 3: run didn't start, as the child could read the
labels or that can't be told.
`

// Opts are what Run needs: the agent command, the wall it runs behind (nil: the
// system's), whether to leave the skill out of the prompt, the limit per input
// file, and the clock.
type Opts struct {
	Agent   []string
	Wall    Wall
	Without bool
	Limit   time.Duration
	Now     func() time.Time
}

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

const (
	labelsFile = "labels.txt"
	resultFile = "result.txt"
)

// labelsDir is the folder of a skill's labels and recorded result: outside the
// skill, in skill-labels/ beside the skills folder.
func labelsDir(skill string) string {
	return filepath.Join(filepath.Dir(filepath.Dir(skill)), "skill-labels", filepath.Base(skill))
}

var idRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// inputRE is an input file's name. The name goes into the prompt, so it can't
// say whether the file is a good or a bad example.
var inputRE = regexp.MustCompile(`^case-[0-9]{2,}\.[A-Za-z0-9]+$`)

// Fingerprint is SHA-256 over the skill's SKILL.md, every file under evals/
// and its labels.txt, in path order, each after its path and its length. A
// link or any other file that isn't regular is an error.
func Fingerprint(dir string) (string, error) {
	dir, err := realPath(dir)
	if err != nil {
		return "", err
	}
	labels := path.Join("skill-labels", labelsFile)
	files := []string{"SKILL.md", labels}
	err = filepath.WalkDir(filepath.Join(dir, "evals"), func(p string, d fs.DirEntry, err error) error {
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
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	slices.Sort(files)
	h := sha256.New()
	for _, f := range files {
		p := filepath.Join(dir, filepath.FromSlash(f))
		if f == labels {
			p = filepath.Join(labelsDir(dir), labelsFile)
		}
		b, err := os.ReadFile(p) //nolint:gosec // G304: a file of the skill being checked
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
	dir, err := realPath(dir)
	if err != nil {
		return e, []string{"its folder: " + short(err)}
	}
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
			in, errs := readCase(ev, d.Name(), labelsName(dir))
			e.inputs = append(e.inputs, in...)
			bad = append(bad, errs...)
		case !slices.Contains([]string{"task.txt", "bar.txt"}, d.Name()):
			bad = append(bad, "evals/"+d.Name()+": not a file of the format (task.txt, bar.txt or a case folder)")
		}
	}
	if len(e.inputs) == 0 && len(bad) == 0 {
		bad = append(bad, "evals/ has no case")
	}
	return e, append(bad, readLabels(dir, e.inputs)...)
}

// labelsName is how messages name a skill's labels file.
func labelsName(dir string) string {
	return path.Join("skill-labels", filepath.Base(dir), labelsFile)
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

// readCase reads one case folder: input files with neutral names, and nothing
// else. labels names the file the labels belong in.
func readCase(ev, c, labels string) ([]input, []string) {
	dir := filepath.Join(ev, c)
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, []string{"evals/" + c + "/: " + short(err)}
	}
	var in []input
	for _, d := range ents {
		where := "evals/" + c + "/" + d.Name()
		switch {
		case d.Name() == "expect.txt":
			return nil, []string{where + ": the labels live outside the skill, in " + labels + ", where the child can't read them"}
		case !d.Type().IsRegular():
			return nil, []string{where + ": not a regular file"}
		case !inputRE.MatchString(d.Name()):
			return nil, []string{where + ": an input file is named case-<nn>.<ext>, as the model sees the name"}
		}
		in = append(in, input{name: c + "/" + d.Name(), path: filepath.Join(dir, d.Name())})
	}
	if len(in) == 0 {
		return nil, []string{"evals/" + c + "/ has no input file"}
	}
	return in, nil
}

// readLabels gives each input its expected IDs: every input file has exactly
// one line of labels.txt, and every line names an input file.
func readLabels(dir string, inputs []input) []string {
	where := labelsName(dir)
	ents, err := os.ReadDir(labelsDir(dir))
	if err != nil {
		return []string{where + ": " + short(err)}
	}
	for _, d := range ents {
		if name := path.Join(path.Dir(where), d.Name()); !d.Type().IsRegular() || (d.Name() != labelsFile && d.Name() != resultFile) {
			return []string{name + ": not a file of the format (a regular labels.txt or result.txt)"}
		}
	}
	raw, err := os.ReadFile(filepath.Join(labelsDir(dir), labelsFile)) //nolint:gosec // G304: the skill's own labels
	if err != nil {
		return []string{where + ": " + short(err)}
	}
	var bad []string
	for i, l := range strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n") {
		line := fmt.Sprintf("%s: line %d", where, i+1)
		f, rest, ok := strings.Cut(l, ": ")
		if !ok {
			bad = append(bad, fmt.Sprintf("%s: %q isn't \"<case>/<file>: <ID>...\" or \"<case>/<file>: none\"", line, l))
			continue
		}
		ids, err := parseIDs(rest)
		n := slices.IndexFunc(inputs, func(in input) bool { return in.name == f })
		switch {
		case err != nil:
			bad = append(bad, line+": "+err.Error())
		case n < 0:
			bad = append(bad, line+" names "+f+", which isn't an input file")
		case inputs[n].want != nil:
			bad = append(bad, line+": "+f+" has two lines")
		default:
			inputs[n].want = ids
		}
	}
	for _, in := range inputs {
		if in.want == nil {
			bad = append(bad, where+": no line for "+in.name)
		}
	}
	return bad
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
// writes result.txt beside the labels unless o.Without. An error means the
// evals can't be read, the result can't be written or, with ErrWall, that the
// run didn't start; a failed run is Result.Pass false.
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
		b, readErr := os.ReadFile(filepath.Join(dir, "SKILL.md")) //nolint:gosec // G304: the skill being run
		if readErr != nil {
			return Result{}, readErr
		}
		text = string(b)
	}
	prefix, err := wallOff(ctx, dir, o)
	if err != nil {
		return Result{}, err
	}
	var r Result
	for _, in := range e.inputs {
		src, readErr := os.ReadFile(in.path) //nolint:gosec // G304: the skill's own case
		if readErr != nil {
			return Result{}, readErr
		}
		got, why := ask(ctx, o, prefix, prompt(text, e.task, path.Base(in.name), string(src)))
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
	real, err := realPath(dir)
	if err != nil {
		return r, err
	}
	return r, os.WriteFile(filepath.Join(labelsDir(real), resultFile), []byte(b.String()), 0o600)
}

func prompt(skill, task, name, src string) string {
	var b strings.Builder
	if skill != "" {
		b.WriteString("You have this skill:\n\n" + skill + "\n\n---\n\n")
	}
	fmt.Fprintf(&b, "%s\n\nThe file %s:\n\n%s\n\n---\n\nAnswer with one line \"FINDING: <ID>\" for each ID you report, with nothing else on the line, or the single line \"FINDING: none\" if you report none. No other line may contain the word FINDING.\n", task, name, src)
	return b.String()
}

// ask runs the agent once, behind the wall, with no shell, in an empty folder,
// and reads its FINDING lines. why says why there is no verdict.
func ask(ctx context.Context, o Opts, prefix []string, p string) (got []string, why string) {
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
	cmd := child(ctx, prefix, tmp, o.Agent)
	cmd.Stdin = strings.NewReader(p)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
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
		dir, err := realPath(dir)
		if err != nil {
			bad = append(bad, d.Name()+": its folder: "+short(err))
			continue
		}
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

// checkOne checks the skill in dir, a real path.
func checkOne(dir string) []string {
	ev := filepath.Join(dir, "evals")
	result := path.Join("skill-labels", filepath.Base(dir), resultFile)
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
		if _, statErr := os.Lstat(labelsDir(dir)); !errors.Is(statErr, fs.ErrNotExist) {
			return []string{"evals/NONE: with it, there is no " + path.Dir(result) + "/"}
		}
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return []string{"evals/NONE: " + short(err)}
	}
	e, bad := load(dir)
	if len(bad) > 0 {
		return bad
	}
	raw, err := os.ReadFile(filepath.Join(labelsDir(dir), resultFile)) //nolint:gosec // G304: the skill's own result
	if err != nil {
		return []string{result + ": " + short(err) + "; run factory skill-eval run"}
	}
	fp, err := Fingerprint(dir)
	if err != nil {
		return []string{"its fingerprint: " + short(err)}
	}
	r, recorded, err := readResult(string(raw))
	switch {
	case err != nil:
		return []string{result + ": " + err.Error()}
	case recorded != fp:
		return []string{"changed since its eval ran (SKILL.md, evals/ or labels.txt); run factory skill-eval run, and record a passing result"}
	}
	if len(r.Cases) != len(e.inputs) {
		return []string{result + " doesn't match the cases; run factory skill-eval run"}
	}
	for i, in := range e.inputs {
		c := r.Cases[i]
		if c.Name != in.name || !slices.Equal(c.Expected, in.want) || c.Pass != (c.NoVerdict == "" && slices.Equal(c.Got, c.Expected)) {
			return []string{result + " doesn't match the cases at " + in.name + "; run factory skill-eval run"}
		}
	}
	r.score(e.bar)
	if !r.Pass {
		return []string{fmt.Sprintf("its eval fails: %s against the bar recall %.4f, false-flags %d", totalsLine(r), e.bar.recall, e.bar.falseFlags)}
	}
	if !strings.Contains(string(raw), "\n"+verdictLine(r)+"\n") {
		return []string{result + ": its verdict line doesn't match its cases"}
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
