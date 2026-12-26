package mergeeligible

import (
	"strings"
	"testing"
)

const (
	dirAt   = "repos/o/r/contents/docs/work/7?ref=" + sha
	earlier = `[{"name":"review-1.md","type":"file"},{"name":"review.md","type":"file"}]`
	f1      = "{id: F1, severity: important, kind: fail-open, status: open}"
)

// reviewed is eligible() with a review whose frontmatter ends in lines.
func reviewed(lines string) map[string]string {
	a := eligible()
	a[reviewAt] = "---\ntype: review\nwork_item: o/r#7\n" + lines + "\n---\n"
	a[dirAt] = earlier
	// The verdict alone is judged here: rounds past the budget are let through.
	a[manifestAt] += override(3)
	return a
}

// factory#231: the review on the head says whether the merge may happen.
func TestReviewVerdict(t *testing.T) {
	const good1, good2 = "attempt: 1\nverdict: pass\nsafety: []\n", "attempt: 2\nverdict: pass\nsafety: []\n"
	const bad1, bad2 = "attempt: 1\nverdict: fail\nsafety: []\n", "attempt: 2\nverdict: fail\nsafety: []\n"
	nice := strings.Replace(f1, "important", "nice-to-have", 1)
	crit := strings.Replace(f1, "important", "critical", 1)
	fixed := strings.Replace(f1, "open}", "fixed}", 1)
	late := strings.Replace(f1, "open}", "deferred}", 1)
	list := func(fs ...string) string { return "findings: [" + strings.Join(fs, ", ") + "]" }
	safety := func(s, ids string) string { return strings.Replace(s, "safety: []", "safety: ["+ids+"]", 1) }
	for name, c := range map[string]struct {
		lines string
		code  int
		why   string
	}{
		"attempt 1, pass, nothing found":        {good1 + list(), 0, ""},
		"attempt 1, pass, a nice-to-have":       {good1 + list(nice), 0, ""},
		"attempt 1, pass, an important, fixed":  {good1 + list(fixed), 0, ""},
		"attempt 2, pass":                       {good2 + list(nice), 0, ""},
		"attempt 2, fail, important, no safety": {bad2 + list(f1), 0, ""},
		"attempt 3, fail, important, no safety": {strings.Replace(bad2, "2", "3", 1) + list(f1), 0, ""},
		"attempt 2, a safety finding, fixed":    {safety(good2, "F1") + list(fixed), 0, ""},

		"attempt 1, fail":                       {bad1 + list(f1), 1, "F1"},
		"attempt 1, fail, critical":             {bad1 + list(crit), 1, "F1"},
		"attempt 2, fail, critical":             {bad2 + list(crit), 1, "critical"},
		"attempt 2, fail, a safety finding":     {safety(bad2, "F1") + list(f1), 1, "safety"},
		"attempt 2, a safety finding, deferred": {safety(good2, "F1") + list(late), 1, "safety"},
		"attempt 1, a safety finding, nice":     {safety(good1, "F1") + list(nice), 1, "safety"},
		"attempt 2, the second is safety":       {safety(bad2, "F2") + list(f1, strings.Replace(f1, "F1", "F2", 1)), 1, "F2"},

		"pass with an important open":  {good2 + list(f1), 2, "verdict"},
		"pass with a critical open":    {good1 + list(crit), 2, "verdict"},
		"fail with nothing open":       {bad2 + list(fixed), 2, "verdict"},
		"fail with an empty list":      {bad2 + list(), 2, "verdict"},
		"safety names no finding":      {safety(bad2, "F9") + list(f1), 2, "F9"},
		"two findings with one id":     {safety(bad2, "F1") + list(fixed, f1), 2, "F1"},
		"no verdict":                   {"attempt: 1\nsafety: []\n" + list(), 2, "verdict"},
		"no attempt":                   {"verdict: pass\nsafety: []\n" + list(), 2, "attempt"},
		"no safety list":               {"attempt: 1\nverdict: pass\n" + list(), 2, "safety"},
		"null fields, as the template": {"attempt: null\nverdict: null\nsafety: null\n" + list(), 2, "attempt"},
		"empty verdict":                {"attempt: 1\nverdict:\nsafety: []\n" + list(), 2, "verdict"},
		"empty safety":                 {"attempt: 1\nverdict: pass\nsafety:\n" + list(), 2, "safety"},
		"verdict in capitals":          {strings.Replace(good1, "pass", "PASS", 1) + list(), 2, "verdict"},
		"another verdict":              {strings.Replace(good1, "pass", "passed", 1) + list(), 2, "verdict"},
		"a verdict that is a list":     {strings.Replace(good1, "pass", "[pass]", 1) + list(), 2, "verdict"},
		"attempt 0":                    {strings.Replace(good1, "1", "0", 1) + list(), 2, "attempt"},
		"attempt -1":                   {strings.Replace(good1, "1", "-1", 1) + list(), 2, "attempt"},
		"an attempt in words":          {strings.Replace(good1, "1", "two", 1) + list(), 2, "attempt"},
		"an attempt in quotes":         {strings.Replace(good1, "1", `"2"`, 1) + list(), 2, "attempt"},
		"safety that is a word":        {strings.Replace(good1, "[]", "none", 1) + list(), 2, "safety"},
		"safety that holds a number":   {strings.Replace(good1, "[]", "[1]", 1) + list(), 2, "safety"},
		"safety that holds a null":     {strings.Replace(good1, "[]", "[null]", 1) + list(), 2, "safety"},
	} {
		t.Run(name, func(t *testing.T) {
			code, out, errs := eval(reviewed(c.lines), checks{out: green})
			if code != c.code || !strings.Contains(errs, c.why) {
				t.Fatalf("exit %d, want %d naming %q: %q, %q", code, c.code, c.why, out, errs)
			}
		})
	}
}

// The landing condition starts at attempt 2, so a FAIL that counts on it needs
// the review before it.
func TestLandingNeedsTheEarlierReview(t *testing.T) {
	lines := "attempt: 2\nverdict: fail\nsafety: []\nfindings: [" + f1 + "]"
	for name, c := range map[string]struct {
		dir  string
		code int
	}{
		"there":                {earlier, 0},
		"not there":            {`[{"name":"review.md","type":"file"},{"name":"red-1.log","type":"file"}]`, 1},
		"another name":         {`[{"name":"review-1.md.txt","type":"file"},{"name":"my-review-1.md","type":"file"}]`, 1},
		"a folder of the name": {`[{"name":"review-1.md","type":"dir"}]`, 1},
		"empty":                {" ", 2},
		"another shape":        {`{"message":"x"}`, 2},
		"null":                 {"null", 2},
		"an entry of no name":  {`[{"type":"file"}]`, 2},
		"an entry of no type":  {`[{"name":"review-1.md"}]`, 2},
		"a null entry":         {`[null]`, 2},
	} {
		t.Run(name, func(t *testing.T) {
			a := reviewed(lines)
			a[dirAt] = c.dir
			if code, out, errs := eval(a, checks{out: green}); code != c.code {
				t.Fatalf("exit %d, want %d: %q, %q", code, c.code, out, errs)
			}
		})
	}
	a := reviewed(lines)
	delete(a, dirAt)
	if code, out, _ := eval(a, checks{out: green}); code != 2 {
		t.Fatalf("missing: exit %d, %q", code, out)
	}
}
