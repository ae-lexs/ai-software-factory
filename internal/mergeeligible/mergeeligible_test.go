package mergeeligible

import (
	"bytes"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
)

const (
	sha    = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	parent = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	green  = "gitleaks\tpassed\tt\tcompleted/success\ntest-macos\tpassed\tt\tcompleted/success\nmerge-checks: o/r@" + sha + ": 2 passed\n"

	prAt      = "repos/o/r/pulls/9"
	branchAt  = "repos/o/r/branches/main"
	rulesAt   = "repos/o/r/rules/branches/main?per_page=100"
	compareAt = "repos/o/r/compare/main..." + sha
	commitAt  = "repos/o/r/commits/" + sha
	reviewAt  = "repos/o/r/contents/docs/work/7/review.md?ref=" + sha
	roundsAt  = "repos/o/r/compare/main..." + sha + "?per_page=100"
	historyAt = "repos/o/r/commits?sha=" + sha + "&path=docs/work/7/review.md&per_page=100"
	// The pull requests linked to the item.
	timelineAt = "repos/o/r/issues/7/timeline?per_page=100&page=1"
	// manifestAt is the manifest's key in the answers: it is read as a file.
	manifestAt = "manifest.md"
)

// eligible is what GitHub answers for a pull request that may merge.
func eligible() map[string]string {
	a := map[string]string{
		prAt:      `{"state":"open","draft":false,"base":{"ref":"main"},"head":{"sha":"` + sha + `","repo":{"full_name":"o/r"}}}`,
		branchAt:  `{"protected":true,"protection":{"required_status_checks":{"contexts":["gitleaks","test-macos"]}}}`,
		rulesAt:   `[]`,
		compareAt: `{"status":"ahead","ahead_by":3,"behind_by":0}`,
		commitAt:  `{"sha":"` + sha + `","parents":[{"sha":"` + parent + `"}],"files":[{"filename":"docs/work/7/review-1.md","status":"added"},{"filename":"docs/work/7/review.md","status":"modified"}]}`,
		reviewAt:  "---\ntype: review\nwork_item: o/r#7\nfindings: []\nattempt: 1\nverdict: pass\nsafety: []\n---\n",
		roundsAt: `{"total_commits":3,"commits":[{"sha":"` + c1 + `"},{"sha":"` + parent + `"},{"sha":"` + sha + `"}],` +
			`"files":[{"filename":"main.go","status":"modified"},{"filename":"docs/work/7/review-1.md","status":"added"},{"filename":"docs/work/7/review.md","status":"added"}]}`,
		historyAt:  `[{"sha":"` + sha + `"},{"sha":"` + c1 + `"},{"sha":"` + c0 + `"}]`,
		dirAt:      `[{"name":"review-1.md","type":"file"},{"name":"review.md","type":"file"},{"name":"spec.md","type":"file"}]`,
		timelineAt: `[{"event":"labeled"},` + linked(9, "null") + `]`,
		manifestAt: "---\nid: 7\nrepo: o/r\n---\n\n# Work item 7\n",
		ownAt:      shas(c1, parent, sha),
	}
	commit(a, c1, 1, 1, "added docs/work/7/review.md")
	commit(a, parent, 1, 0, "modified main.go")
	review := a[reviewAt]
	commit(a, sha, 1, 1, "added docs/work/7/review-1.md", "modified docs/work/7/review.md")
	a[reviewAt] = review
	return a
}

type checks struct {
	out  string
	code int
	err  error
}

func eval(answers map[string]string, c checks, args ...string) (int, string, string) {
	if args == nil {
		args = []string{"--manifest", manifestAt, "o/r#7", "9", sha}
	}
	var out, errs bytes.Buffer
	code := Run(args, Opts{
		Get: func(path string) ([]byte, error) {
			if a, ok := answers[path]; ok {
				return []byte(a), nil
			}
			return nil, errors.New("HTTP 404 " + path)
		},
		Checks: func(repo, s string, require []string, _ bool) (string, string, int, error) {
			if repo != "o/r" || s != sha {
				return "", "wrong arguments", 2, nil
			}
			// As the script does: a required name that isn't there is pending.
			for _, n := range require {
				if !strings.Contains("\n"+c.out, "\n"+n+"\t") && c.code == 0 && c.err == nil {
					return c.out + n + "\tpending\t-\trequired\n", "why", 3, nil
				}
			}
			return c.out, "why", c.code, c.err
		},
		ReadFile: func(path string) ([]byte, error) {
			if a, ok := answers[path]; ok && path == manifestAt {
				return []byte(a), nil
			}
			return nil, errors.New("no such file " + path)
		},
		Budget: func() (int, error) { return 2, nil },
	}, &out, &errs)
	return code, out.String(), errs.String()
}

