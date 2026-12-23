package mergeeligible

import (
	"strings"
	"testing"
)

// Review 1 of PR 230, F1, F4 and F7: an answer that is there in part.
func TestPartialAnswerRefuses(t *testing.T) {
	const needsGo = `"parameters":{"required_status_checks":[{"context":"go"}]}`
	for name, c := range map[string]struct {
		at, old, now, cond string
		code               int
	}{
		"a rule with no type":              {rulesAt, `[]`, `[{` + needsGo + `}]`, "required-checks\tUNREADABLE", 2},
		"an empty type":                    {rulesAt, `[]`, `[{"type":"",` + needsGo + `}]`, "required-checks\tUNREADABLE", 2},
		"an empty rule":                    {rulesAt, `[]`, `[{}]`, "required-checks\tUNREADABLE", 2},
		"a null rule":                      {rulesAt, `[]`, `[null]`, "required-checks\tUNREADABLE", 2},
		"a rule that lists no check":       {rulesAt, `[]`, `[{"type":"required_status_checks","parameters":{}}]`, "required-checks\tUNREADABLE", 2},
		"a rule's check with no name":      {rulesAt, `[]`, `[{"type":"required_status_checks","parameters":{"required_status_checks":[{}]}}]`, "required-checks\tUNREADABLE", 2},
		"a page of rules that is full":     {rulesAt, `[]`, `[` + strings.Repeat(`{"type":"deletion"},`, 99) + `{"type":"deletion"}]`, "required-checks\tUNREADABLE", 2},
		"protection with no check list":    {branchAt, `"required_status_checks":{"contexts":["gitleaks","test-macos"]}`, ``, "required-checks\tUNREADABLE", 2},
		"a required check with no name":    {branchAt, `"test-macos"`, `null`, "required-checks\tUNREADABLE", 2},
		"a required check, name empty":     {branchAt, `"test-macos"`, `""`, "required-checks\tUNREADABLE", 2},
		"a null parent":                    {commitAt, `{"sha":"` + parent + `"}`, `null`, "review\tUNREADABLE", 2},
		"a parent with no sha":             {commitAt, `{"sha":"` + parent + `"}`, `{}`, "review\tUNREADABLE", 2},
		"a null file":                      {commitAt, `{"filename":"docs/work/7/review-1.md","status":"added"}`, `null`, "review\tUNREADABLE", 2},
		"a head repo with no name":         {prAt, `{"full_name":"o/r"}`, `{}`, "pull-request\tUNREADABLE", 2},
		"a deleted fork":                   {prAt, `{"full_name":"o/r"}`, `null`, "pull-request\tREFUSED\t#9 comes from another repo", 1},
		"another commit":                   {commitAt, `{"sha":"` + sha, `{"sha":"` + parent, "review\tREFUSED\tGitHub answers for " + parent, 1},
		"a workflow a ruleset requires":    {rulesAt, `[]`, `[{"type":"workflows"}]`, "required-checks\tREFUSED\tmain's ruleset has a rule this can't check: workflows", 1},
		"code scanning a ruleset requires": {rulesAt, `[]`, `[{"type":"code_scanning"}]`, "required-checks\tREFUSED\tmain's ruleset has a rule this can't check: code_scanning", 1},
	} {
		t.Run(name, func(t *testing.T) {
			a := eligible()
			if !strings.Contains(a[c.at], c.old) {
				t.Fatalf("the case changes nothing: %s", a[c.at])
			}
			a[c.at] = strings.Replace(a[c.at], c.old, c.now, 1)
			if code, out, _ := eval(a, checks{out: green}); code != c.code || !strings.Contains(out, c.cond) {
				t.Fatalf("exit %d, %q", code, out)
			}
		})
	}
}

// Rules that require no check don't stand in the way.
func TestOtherRulesPass(t *testing.T) {
	a := eligible()
	a[rulesAt] = `[{"type":"deletion"},{"type":"non_fast_forward"},{"type":"pull_request","parameters":{}}]`
	if code, out, _ := eval(a, checks{out: green}); code != 0 {
		t.Fatalf("exit %d, %q", code, out)
	}
}

// An unreadable input is exit 2, whatever else refuses.
func TestUnreadableOutranksRefused(t *testing.T) {
	a := eligible()
	a[rulesAt] = "null"
	a[compareAt] = `{"status":"behind","behind_by":1}`
	if code, out, _ := eval(a, checks{out: green}); code != 2 || !strings.Contains(out, "current\tREFUSED") {
		t.Fatalf("exit %d, %q", code, out)
	}
}
