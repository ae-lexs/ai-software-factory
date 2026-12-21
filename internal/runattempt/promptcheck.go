package runattempt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/prompt"
	"github.com/ae-lexs/ai-software-factory/internal/sessioncheck"
)

// The prompt check and the session check (factory#215, PR 2): right before
// every launch, whoever called run-attempt, the parent checks the prompt it is
// about to hand over, and runs the session check the child used to be asked
// to run itself. Both refuse before the launch row, so a refused launch is
// not an attempt.

// preLog is the attempt's pre-launch log, OUT/prelaunch.log: one line per
// check, written as it runs, and the outcome last.
const preLog = "prelaunch.log"

func openPreLog(out string) (*os.File, error) {
	f, err := os.OpenFile(filepath.Join(out, preLog), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: the attempt's own folder
	if err != nil {
		return nil, fail(NotReady, "can't write the pre-launch log: %v", err)
	}
	return f, nil
}

// noter writes one line per call to w; a write that fails is kept and
// reported by err.
type noter struct {
	w   io.Writer
	err error
}

func (n *noter) notef(format string, a ...any) {
	if n.err == nil {
		_, n.err = fmt.Fprintf(n.w, format+"\n", a...)
	}
}

// allowRules are the overlay's permissions.allow rules; checkOverlay has
// already checked the file.
func allowRules(path string) ([]string, error) {
	b, err := readRegular("overlay", path)
	if err != nil {
		return nil, err
	}
	var o struct {
		Permissions struct {
			Allow []string `json:"allow"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return nil, fmt.Errorf("overlay %s: %w", path, err)
	}
	return o.Permissions.Allow, nil
}

// promptRoots are the folders the child may read: its workdir, and for a
// reviewer the handed set, the folder its workdir out/ is in.
func promptRoots(f flags) []string {
	roots := []string{f.workdir}
	if f.sandbox == "reviewer" {
		roots = append(roots, filepath.Dir(f.workdir))
	}
	for _, r := range append([]string(nil), roots...) {
		if e, err := filepath.EvalSymlinks(r); err == nil && e != r {
			roots = append(roots, e)
		}
	}
	return roots
}

// checkPromptText is the pre-launch prompt check (prompt.Check) on the
// prompt as stored: refused, exit 3, naming each problem.
func checkPromptText(f flags, text string, n *noter) error {
	allow, err := allowRules(f.overlay)
	if err != nil {
		return fail(Usage, "%v", err)
	}
	roots := promptRoots(f)
	ps := prompt.Check(text, prompt.Opts{Roots: roots, Allow: allow, Placeholder: placeholder, Writes: prompt.Writes})
	if len(ps) == 0 {
		n.notef("prompt check: %s passed (roots %s; allow %s)", f.prompt, strings.Join(roots, ", "), strings.Join(allow, ", "))
		return nil
	}
	msgs := make([]string, len(ps))
	for i, p := range ps {
		msgs[i] = p.String()
		n.notef("prompt check: %s: %s", f.prompt, p)
	}
	return fail(NotReady, "the prompt check refused %s: %s; no child was started (#215)", f.prompt, strings.Join(msgs, "; "))
}

var storedRE = regexp.MustCompile(`^prompt-(execute|review)-([0-9]+)\.md$`)

type noEnv struct{}

func (noEnv) Getenv(string) string { return "" }

// sessionCheck runs factory session-check for the filled prompt, as the
// child's standing rules used to ask the child to: an execute prompt's
// --attempt MANIFEST U, a review prompt's PREVIOUS U (the next lower
// prompt-review-<n>.md, or none). The prompt must be a stored prompt in its
// item's folder, with the manifest there too.
func sessionCheck(ctx context.Context, f flags, id string, n *noter) error {
	refuse := func(format string, a ...any) error {
		msg := fmt.Sprintf(format, a...)
		n.notef("session check: %s", msg)
		return fail(NotReady, "the session check: %s; no child was started (#215)", msg)
	}
	m := storedRE.FindStringSubmatch(filepath.Base(f.prompt))
	if m == nil {
		return refuse("%s is not a stored prompt (prompt-execute-N.md or prompt-review-N.md in its item's folder)", f.prompt)
	}
	stage, dir := m[1], filepath.Dir(f.prompt)
	if f.stage != "" && f.stage != stage {
		return refuse("%s is a %s prompt, but --stage is %s", f.prompt, stage, f.stage)
	}
	var args []string
	switch stage {
	case "execute":
		man := filepath.Join(dir, "manifest.md")
		if f.manifest != "" && f.manifest != man {
			return refuse("--manifest %s is not the manifest of the prompt's folder %s", f.manifest, dir)
		}
		args = []string{"--attempt", man, id}
	default:
		own, _ := strconv.Atoi(m[2])
		ps, err := sessioncheck.ListPrompts(dir, "review")
		if err != nil {
			return refuse("%v", err)
		}
		prev := "none"
		for _, p := range ps {
			if p.N < own {
				prev = p.Path
			}
		}
		args = []string{prev, id}
	}
	var o, e bytes.Buffer
	code := sessioncheck.Run(ctx, args, noEnv{}, &o, &e)
	said := strings.TrimSpace(strings.ReplaceAll(strings.TrimSpace(o.String()+" "+e.String()), "\n", " "))
	if code != sessioncheck.Fresh {
		return refuse("session-check %s: exit %d: %s", strings.Join(args, " "), code, said)
	}
	n.notef("session check: session-check %s: exit 0: %s", strings.Join(args, " "), said)
	return nil
}