func TestEligible(t *testing.T) {
	code, out, errs := eval(eligible(), checks{out: green})
	if code != 0 || errs != "" || !strings.Contains(out, "merge-eligible: yes") {
		t.Fatalf("exit %d, %q, %q", code, out, errs)
	}
}

// #289: --wait, first and only there, is passed on to the read of the checks.
func TestWait(t *testing.T) {
	ask := []string{"--manifest", manifestAt, "o/r#7", "9", sha}
	for name, c := range map[string]struct {
		args []string
		code int
		wait bool
	}{
		"without":     {ask, 1, false},
		"with":        {append([]string{"--wait"}, ask...), 1, true},
		"at the end":  {append(slices.Clone(ask), "--wait"), 2, false},
		"given twice": {append([]string{"--wait", "--wait"}, ask...), 2, false},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errs bytes.Buffer
			waited := false
			code := Run(c.args, Opts{
				Get: func(path string) ([]byte, error) { return []byte(eligible()[path]), nil },
				Checks: func(_, _ string, _ []string, wait bool) (string, string, int, error) {
					waited = wait
					return "slow\tpending\t-\tqueued/-\n", "", 3, nil
				},
				ReadFile: func(string) ([]byte, error) { return []byte(eligible()[manifestAt]), nil },
				Budget:   func() (int, error) { return 2, nil },
			}, &out, &errs)
			if code != c.code || waited != c.wait {
				t.Fatalf("exit %d, waited %v; want %d, %v: %s", code, waited, c.code, c.wait, errs.String())
			}
		})
	}
}

// Each condition that doesn't hold refuses, exit 1, and is named.
func TestRefused(t *testing.T) {
	for name, c := range map[string]struct {
		at, old, now, cond string
		checks             checks
	}{
		"closed":                     {prAt, `"open"`, `"closed"`, "pull-request", checks{}},
		"a draft":                    {prAt, `"draft":false`, `"draft":true`, "pull-request", checks{}},
		"into another branch":        {prAt, `"ref":"main"`, `"ref":"other"`, "pull-request", checks{}},
		"the head moved":             {prAt, sha, parent, "pull-request", checks{}},
		"from a fork":                {prAt, `"o/r"`, `"x/r"`, "pull-request", checks{}},
		"a check failed":             {"", "", "", "required-checks", checks{out: strings.Replace(green, "test-macos\tpassed", "test-macos\tFAILED", 1), code: 1}},
		"a check is pending":         {"", "", "", "required-checks", checks{out: strings.Replace(green, "test-macos\tpassed", "test-macos\tpending", 1), code: 3}},
		"a required one never ran":   {branchAt, `"test-macos"`, `"test-macos","go"`, "required-checks", checks{}},
		"one a ruleset requires":     {rulesAt, `[]`, `[{"type":"required_status_checks","parameters":{"required_status_checks":[{"context":"go"}]}}]`, "required-checks", checks{}},
		"main isn't protected":       {branchAt, `"protected":true`, `"protected":false`, "required-checks", checks{}},
		"no check is required":       {branchAt, `["gitleaks","test-macos"]`, `[]`, "required-checks", checks{}},
		"behind main":                {compareAt, `"ahead","ahead_by":3,"behind_by":0`, `"diverged","ahead_by":3,"behind_by":1`, "current", checks{}},
		"no commit of its own":       {compareAt, `"ahead","ahead_by":3`, `"identical","ahead_by":0`, "current", checks{}},
		"no review on the head":      {commitAt, `{"filename":"docs/work/7/review.md","status":"modified"}`, `{"filename":"docs/work/7/review-2.md","status":"added"}`, "review", checks{}},
		"code beside the review":     {commitAt, `docs/work/7/review-1.md`, `main.go`, "review", checks{}},
		"another item's review":      {commitAt, `docs/work/7/review.md`, `docs/work/8/review.md`, "review", checks{}},
		"the review deleted":         {commitAt, `"modified"`, `"removed"`, "review", checks{}},
		"a merge commit on the head": {commitAt, `"parents":[`, `"parents":[{"sha":"` + sha + `"},`, "review", checks{}},
	} {
		t.Run(name, func(t *testing.T) {
			a := eligible()
			if c.at != "" {
				if !strings.Contains(a[c.at], c.old) {
					t.Fatalf("the case changes nothing: %s", a[c.at])
				}
				a[c.at] = strings.Replace(a[c.at], c.old, c.now, 1)
			}
			if c.checks.out == "" {
				c.checks.out = green
			}
			code, out, errs := eval(a, c.checks)
			if code != 1 || !strings.Contains(out, c.cond+"\tREFUSED") || !strings.Contains(errs, "merge-eligible: no: "+c.cond) {
				t.Fatalf("exit %d, %q, %q", code, out, errs)
			}
		})
	}
}

// K1: an input that is missing, empty, or not in the expected shape refuses,
// exit 2: every read of every condition.
func TestUnreadable(t *testing.T) {
	for at := range eligible() {
		for name, body := range map[string]string{"missing": "", "empty": " ", "another shape": `{"message":"x"}`, "null": "null", "a list": `["x"]`, "not JSON": "<html>"} {
			t.Run(at+" "+name, func(t *testing.T) {
				a := eligible()
				if a[at] = body; body == "" {
					delete(a, at)
				}
				code, out, errs := eval(a, checks{out: green})
				if code != 2 || !strings.Contains(out, "\tUNREADABLE\t") || !strings.Contains(errs, "merge-eligible: no: ") {
					t.Fatalf("exit %d, %q, %q", code, out, errs)
				}
			})
		}
	}
	for name, c := range map[string]checks{"exit 2": {code: 2}, "can't run": {err: errors.New("no such file")}, "green but says nothing": {out: "gitleaks\tpassed\ntest-macos\tpassed\n"}} {
		if code, out, _ := eval(eligible(), c); code == 0 || !strings.Contains(out, "required-checks\t") {
			t.Errorf("%s: exit %d, %q", name, code, out)
		}
	}
	for name, now := range map[string]string{"another item's": "o/r#8", "no findings list": "o/r#7\nx: 1\nno"} {
		a := eligible()
		a[reviewAt] = strings.Replace(strings.Replace(a[reviewAt], "o/r#7", now, 1), "\nno\nfindings: []", "", 1)
		if code, _, errs := eval(a, checks{out: green}); code != 2 || !strings.Contains(errs, "verdict: ") {
			t.Errorf("a review.md that is %s: exit %d, %q", name, code, errs)
		}
	}
	// A field that is absent isn't its zero value.
	for at, f := range map[string]string{prAt: `"draft":false,`, compareAt: `,"behind_by":0`, branchAt: `"protected":true,`} {
		a := maps.Clone(eligible())
		a[at] = strings.Replace(a[at], f, "", 1)
		if code, out, _ := eval(a, checks{out: green}); code != 2 {
			t.Errorf("%s without %s: exit %d, %q", at, f, code, out)
		}
	}
}

func TestUsage(t *testing.T) {
	m := []string{"--manifest", manifestAt}
	for _, args := range [][]string{{}, {"o/r#7", "9", sha}, append(m, "o/r#7", "9"), append(m, "o/r", "9", sha), append(m, "o/r#7", "x", sha), append(m, "o/r#7", "9", "abc"), append(m, "o/r#7", "9", sha, "--force"), {"--manifest", "", "o/r#7", "9", sha}, {"o/r#7", "9", sha, "--manifest", manifestAt}, {"--manifests", manifestAt, "o/r#7", "9", sha}} {
		if code, out, _ := eval(eligible(), checks{out: green}, args...); code != 2 || out != "" {
			t.Errorf("%v: exit %d, %q", args, code, out)
		}
	}
}
